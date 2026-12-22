package main

// Chạy trên cloud (Render + Aiven MySQL): mọi cấu hình lấy từ biến môi trường,
// không hỏi gì trên Terminal. Lần chạy đầu tự nạp sql/QLThietBi_full.sql nếu CSDL chưa có.
//
//   PORT         cổng web (Render tự đặt)
//   DB_HOST      host MySQL (có biến này = chế độ cloud)
//   DB_PORT      cổng MySQL
//   DB_NAME      tên CSDL (mặc định QLThietBi)
//   DB_USER      user quản trị MySQL (Aiven: avnadmin); app tự tạo 5 user u_* cho từng vai trò
//   DB_PASSWORD  mật khẩu user trên
//   DB_CA_CERT   nội dung file ca.pem của Aiven (bật TLS có kiểm tra chứng chỉ)
//   DB_TLS       nếu không có DB_CA_CERT: true | skip-verify | false
//   DB_SEED      1 = nạp lại dữ liệu mẫu từ đầu mỗi lần khởi động

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-sql-driver/mysql"
)

func cloudMode() bool { return os.Getenv("DB_HOST") != "" }

// applyEnv ghi đè cấu hình bằng biến môi trường (nếu có).
func applyEnv(c *Config) {
	if v := os.Getenv("PORT"); v != "" {
		c.Listen = "0.0.0.0:" + v
	}
	if v := os.Getenv("DB_HOST"); v != "" {
		c.Host = v
	}
	if v := os.Getenv("DB_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			c.Port = p
		}
	}
	if v := os.Getenv("DB_NAME"); v != "" {
		c.Database = v
	}
	if v := os.Getenv("DB_USER"); v != "" {
		c.RootFallback = Account{User: v, Password: os.Getenv("DB_PASSWORD")}
	}
	if pem := os.Getenv("DB_CA_CERT"); pem != "" {
		pool := x509.NewCertPool()
		if pool.AppendCertsFromPEM([]byte(pem)) {
			if err := mysql.RegisterTLSConfig("aiven", &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}); err == nil {
				c.TLS = "aiven"
			}
		} else {
			log.Println("DB_CA_CERT không đọc được, chuyển sang tls=skip-verify")
			c.TLS = "skip-verify"
		}
	} else if v := os.Getenv("DB_TLS"); v != "" {
		c.TLS = v
	}
}

// cloudSeed nạp dữ liệu mẫu khi CSDL chưa có (hoặc DB_SEED=1), cập nhật procedure / function
// đã đổi trong file SQL, rồi chuyển app sang dùng user MySQL riêng cho từng vai trò.
func cloudSeed(c *Config) {
	c.Admin = c.RootFallback
	useCloudUsers(c)
	db, err := sql.Open("mysql", c.rawDSN(c.Admin, ""))
	if err == nil {
		err = db.Ping()
	}
	if err != nil {
		log.Fatalf("Không kết nối được MySQL %s:%d: %v", c.Host, c.Port, err)
	}
	defer db.Close()
	var ver string
	db.QueryRow("SELECT VERSION()").Scan(&ver)
	log.Printf("Đã kết nối MySQL %s tại %s:%d", ver, c.Host, c.Port)
	var n int
	db.QueryRow("SELECT COUNT(*) FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?", c.Database).Scan(&n)
	changed := true
	if n > 0 && os.Getenv("DB_SEED") != "1" {
		log.Printf("CSDL %s đã có, giữ nguyên dữ liệu.", c.Database)
		if changed, err = syncRoutines(db, c.Database); err != nil {
			log.Fatalf("Cập nhật procedure / function thất bại: %v", err)
		}
	} else {
		skipPriv = true // USER / ROLE / GRANT do setupRoleUsers bên dưới lo
		if err := runSeed(db, c.Database); err != nil {
			log.Fatalf("Nạp dữ liệu mẫu thất bại: %v", err)
		}
	}
	// DROP PROCEDURE làm mất quyền EXECUTE đã cấp, nên có thay đổi thì cấp lại toàn bộ.
	if !changed && pingRoleUsers(c) == nil {
		c.RootFallback = Account{}
	} else if err := setupRoleUsers(db, c); err != nil {
		log.Printf("Không tạo được user MySQL theo vai trò: %v", err)
		log.Printf("App dùng %s cho mọi vai trò (phân quyền chỉ còn ở giao diện).", c.Admin.User)
		return
	}
	log.Println("Mỗi vai trò đang dùng user MySQL riêng.")
}

// useCloudUsers đặt mật khẩu cho 5 user u_*. Mật khẩu mẫu trong config.json nằm công khai trên GitHub nên
// không dùng được cho MySQL mở ra Internet; ở đây suy ra từ DB_PASSWORD, không lưu và không in ra đâu cả.
func useCloudUsers(c *Config) {
	c.Login.Password = derivePassword(c.Admin.Password, c.Login.User)
	roles := map[string]Account{}
	for role, a := range c.Roles {
		roles[role] = Account{User: a.User, Password: derivePassword(c.Admin.Password, a.User)}
	}
	c.Roles = roles
}

func derivePassword(secret, user string) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte("qltb:" + user))
	return "Qt1!" + hex.EncodeToString(m.Sum(nil))[:40]
}

func appUsers(c *Config) []Account {
	list := []Account{c.Login}
	for _, a := range c.Roles {
		list = append(list, a)
	}
	return list
}

