package main

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// ======================================================= AN TOÀN THÔNG TIN (Admin)
// Ba phần: thử phân quyền MySQL (TC38–40), backup / restore (TC41), import CSV (TC42).

const maxUpload = 1 << 20 // 1 MB

func (a *App) anToan(w http.ResponseWriter, r *http.Request, s *Session) {
	data := map[string]any{"Fallback": a.cfg.RootFallback.User}
	if r.Method == http.MethodPost {
		r.Body = http.MaxBytesReader(w, r.Body, maxUpload+4096)
		if err := r.ParseMultipartForm(maxUpload + 4096); err != nil && err != http.ErrNotMultipart {
			data["ImportErr"] = "Chọn một file CSV không quá 1 MB"
		}
		switch r.FormValue("viec") {
		case "phan-quyen":
			if a.cfg.RootFallback.User == "" {
				data["Quyen"] = a.kiemTraQuyen(s)
			}
		case "restore":
			res, err := a.testRestore(r.Context())
			if err != nil {
				data["RestoreErr"] = friendlyError(err)
			} else {
				data["Restore"] = res
			}
		case "import":
			n, err := a.importCSV(r, s)
			if err != nil {
				data["ImportErr"] = err.Error()
			} else {
				data["ImportOK"] = fmt.Sprintf("Đã thêm %d thiết bị", n)
			}
		}
	}
	a.page(w, r, s, "antoan", "An toàn thông tin", data)
}

// QuyenRow là một lần thử quyền.
type QuyenRow struct {
	Ma, Ten, User, SQL, MongDoi, KetQua string
	Dat                                 bool
}

// kiemTraQuyen chạy các câu lệnh cố định bằng đúng user của vai trò. Câu ghi dữ liệu nằm trong
// transaction và luôn ROLLBACK, nên dù phân quyền sai thì dữ liệu cũng không đổi.
func (a *App) kiemTraQuyen(s *Session) []QuyenRow {
	var out []QuyenRow
	try := func(ma, ten, role, q string, bichan bool, before func(*DB) ([]any, error)) {
		acc := a.cfg.Roles[role]
		row := QuyenRow{Ma: ma, Ten: ten, User: acc.User, SQL: q, MongDoi: "Chạy được"}
		if bichan {
			row.MongDoi = "MySQL từ chối (lỗi 1142)"
		}
		err := func() error {
			tx, err := a.pools.Role[role].Begin()
			if err != nil {
				return err
			}
			defer tx.Rollback()
			db := &DB{db: tx, user: a.cfg.mysqlUser(acc), log: s.Log}
			var args []any
			if before != nil {
				if args, err = before(db); err != nil {
					return err
				}
				row.SQL = showSQL(q, args)
			}
			if strings.HasPrefix(q, "UPDATE") {
				res, err := db.Exec(q, args...)
				if err == nil {
					n, _ := res.RowsAffected()
					row.KetQua = fmt.Sprintf("Chạy được, %d dòng (đã hoàn tác)", n)
				}
				return err
			}
			t, err := queryTable(db, q, args...)
			row.KetQua = fmt.Sprintf("Chạy được, %d dòng", len(t.Rows))
			if len(args) > 0 {
				row.KetQua += " (đã hoàn tác)"
			}
			return err
		}()
		if err != nil {
			row.KetQua = err.Error()
			row.Dat = bichan && strings.Contains(err.Error(), "1142")
		} else {
			row.Dat = !bichan
		}
		out = append(out, row)
	}
	try("TC38", "Trưởng phòng đọc bảng gốc", "TruongPhong", "SELECT * FROM THIETBI", true, nil)
	try("TC39", "Trưởng phòng đọc báo cáo", "TruongPhong", "SELECT * FROM vw_BC_PhanBo", false, nil)
	try("TC40", "Quản lý sửa trực tiếp bảng bảo trì", "QuanLyThietBi", "UPDATE BAOTRI SET ChiPhi = 0", true, nil)
	try("TC40", "Quản lý hoàn tất bảo trì qua procedure", "QuanLyThietBi", "CALL sp_HoanTatBaoTri(?, ?)", false, func(db *DB) ([]any, error) {
		bt, err := queryOne(db, "SELECT MaBT FROM BAOTRI WHERE TrangThai = 'Đang thực hiện' ORDER BY MaBT LIMIT 1")
		if err != nil || bt["MaBT"] != "" {
			return []any{bt["MaBT"], 0}, err
		}
		// Không có phiếu đang mở: tạo tạm một phiếu trong cùng transaction.
		tb, err := queryOne(db, "SELECT MaTB FROM THIETBI WHERE TinhTrang = 'Sẵn sàng' ORDER BY MaTB LIMIT 1")
		if err != nil {
			return nil, err
		}
		if tb["MaTB"] == "" {
			return nil, errors.New("Cần ít nhất một thiết bị Sẵn sàng hoặc một phiếu đang bảo trì để thử")
		}
		moi, err := queryOne(db, "CALL sp_GhiNhanBaoTri(?, ?, ?)", tb["MaTB"], "Thử phân quyền", nil)
		return []any{moi["MaBaoTri"], 0}, err
	})
	return out
}

