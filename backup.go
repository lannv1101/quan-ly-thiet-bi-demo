package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
)

// ===================== BACKUP / RESTORE =====================
// Tạo file .sql tương đương `mysqldump --routines --triggers` nhưng không cần cài mysqldump
// (image trên Render không có). File tạo ra chạy được bằng lệnh mysql hoặc Workbench.

// MySQL trên cloud (Aiven) bật sql_mode ANSI: tên in bằng dấu " thay vì dấu `.
var reDefiner = regexp.MustCompile("DEFINER=(`[^`]*`@`[^`]*`|\"[^\"]*\"@\"[^\"]*\") ")

// standardMode đặt sql_mode mặc định của MySQL 8 cho kết nối backup / restore, để file tạo trên cloud
// nạp được vào MySQL cài ở máy.
const standardMode = "SET SESSION sql_mode = 'ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION'"

var sqlEscaper = strings.NewReplacer(`\`, `\\`, `'`, `\'`, "\n", `\n`, "\r", `\r`, "\x00", `\0`, "\x1a", `\Z`)

func (a *App) openAdmin() (*sql.DB, error) {
	if a.cfg.Admin.User == "" {
		return nil, errors.New("Backup cần tài khoản quản trị MySQL. Chạy lại chương trình không kèm -no-setup rồi nhập user quản trị")
	}
	return sql.Open("mysql", a.cfg.rawDSN(a.cfg.Admin, a.cfg.Database))
}

// connTable chạy truy vấn trên một kết nối cố định, giữ phân biệt NULL và chuỗi rỗng.
func connTable(ctx context.Context, c *sql.Conn, q string) (cols []string, rows [][]sql.NullString, err error) {
	rs, err := c.QueryContext(ctx, q)
	if err != nil {
		return nil, nil, err
	}
	defer rs.Close()
	if cols, err = rs.Columns(); err != nil {
		return nil, nil, err
	}
	for rs.Next() {
		row := make([]sql.NullString, len(cols))
		ptr := make([]any, len(cols))
		for i := range row {
			ptr[i] = &row[i]
		}
		if err := rs.Scan(ptr...); err != nil {
			return nil, nil, err
		}
		rows = append(rows, row)
	}
	return cols, rows, rs.Err()
}

// column1 lấy cột đầu tiên của mọi dòng.
func column1(ctx context.Context, c *sql.Conn, q string) ([]string, error) {
	_, rows, err := connTable(ctx, c, q)
	var out []string
	for _, r := range rows {
		out = append(out, r[0].String)
	}
	return out, err
}

// cleanCreate bỏ DEFINER và đổi "tên" thành `tên`: procedure / function luôn in theo sql_mode lúc được tạo,
// không theo sql_mode của kết nối hiện tại.
func cleanCreate(ddl, name string) string {
	ddl = reDefiner.ReplaceAllString(ddl, "")
	return strings.Replace(ddl, ` "`+name+`"`, " `"+name+"`", 1)
}

// showCreate lấy câu lệnh tạo đối tượng, bỏ DEFINER để user khác restore được.
func showCreate(ctx context.Context, c *sql.Conn, kind, name, col string) (string, error) {
	cols, rows, err := connTable(ctx, c, "SHOW CREATE "+kind+" `"+name+"`")
	if err != nil {
		return "", err
	}
	for i, cn := range cols {
		if cn == col && len(rows) > 0 && rows[0][i].Valid {
			return cleanCreate(rows[0][i].String, name), nil
		}
	}
	return "", fmt.Errorf("không đọc được nội dung %s %s", strings.ToLower(kind), name)
}

const (
	qTables     = "SELECT TABLE_NAME FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_TYPE = 'BASE TABLE' ORDER BY TABLE_NAME"
	qViews      = "SELECT TABLE_NAME FROM information_schema.VIEWS WHERE TABLE_SCHEMA = DATABASE() ORDER BY TABLE_NAME"
	qTriggers   = "SELECT TRIGGER_NAME FROM information_schema.TRIGGERS WHERE TRIGGER_SCHEMA = DATABASE() ORDER BY TRIGGER_NAME"
	qProcedures = "SELECT ROUTINE_NAME FROM information_schema.ROUTINES WHERE ROUTINE_SCHEMA = DATABASE() AND ROUTINE_TYPE = 'PROCEDURE' ORDER BY ROUTINE_NAME"
	qFunctions  = "SELECT ROUTINE_NAME FROM information_schema.ROUTINES WHERE ROUTINE_SCHEMA = DATABASE() AND ROUTINE_TYPE = 'FUNCTION' ORDER BY ROUTINE_NAME"
)

// dumpDB xuất toàn bộ CSDL: bảng, dữ liệu, function, procedure, view, trigger.
func dumpDB(ctx context.Context, c *sql.Conn, dbName string) (string, error) {
	for _, s := range []string{standardMode, "START TRANSACTION WITH CONSISTENT SNAPSHOT"} {
		if _, err := c.ExecContext(ctx, s); err != nil {
			return "", err
		}
	}
	defer c.ExecContext(ctx, "ROLLBACK")
	var b strings.Builder
	fmt.Fprintf(&b, "-- Backup CSDL %s, %s\n", dbName, time.Now().Format("02/01/2006 15:04:05"))
	b.WriteString("-- Restore: tạo CSDL rỗng, sau đó chạy  mysql -u root -p TEN_CSDL < file_nay.sql\n\n")
	// Collation mặc định phải giống CSDL gốc, nếu không tham số của procedure lệch collation với cột (lỗi 1267).
	var charset, collation string
	if err := c.QueryRowContext(ctx, `SELECT DEFAULT_CHARACTER_SET_NAME, DEFAULT_COLLATION_NAME
		FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = DATABASE()`).Scan(&charset, &collation); err != nil {
		return "", err
	}
	fmt.Fprintf(&b, "SET NAMES utf8mb4;\nALTER DATABASE CHARACTER SET %s COLLATE %s;\nSET FOREIGN_KEY_CHECKS = 0;\n\n", charset, collation)

	tables, err := column1(ctx, c, qTables)
	if err != nil {
		return "", err
	}
	for _, t := range tables {
		ddl, err := showCreate(ctx, c, "TABLE", t, "Create Table")
		if err != nil {
			return "", err
		}
		b.WriteString(ddl + ";\n")
		cols, rows, err := connTable(ctx, c, "SELECT * FROM `"+t+"`")
		if err != nil {
			return "", err
		}
		for i, r := range rows {
			if i == 0 {
				b.WriteString("INSERT INTO `" + t + "` (`" + strings.Join(cols, "`, `") + "`) VALUES\n")
			}
			vals := make([]string, len(r))
			for j, v := range r {
				vals[j] = "NULL"
				if v.Valid {
					vals[j] = "'" + sqlEscaper.Replace(v.String) + "'"
				}
			}
			end := ",\n"
			if i == len(rows)-1 {
				end = ";\n"
			}
			b.WriteString("(" + strings.Join(vals, ", ") + ")" + end)
		}
		b.WriteString("\n")
	}
	// Trigger tạo SAU khi nạp dữ liệu, nếu không trigger sẽ chạy lại và làm sai tình trạng thiết bị.
	for _, g := range []struct{ query, kind, col string }{
		{qFunctions, "FUNCTION", "Create Function"},
		{qProcedures, "PROCEDURE", "Create Procedure"},
		{qViews, "VIEW", "Create View"},
		{qTriggers, "TRIGGER", "SQL Original Statement"},
	} {
		names, err := column1(ctx, c, g.query)
		if err != nil {
			return "", err
		}
		b.WriteString("DELIMITER $$\n")
		for _, n := range names {
			ddl, err := showCreate(ctx, c, g.kind, n, g.col)
			if err != nil {
				return "", err
			}
			b.WriteString(ddl + "$$\n\n")
		}
		b.WriteString("DELIMITER ;\n\n")
	}
	b.WriteString("SET FOREIGN_KEY_CHECKS = 1;\n")
	return b.String(), nil
}

// RestoreRow là một dòng đối chiếu giữa CSDL gốc và CSDL vừa restore.
type RestoreRow struct {
	Ten, Goc, Moi string
	Dat           bool
}

type RestoreResult struct {
	Rows       []RestoreRow
	KB         int
	Giay, CSDL string
	Dat        bool
}

var restoreMu sync.Mutex

// testRestore: backup CSDL chính, restore sang CSDL phụ, đối chiếu rồi xóa CSDL phụ.
// CSDL chính chỉ bị đọc, không bị xóa hay sửa.
func (a *App) testRestore(ctx context.Context) (res *RestoreResult, err error) {
	restoreMu.Lock()
	defer restoreMu.Unlock()
	db, err := a.openAdmin()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	src, err := db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	defer src.Close()
	start := time.Now()
	script, err := dumpDB(ctx, src, a.cfg.Database)
	if err != nil {
		return nil, err
	}
	name := a.cfg.Database + "_kiemtra_restore"
	dst, err := db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	defer dst.Close()
	drop := "DROP DATABASE IF EXISTS `" + name + "`"
	defer dst.ExecContext(context.Background(), drop)
	setup := []string{standardMode, drop, "CREATE DATABASE `" + name + "`", "USE `" + name + "`"}
	for _, s := range append(setup, splitSQL(script)...) {
		if _, err := dst.ExecContext(ctx, s); err != nil {
			return nil, fmt.Errorf("restore: %w", err)
		}
	}

	res = &RestoreResult{KB: len(script)/1024 + 1, CSDL: name, Dat: true}
	add := func(ten string, goc, moi string) {
		ok := goc == moi
		res.Rows = append(res.Rows, RestoreRow{ten, goc, moi, ok})
		res.Dat = res.Dat && ok
	}
	tables, err := column1(ctx, src, qTables)
	if err != nil {
		return nil, err
	}
	for _, t := range tables { // số dòng và checksum nội dung
		var v [2]string
		for i, c := range []*sql.Conn{src, dst} {
			var n int
			var tbl, sum sql.NullString
			if err := c.QueryRowContext(ctx, "SELECT COUNT(*) FROM `"+t+"`").Scan(&n); err != nil {
				return nil, err
			}
			if err := c.QueryRowContext(ctx, "CHECKSUM TABLE `"+t+"`").Scan(&tbl, &sum); err != nil {
				return nil, err
			}
			v[i] = fmt.Sprintf("%d dòng, checksum %s", n, sum.String)
		}
		add("Bảng "+t, v[0], v[1])
	}
	for _, g := range []struct{ ten, query string }{
		{"Trigger", qTriggers}, {"Procedure", qProcedures}, {"Function", qFunctions}, {"View", qViews},
		{"Gọi sp_KiemKeTheoPhongBan()", "CALL sp_KiemKeTheoPhongBan()"},
	} {
		var v [2]string
		for i, c := range []*sql.Conn{src, dst} {
			names, err := column1(ctx, c, g.query)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", g.ten, err)
			}
			v[i] = fmt.Sprint(len(names))
			if strings.HasPrefix(g.query, "CALL") {
				v[i] += " dòng kết quả"
			}
		}
		add(g.ten, v[0], v[1])
	}
	res.Giay = fmt.Sprintf("%.1f", time.Since(start).Seconds())
	return res, nil
}