// pingRoleUsers thử kết nối bằng cả 5 user.
func pingRoleUsers(c *Config) error {
	for _, a := range appUsers(c) {
		db, err := sql.Open("mysql", c.rawDSN(a, c.Database))
		if err != nil {
			return err
		}
		err = db.Ping()
		db.Close()
		if err != nil {
			return fmt.Errorf("%s: %w", a.User, err)
		}
	}
	return nil
}

var (
	reIdentified = regexp.MustCompile(`(?i)'(u_\w+)'@'%'(\s+)IDENTIFIED BY '[^']*'`)
	reHasRole    = regexp.MustCompile(`'r_\w+'`)
	reRoleOf     = regexp.MustCompile(`(?i)^GRANT\s+'(r_\w+)'\s+TO\s+('u_\w+'@'%')`)
	reWord       = regexp.MustCompile(`\s+`)
)

// privStatements lấy PHẦN 7 của file SQL (USER, ROLE, GRANT, REVOKE), đổi host 'localhost' thành '%'
// vì web và MySQL nằm ở hai máy khác nhau, và thay mật khẩu mẫu.
func privStatements(c *Config) []string {
	pass := map[string]string{}
	for _, a := range appUsers(c) {
		pass[a.User] = a.Password
	}
	var out []string
	for _, s := range splitSQL(seedScript(c.Database)) {
		if !rePriv.MatchString(s) {
			continue
		}
		s = strings.ReplaceAll(s, "@'localhost'", "@'%'")
		s = reIdentified.ReplaceAllStringFunc(s, func(m string) string {
			u := reIdentified.FindStringSubmatch(m)[1]
			return fmt.Sprintf("'%s'@'%%' IDENTIFIED BY '%s'", u, pass[u])
		})
		out = append(out, s)
	}
	return out
}

// directGrants: phương án dự phòng khi tài khoản quản trị không có quyền ROLE_ADMIN
// (tạo được ROLE nhưng không gán được cho user). Cấp thẳng quyền của ROLE cho user tương ứng.
func directGrants(stmts []string) []string {
	userOf := map[string]string{}
	for _, s := range stmts {
		if m := reRoleOf.FindStringSubmatch(s); m != nil {
			userOf["'"+m[1]+"'"] = m[2]
		}
	}
	var first, rest []string
	for _, s := range stmts {
		word := strings.ToUpper(strings.Join(reWord.Split(s, 3)[:2], " "))
		switch {
		case word == "DROP USER" || word == "CREATE USER":
			first = append(first, s) // user phải có trước khi cấp quyền
		case word == "CREATE ROLE" || word == "DROP ROLE" || word == "SET DEFAULT" || reRoleOf.MatchString(s):
			// không dùng ROLE
		default:
			rest = append(rest, reHasRole.ReplaceAllStringFunc(s, func(r string) string { return userOf[r] }))
		}
	}
	return append(first, rest...)
}

// setupRoleUsers tạo user + ROLE, thử kết nối, thành công thì bỏ root_fallback.
func setupRoleUsers(db *sql.DB, c *Config) error {
	run := func(stmts []string) error {
		for _, s := range stmts {
			if _, err := db.Exec(s); err != nil {
				return fmt.Errorf("%s: %w", strings.Join(reWord.Split(s, 3)[:2], " "), err)
			}
		}
		return pingRoleUsers(c)
	}
	stmts := privStatements(c)
	if err := run(stmts); err != nil {
		log.Printf("Không gán được ROLE (%v), chuyển sang cấp quyền trực tiếp cho từng user.", err)
		if err := run(directGrants(stmts)); err != nil {
			return err
		}
	}
	c.RootFallback = Account{}
	return nil
}

var reRoutine = regexp.MustCompile(`(?is)^\s*CREATE\s+(PROCEDURE|FUNCTION)\s+(\w+)`)

// syncRoutines tạo lại procedure / function có nội dung khác file SQL, không đụng tới dữ liệu.
func syncRoutines(db *sql.DB, dbName string) (changed bool, err error) {
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		return false, err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "USE `"+dbName+"`"); err != nil {
		return false, err
	}
	norm := func(s string) string { return strings.TrimSpace(reWord.ReplaceAllString(s, " ")) }
	for _, s := range splitSQL(seedScript(dbName)) {
		m := reRoutine.FindStringSubmatch(s)
		if m == nil {
			continue
		}
		var body sql.NullString
		err := conn.QueryRowContext(ctx, `SELECT ROUTINE_DEFINITION FROM information_schema.ROUTINES
			WHERE ROUTINE_SCHEMA = ? AND ROUTINE_TYPE = ? AND ROUTINE_NAME = ?`, dbName, strings.ToUpper(m[1]), m[2]).Scan(&body)
		if err != nil && err != sql.ErrNoRows {
			return changed, err
		}
		if body.String != "" && strings.HasSuffix(norm(s), norm(body.String)) {
			continue
		}
		if _, err := conn.ExecContext(ctx, "DROP "+m[1]+" IF EXISTS "+m[2]); err != nil {
			return changed, err
		}
		if _, err := conn.ExecContext(ctx, s); err != nil {
			return changed, fmt.Errorf("%s: %w", m[2], err)
		}
		log.Printf("Đã cập nhật %s", m[2])
		changed = true
	}
	return changed, nil
}
