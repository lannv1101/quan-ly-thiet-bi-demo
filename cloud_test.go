package main

import (
	"strings"
	"testing"
)

func testConfig(t *testing.T) *Config {
	c, err := loadConfig("khong-co-file.json")
	if err != nil {
		t.Fatal(err)
	}
	c.Admin = Account{User: "avnadmin", Password: "bi-mat"}
	useCloudUsers(c)
	return c
}

func TestPrivStatementsKhongDungMatKhauMau(t *testing.T) {
	all := strings.Join(privStatements(testConfig(t)), ";\n")
	for _, bad := range []string{"@123", "'localhost'", "bi-mat"} {
		if strings.Contains(all, bad) {
			t.Errorf("câu lệnh phân quyền còn chứa %q", bad)
		}
	}
	if n := strings.Count(all, "IDENTIFIED BY 'Qt1!"); n != 5 {
		t.Errorf("cần 5 user có mật khẩu riêng, có %d", n)
	}
}

func TestDirectGrantsKhongConRole(t *testing.T) {
	all := strings.Join(directGrants(privStatements(testConfig(t))), ";\n")
	if strings.Contains(all, "'r_") || strings.Contains(all, "ROLE") {
		t.Error("phương án dự phòng vẫn còn dùng ROLE:\n" + all)
	}
	if !strings.Contains(all, "REVOKE UPDATE ON QLThietBi.BAOTRI FROM 'u_quanly'@'%'") {
		t.Error("thiếu REVOKE UPDATE BAOTRI cho u_quanly")
	}
}

func TestReadCSV(t *testing.T) {
	head := strings.Join(csvCols, ",")
	if rows, err := readCSV([]byte("\uFEFF" + head + "\r\nTB1,A,,LTB01,PB01,2026-01-01,1,\r\n")); err != nil || len(rows) != 1 {
		t.Errorf("dấu phẩy: %v %v", rows, err)
	}
	if rows, err := readCSV([]byte(strings.ReplaceAll(head+"\nTB1,A,,LTB01,PB01,2026-01-01,1,\n", ",", ";"))); err != nil || len(rows) != 1 {
		t.Errorf("dấu chấm phẩy: %v %v", rows, err)
	}
	if _, err := readCSV([]byte("a,b\n1,2\n")); err == nil {
		t.Error("sai cột phải báo lỗi")
	}
}

func TestCleanCreate(t *testing.T) {
	want := "CREATE PROCEDURE `sp_A`(IN p INT) SELECT 1"
	for _, in := range []string{
		`CREATE DEFINER="avnadmin"@"%" PROCEDURE "sp_A"(IN p INT) SELECT 1`,
		"CREATE DEFINER=`root`@`localhost` PROCEDURE `sp_A`(IN p INT) SELECT 1",
	} {
		if got := cleanCreate(in, "sp_A"); got != want {
			t.Errorf("%s\n→ %s", in, got)
		}
	}
}
