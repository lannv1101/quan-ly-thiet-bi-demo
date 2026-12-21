package main

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// Account là một user MySQL dùng để mở kết nối.
type Account struct {
	User     string `json:"user"`
	Password string `json:"password"`
}

// Config đọc từ config.json.
type Config struct {
	Listen       string             `json:"listen"`
	Host         string             `json:"host"`
	Port         int                `json:"port"`
	Database     string             `json:"database"`
	Login        Account            `json:"login"`
	Roles        map[string]Account `json:"roles"`
	RootFallback Account            `json:"root_fallback"`
	TLS          string             `json:"-"`
}

//go:embed config.json
var defaultConfig []byte

// loadConfig đọc config.json cạnh chương trình; không có file thì dùng cấu hình nhúng sẵn.
func loadConfig(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		b, err = defaultConfig, nil
	}
	if err != nil {
		return nil, err
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("config.json sai định dạng: %w", err)
	}
	if c.Listen == "" {
		c.Listen = "127.0.0.1:8080"
	}
	if c.Port == 0 {
		c.Port = 3306
	}
	if c.Database == "" {
		c.Database = "QLThietBi"
	}
	applyEnv(&c)
	return &c, nil
}

// dsn tạo chuỗi kết nối cho go-sql-driver/mysql.
// interpolateParams=true: tham số được ghép ở phía client, gọi CALL ... ổn định hơn.
func (c *Config) dsn(a Account) string {
	if c.RootFallback.User != "" {
		a = c.RootFallback
	}
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&interpolateParams=true&timeout=5s",
		a.User, a.Password, c.Host, c.Port, c.Database)
	if c.TLS != "" {
		dsn += "&tls=" + c.TLS
	}
	return dsn
}

// mysqlUser: tên user MySQL thật sự dùng (hiện trong SQL console).
func (c *Config) mysqlUser(a Account) string {
	if c.RootFallback.User != "" {
		return c.RootFallback.User
	}
	return a.User
}

// Pools: một kết nối cho màn hình đăng nhập và một kết nối cho mỗi vai trò.
type Pools struct {
	Login *sql.DB
	Role  map[string]*sql.DB
}

func openPools(c *Config) (*Pools, error) {
	p := &Pools{Role: map[string]*sql.DB{}}
	open := func(a Account) (*sql.DB, error) {
		db, err := sql.Open("mysql", c.dsn(a))
		if err != nil {
			return nil, err
		}
		db.SetMaxOpenConns(5)
		db.SetConnMaxLifetime(10 * time.Minute)
		return db, nil
	}
	var err error
	if p.Login, err = open(c.Login); err != nil {
		return nil, err
	}
	for role, a := range c.Roles {
		if p.Role[role], err = open(a); err != nil {
			return nil, err
		}
	}
	return p, nil
}

// Table là kết quả truy vấn dạng chuỗi, dùng chung cho mọi màn hình.
type Table struct {
	Cols []string
	Rows []map[string]string
}

// queryTable chạy SELECT hoặc CALL và đọc result set đầu tiên.
func queryTable(db *DB, query string, args ...any) (t *Table, err error) {
	t = &Table{} // luôn khác nil để template không lỗi khi truy vấn thất bại
	rows, start, err := db.Query(query, args...)
	defer func() { db.record(query, args, start, fmt.Sprintf("%d dòng", len(t.Rows)), err) }()
	if err != nil {
		return t, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return t, err
	}
	t.Cols = cols
	for rows.Next() {
		vals := make([]sql.NullString, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return t, err
		}
		m := map[string]string{}
		for i, c := range cols {
			if vals[i].Valid {
				m[c] = vals[i].String
			}
		}
		t.Rows = append(t.Rows, m)
	}
	// Đọc hết các result set còn lại của CALL để giải phóng kết nối.
	for rows.NextResultSet() {
		for rows.Next() {
		}
	}
	return t, rows.Err()
}

// load chạy truy vấn, gán kết quả vào data[key] và giữ lại lỗi đầu tiên.
func load(data map[string]any, firstErr *error, key string, db *DB, query string, args ...any) {
	t, err := queryTable(db, query, args...)
	data[key] = t
	if err != nil && *firstErr == nil {
		*firstErr = err
	}
}

// queryOne trả về dòng đầu tiên (hoặc map rỗng).
func queryOne(db *DB, query string, args ...any) (map[string]string, error) {
	t, err := queryTable(db, query, args...)
	if err != nil {
		return map[string]string{}, err
	}
	if len(t.Rows) == 0 {
		return map[string]string{}, nil
	}
	return t.Rows[0], nil
}

// nullIfEmpty: chuỗi rỗng gửi xuống CSDL là NULL.
func nullIfEmpty(s string) any {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return s
}

var reMySQLErr = regexp.MustCompile(`^Error (\d+)(?: \([0-9A-Z]+\))?: (.*)$`)

// friendlyError lấy nguyên văn MESSAGE_TEXT của SIGNAL; đổi vài lỗi hệ thống sang tiếng Việt.
func friendlyError(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	m := reMySQLErr.FindStringSubmatch(msg)
	if m == nil {
		return msg
	}
	code, text := m[1], m[2]
	switch code {
	case "1644": // SIGNAL SQLSTATE '45000'
		return text
	case "1062":
		return "Dữ liệu bị trùng (mã hoặc tên đã tồn tại): " + text
	case "3819":
		return "Vi phạm ràng buộc CHECK: " + text
	case "1452":
		return "Mã tham chiếu không tồn tại (khóa ngoại): " + text
	case "1142", "1370":
		return "Vai trò hiện tại không có quyền thực hiện thao tác này (lỗi " + code + ")"
	case "1265", "1366":
		return "Giá trị nhập không hợp lệ: " + text
	}
	return "Lỗi " + code + ": " + text
}
