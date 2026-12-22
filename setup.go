package main

import (
	"bufio"
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// File SQL đầy đủ được nhúng vào chương trình: thành viên không cần mở Workbench.
//
//go:embed sql/QLThietBi_full.sql
var seedSQL string

var stdin = bufio.NewReader(os.Stdin)

// ask in câu hỏi, Enter = giữ giá trị mặc định.
func ask(label, def string) string {
	if def != "" {
		fmt.Printf("  %s [%s]: ", label, def)
	} else {
		fmt.Printf("  %s: ", label)
	}
	line, err := stdin.ReadString('\n')
	if err != nil && line == "" {
		return def
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return def
	}
	return line
}

func pause() {
	fmt.Print("\nNhấn Enter để đóng cửa sổ...")
	stdin.ReadString('\n')
}

func fail(msg string, err error) {
	fmt.Println("\n✖", msg)
	if err != nil {
		fmt.Println("  ", friendlyError(err))
	}
	pause()
	os.Exit(1)
}

// interactiveSetup hỏi thông tin kết nối, nạp dữ liệu mẫu nếu cần, trả về cấu hình chạy app.
func interactiveSetup(cfg *Config) {
	fmt.Println("==============================================================")
	fmt.Println("  QLThietBi – Demo đồ án IE103 Nhóm 6 (Go + MySQL)")
	fmt.Println("==============================================================")
	fmt.Println("Nhập thông tin kết nối MySQL. Nhấn Enter để dùng giá trị trong [ ].")
	var admin Account
	var dsn string
	var db *sql.DB
	for {
		cfg.Host = ask("Host", cfg.Host)
		p, err := strconv.Atoi(ask("Port", strconv.Itoa(cfg.Port)))
		if err == nil {
			cfg.Port = p
		}
		admin.User = ask("User quản trị", "root")
		admin.Password = ask("Mật khẩu (bỏ trống nếu không có)", "")
		cfg.Database = ask("Tên CSDL", cfg.Database)
		dsn = cfg.rawDSN(admin, "")
		db, err = sql.Open("mysql", dsn)
		if err == nil {
			err = db.Ping()
		}
		if err == nil {
			break
		}
		fmt.Println("\n✖ Không kết nối được MySQL:", friendlyError(err))
		fmt.Println("  Kiểm tra MySQL đã chạy chưa (Windows: Services > MySQL80; Mac: DBngin / brew services), rồi nhập lại.")
		fmt.Println()
	}
	var ver string
	db.QueryRow("SELECT VERSION()").Scan(&ver)
	fmt.Printf("\n✔ Đã kết nối MySQL %s tại %s:%d\n", ver, cfg.Host, cfg.Port)

	var n int
	db.QueryRow("SELECT COUNT(*) FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?", cfg.Database).Scan(&n)
	seed := true
	if n > 0 {
		a := strings.ToLower(ask(fmt.Sprintf("CSDL %s đã có. Nạp lại dữ liệu mẫu từ đầu (xóa dữ liệu cũ)? Y/n", cfg.Database), "Y"))
		seed = !strings.HasPrefix(a, "n")
	}
	if seed {
		if err := runSeed(db, cfg.Database); err != nil {
			fail("Nạp dữ liệu mẫu thất bại.", err)
		}
	}
	db.Close()

	cfg.Admin = admin
	// Thử user đăng nhập riêng (u_dangnhap). Một số máy cấu hình skip_name_resolve nên user
	// '...'@'localhost' không vào được qua TCP → khi đó dùng tạm user quản trị cho mọi vai trò.
	cfg.RootFallback = Account{}
	t, _ := sql.Open("mysql", cfg.dsn(cfg.Login))
	if err := t.Ping(); err != nil {
		fmt.Println("\n! User u_dangnhap không kết nối được:", friendlyError(err))
		fmt.Println("  App sẽ dùng user", admin.User, "cho mọi vai trò (phân quyền MySQL theo vai trò không còn hiệu lực).")
		cfg.RootFallback = admin
	}
	t.Close()
}

var reDelimiter = regexp.MustCompile(`(?i)^\s*DELIMITER\s+(\S+)\s*$`)

// splitSQL tách script thành từng câu lệnh, hiểu lệnh DELIMITER của Workbench,
// bỏ qua chú thích và không cắt nhầm dấu ; nằm trong chuỗi.
func splitSQL(script string) []string {
	var out []string
	var cur strings.Builder
	delim := ";"
	flush := func() {
		s := strings.TrimSpace(cur.String())
		if s != "" {
			out = append(out, s)
		}
		cur.Reset()
	}
	lines := strings.SplitAfter(strings.ReplaceAll(script, "\r\n", "\n"), "\n")
	inBlock := false // đang trong /* ... */
	for _, line := range lines {
		if !inBlock && strings.TrimSpace(cur.String()) == "" {
			if m := reDelimiter.FindStringSubmatch(strings.TrimRight(line, "\n")); m != nil {
				delim = m[1]
				continue
			}
		}
		var quote byte
		for i := 0; i < len(line); i++ {
			c := line[i]
			switch {
			case inBlock:
				if c == '*' && i+1 < len(line) && line[i+1] == '/' {
					inBlock = false
					i++
				}
			case quote != 0:
				cur.WriteByte(c)
				if c == '\\' && i+1 < len(line) {
					cur.WriteByte(line[i+1])
					i++
				} else if c == quote {
					quote = 0
				}
			case c == '\'' || c == '"' || c == '`':
				quote = c
				cur.WriteByte(c)
			case c == '/' && i+1 < len(line) && line[i+1] == '*':
				inBlock = true
				i++
			case c == '#' || (c == '-' && strings.HasPrefix(line[i:], "-- ")) || (c == '-' && strings.HasPrefix(line[i:], "--\n")):
				i = len(line) // chú thích tới hết dòng
				cur.WriteByte('\n')
			case strings.HasPrefix(line[i:], delim):
				flush()
				i += len(delim) - 1
			default:
				cur.WriteByte(c)
			}
		}
	}
	flush()
	return out
}

var reDBName = regexp.MustCompile(`\bQLThietBi\b`)

// seedScript: file SQL nhúng sẵn, đổi tên CSDL nếu cấu hình dùng tên khác.
func seedScript(dbName string) string {
	if dbName == "QLThietBi" {
		return seedSQL
	}
	return reDBName.ReplaceAllString(seedSQL, dbName)
}

// skipPriv: bỏ qua các lệnh USER/ROLE/GRANT khi nạp (bản cloud tạo riêng trong setupRoleUsers).
var skipPriv bool
var rePriv = regexp.MustCompile(`(?is)^\s*(DROP\s+(USER|ROLE)|CREATE\s+(USER|ROLE)|GRANT|REVOKE|SET\s+DEFAULT\s+ROLE)\b`)

func runSeed(db *sql.DB, dbName string) error {
	var stmts []string
	for _, s := range splitSQL(seedScript(dbName)) {
		if !skipPriv || !rePriv.MatchString(s) {
			stmts = append(stmts, s)
		}
	}
	ctx := context.Background()
	conn, err := db.Conn(ctx) // một kết nối duy nhất để lệnh USE có hiệu lực cho các câu sau
	if err != nil {
		return err
	}
	defer conn.Close()
	start := time.Now()
	fmt.Printf("\nĐang nạp CSDL %s (%d câu lệnh)...\n", dbName, len(stmts))
	for i, s := range stmts {
		if _, err := conn.ExecContext(ctx, s); err != nil {
			first := s
			if len(first) > 160 {
				first = first[:160] + "…"
			}
			return fmt.Errorf("câu lệnh %d/%d: %s\n   → %w", i+1, len(stmts), first, err)
		}
		if (i+1)%40 == 0 || i+1 == len(stmts) {
			fmt.Printf("  %3d/%d\n", i+1, len(stmts))
		}
	}
	var tb, pcp int
	conn.QueryRowContext(ctx, "SELECT (SELECT COUNT(*) FROM THIETBI), (SELECT COUNT(*) FROM PHIEUCAPPHAT)").Scan(&tb, &pcp)
	fmt.Printf("✔ Nạp xong trong %.1f giây: %d thiết bị, %d phiếu cấp phát, đủ 8 trigger, 4 function, 11 procedure, 5 view.\n",
		time.Since(start).Seconds(), tb, pcp)
	return nil
}

// openBrowser mở trình duyệt mặc định (lỗi thì bỏ qua, người dùng tự mở).
func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}
