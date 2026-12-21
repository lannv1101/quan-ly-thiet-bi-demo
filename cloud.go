package main

// Chạy trên cloud (Render + Aiven MySQL): mọi cấu hình lấy từ biến môi trường,
// không hỏi gì trên Terminal. Lần chạy đầu tự nạp sql/QLThietBi_full.sql nếu CSDL chưa có.
//
//   PORT         cổng web (Render tự đặt)
//   DB_HOST      host MySQL (có biến này = chế độ cloud)
//   DB_PORT      cổng MySQL
//   DB_NAME      tên CSDL (mặc định QLThietBi)
//   DB_USER      user quản trị MySQL (Aiven: avnadmin), dùng cho mọi vai trò
//   DB_PASSWORD  mật khẩu user trên
//   DB_CA_CERT   nội dung file ca.pem của Aiven (bật TLS có kiểm tra chứng chỉ)
//   DB_TLS       nếu không có DB_CA_CERT: true | skip-verify | false
//   DB_SEED      1 = nạp lại dữ liệu mẫu từ đầu mỗi lần khởi động

import (
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"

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

// cloudSeed nạp dữ liệu mẫu khi CSDL chưa có (hoặc DB_SEED=1).
func cloudSeed(c *Config) {
	a := c.RootFallback
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/?charset=utf8mb4&timeout=15s", a.User, a.Password, c.Host, c.Port)
	if c.TLS != "" {
		dsn += "&tls=" + c.TLS
	}
	db, err := sql.Open("mysql", dsn)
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
	if n > 0 && os.Getenv("DB_SEED") != "1" {
		log.Printf("CSDL %s đã có, giữ nguyên dữ liệu.", c.Database)
		return
	}
	seedLenient = true // trên cloud có thể không đủ quyền tạo USER/ROLE: bỏ qua phần đó
	if err := runSeed(db, c.Database); err != nil {
		log.Fatalf("Nạp dữ liệu mẫu thất bại: %v", err)
	}
}