func (a *App) taiBackup(w http.ResponseWriter, r *http.Request, s *Session) {
	script, err := func() (string, error) {
		db, err := a.openAdmin()
		if err != nil {
			return "", err
		}
		defer db.Close()
		c, err := db.Conn(r.Context())
		if err != nil {
			return "", err
		}
		defer c.Close()
		return dumpDB(r.Context(), c, a.cfg.Database)
	}()
	if err != nil {
		a.flash(w, r, s, "/an-toan", "", err)
		return
	}
	w.Header().Set("Content-Type", "application/sql; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+a.cfg.Database+`_backup_`+time.Now().Format("20060102_1504")+`.sql"`)
	_, _ = io.WriteString(w, script)
}

var csvCols = []string{"MaTB", "TenTB", "SoSerial", "MaLoai", "MaPB", "NgayMua", "GiaTri", "HanBaoHanh"}

// csvMau: file mẫu để thử import. loai=loi có dòng thứ 3 mang ngày mua ở tương lai.
func (a *App) csvMau(w http.ResponseWriter, r *http.Request, s *Session) {
	name, day := "thietbi_moi.csv", time.Now().AddDate(0, 0, -7)
	bad, so := day, "90"
	if r.URL.Query().Get("loai") == "loi" {
		name, bad, so = "thietbi_moi_co_dong_sai.csv", time.Now().AddDate(0, 0, 5), "91" // mã khác file đúng
	}
	bh := day.AddDate(2, 0, 0).Format("2006-01-02")
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	_, _ = io.WriteString(w, "\uFEFF")
	c := csv.NewWriter(w)
	_ = c.Write(csvCols)
	_ = c.Write([]string{"TB" + so + "1", "Laptop Dell Latitude 3450", "IMP-" + so + "1", "LTB02", "PB04", day.Format("2006-01-02"), "18500000", bh})
	_ = c.Write([]string{"TB" + so + "2", "Màn hình LG 24 inch", "IMP-" + so + "2", "LTB03", "PB05", bad.Format("2006-01-02"), "3200000", bh})
	_ = c.Write([]string{"TB" + so + "3", "Máy in HP LaserJet", "IMP-" + so + "3", "LTB04", "PB03", day.Format("2006-01-02"), "5400000", ""})
	c.Flush()
}

// readCSV đọc file, chấp nhận dấu phẩy hoặc chấm phẩy (Excel bản tiếng Việt lưu bằng chấm phẩy).
func readCSV(b []byte) ([][]string, error) {
	b = bytes.TrimPrefix(b, []byte("\uFEFF"))
	head, _, _ := bytes.Cut(b, []byte("\n"))
	c := csv.NewReader(bytes.NewReader(b))
	if bytes.Count(head, []byte(";")) > bytes.Count(head, []byte(",")) {
		c.Comma = ';'
	}
	rows, err := c.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("File CSV sai định dạng: %v", err)
	}
	if len(rows) < 2 {
		return nil, errors.New("File không có dòng dữ liệu nào")
	}
	for i := range rows[0] {
		rows[0][i] = strings.TrimSpace(rows[0][i])
	}
	if strings.Join(rows[0], ",") != strings.Join(csvCols, ",") {
		return nil, errors.New("Dòng đầu phải là: " + strings.Join(csvCols, ","))
	}
	return rows[1:], nil
}

// importCSV thêm từng dòng vào THIETBI trong một transaction: trigger T1 kiểm tra từng dòng,
// một dòng sai thì hủy cả file (giống LOAD DATA INFILE).
func (a *App) importCSV(r *http.Request, s *Session) (int, error) {
	f, _, err := r.FormFile("file")
	if err != nil {
		return 0, errors.New("Chọn một file CSV không quá 1 MB")
	}
	defer f.Close()
	b, err := io.ReadAll(f)
	if err != nil {
		return 0, errors.New("Không đọc được file")
	}
	rows, err := readCSV(b)
	if err != nil {
		return 0, err
	}
	tx, err := a.pools.Role[s.Role].Begin()
	if err != nil {
		return 0, errors.New(friendlyError(err))
	}
	defer tx.Rollback()
	db := &DB{db: tx, user: a.cfg.mysqlUser(a.cfg.Roles[s.Role]), log: s.Log}
	q := "INSERT INTO THIETBI (" + strings.Join(csvCols, ", ") + ") VALUES (?, ?, ?, ?, ?, ?, ?, ?)"
	for i, row := range rows {
		args := make([]any, len(row))
		for j, v := range row {
			args[j] = nullIfEmpty(v)
		}
		if _, err := db.Exec(q, args...); err != nil {
			return 0, fmt.Errorf("Dòng %d (%s): %s. Không có dòng nào được thêm.", i+2, row[0], friendlyError(err))
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, errors.New(friendlyError(err))
	}
	return len(rows), nil
}
