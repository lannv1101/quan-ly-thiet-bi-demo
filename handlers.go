package main

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ======================================================= PHÒNG BAN & NHÂN VIÊN (Admin)

func (a *App) phongBan(w http.ResponseWriter, r *http.Request, s *Session) {
	db := a.db(s)
	pb := r.URL.Query().Get("pb")
	if pb == "" {
		pb = "PB01"
	}
	data := map[string]any{"PB": pb}
	var err error
	load(data, &err, "DSPB", db, "SELECT MaPB, TenPB, ViTri, SoDienThoai FROM PHONGBAN ORDER BY MaPB")
	load(data, &err, "DSNV", db, "SELECT MaNV, HoTen, GioiTinh, NgaySinh, Email, SoDienThoai, ChucVu, MaPB, TrangThai FROM NHANVIEN WHERE MaPB = ? ORDER BY MaNV", pb)
	if err != nil {
		data["LoadErr"] = friendlyError(err)
	}
	if ma := r.URL.Query().Get("suapb"); ma != "" {
		data["SuaPB"], _ = queryOne(db, "SELECT * FROM PHONGBAN WHERE MaPB = ?", ma)
	}
	if ma := r.URL.Query().Get("suanv"); ma != "" {
		data["SuaNV"], _ = queryOne(db, "SELECT * FROM NHANVIEN WHERE MaNV = ?", ma)
	}
	a.page(w, r, s, "phongban", "Phòng ban & nhân viên", data)
}

func (a *App) phongBanLuu(w http.ResponseWriter, r *http.Request, s *Session) {
	f := func(k string) string { return strings.TrimSpace(r.FormValue(k)) }
	back := "/phong-ban?pb=" + url.QueryEscape(f("MaPB"))
	if f("MaPB") == "" || f("TenPB") == "" {
		a.flashErr(w, r, s, back, "Nhập mã và tên phòng ban")
		return
	}
	var err error
	if r.FormValue("mode") == "sua" {
		_, err = a.db(s).Exec("UPDATE PHONGBAN SET TenPB = ?, ViTri = ?, SoDienThoai = ? WHERE MaPB = ?",
			f("TenPB"), nullIfEmpty(f("ViTri")), nullIfEmpty(f("SoDienThoai")), f("MaPB"))
	} else {
		_, err = a.db(s).Exec("INSERT INTO PHONGBAN (MaPB, TenPB, ViTri, SoDienThoai) VALUES (?, ?, ?, ?)",
			f("MaPB"), f("TenPB"), nullIfEmpty(f("ViTri")), nullIfEmpty(f("SoDienThoai")))
	}
	a.flash(w, r, s, back, "Đã lưu phòng ban "+f("MaPB"), err)
}

func (a *App) nhanVienLuu(w http.ResponseWriter, r *http.Request, s *Session) {
	f := func(k string) string { return strings.TrimSpace(r.FormValue(k)) }
	back := "/phong-ban?pb=" + url.QueryEscape(f("MaPB"))
	if f("MaNV") == "" || f("HoTen") == "" || f("MaPB") == "" {
		a.flashErr(w, r, s, back, "Nhập mã, họ tên và phòng ban của nhân viên")
		return
	}
	args := []any{f("HoTen"), f("GioiTinh"), nullIfEmpty(f("NgaySinh")), nullIfEmpty(f("Email")), nullIfEmpty(f("SoDienThoai")),
		nullIfEmpty(f("ChucVu")), f("MaPB"), f("TrangThai"), f("MaNV")}
	var err error
	if r.FormValue("mode") == "sua" {
		_, err = a.db(s).Exec(`UPDATE NHANVIEN SET HoTen = ?, GioiTinh = ?, NgaySinh = ?, Email = ?, SoDienThoai = ?,
			ChucVu = ?, MaPB = ?, TrangThai = ? WHERE MaNV = ?`, args...)
	} else {
		_, err = a.db(s).Exec(`INSERT INTO NHANVIEN (HoTen, GioiTinh, NgaySinh, Email, SoDienThoai, ChucVu, MaPB, TrangThai, MaNV)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, args...)
	}
	a.flash(w, r, s, back, "Đã lưu nhân viên "+f("MaNV"), err)
}

// ======================================================= LOẠI THIẾT BỊ

func (a *App) loaiTB(w http.ResponseWriter, r *http.Request, s *Session) {
	data := map[string]any{}
	t, err := queryTable(a.db(s), `SELECT l.MaLoai, l.TenLoai, l.MoTa, COUNT(tb.MaTB) AS SoThietBi
		FROM LOAITHIETBI l LEFT JOIN THIETBI tb ON tb.MaLoai = l.MaLoai
		GROUP BY l.MaLoai, l.TenLoai, l.MoTa ORDER BY l.MaLoai`)
	data["DS"] = t
	if err != nil {
		data["LoadErr"] = friendlyError(err)
	}
	if ma := r.URL.Query().Get("sua"); ma != "" {
		data["Sua"], _ = queryOne(a.db(s), "SELECT * FROM LOAITHIETBI WHERE MaLoai = ?", ma)
	}
	a.page(w, r, s, "loaitb", "Loại thiết bị", data)
}

func (a *App) loaiTBLuu(w http.ResponseWriter, r *http.Request, s *Session) {
	f := func(k string) string { return strings.TrimSpace(r.FormValue(k)) }
	if f("MaLoai") == "" || f("TenLoai") == "" {
		a.flashErr(w, r, s, "/loai-tb", "Nhập mã và tên loại")
		return
	}
	var err error
	if r.FormValue("mode") == "sua" {
		_, err = a.db(s).Exec("UPDATE LOAITHIETBI SET TenLoai = ?, MoTa = ? WHERE MaLoai = ?", f("TenLoai"), nullIfEmpty(f("MoTa")), f("MaLoai"))
	} else {
		_, err = a.db(s).Exec("INSERT INTO LOAITHIETBI (MaLoai, TenLoai, MoTa) VALUES (?, ?, ?)", f("MaLoai"), f("TenLoai"), nullIfEmpty(f("MoTa")))
	}
	a.flash(w, r, s, "/loai-tb", "Đã lưu loại thiết bị "+f("MaLoai"), err)
}

// ======================================================= THIẾT BỊ

var tinhTrang = []string{"Sẵn sàng", "Đang sử dụng", "Đang bảo trì", "Hỏng", "Thanh lý"}

func (a *App) thietBi(w http.ResponseWriter, r *http.Request, s *Session) {
	db := a.db(s)
	q := r.URL.Query()
	tk, pb, tt := strings.TrimSpace(q.Get("q")), q.Get("pb"), q.Get("tt")
	data := map[string]any{"Q": tk, "PB": pb, "TT": tt, "TinhTrang": tinhTrang, "CanEdit": s.can("AQ")}
	var err error
	// Danh sách phòng ban lấy từ view (mọi vai trò được xem view này).
	load(data, &err, "DSPB", db, "SELECT MaPB, TenPB FROM vw_BC_ChiPhiPhongBan ORDER BY MaPB")
	t, e := queryTable(db, "CALL sp_TraCuuThietBi(?, ?, ?)", nullIfEmpty(tk), nullIfEmpty(pb), nullIfEmpty(tt))
	data["DS"] = t
	if err == nil {
		err = e
	}
	if e == nil {
		// Thêm cột giá trị còn lại bằng function fn_GiaTriConLai.
		t.Cols = append(t.Cols, "GiaTriConLai")
		for _, row := range t.Rows {
			v, e := queryOne(db, "SELECT fn_GiaTriConLai(?) AS v", row["MaTB"])
			if e == nil {
				row["GiaTriConLai"] = v["v"]
			}
		}
	}
	if s.can("AQ") {
		load(data, &err, "DSLoai", db, "SELECT MaLoai, TenLoai FROM LOAITHIETBI ORDER BY MaLoai")
	}
	if err != nil {
		data["LoadErr"] = friendlyError(err)
	}
	a.page(w, r, s, "thietbi", "Thiết bị", data)
}

func (a *App) thietBiThem(w http.ResponseWriter, r *http.Request, s *Session) {
	f := func(k string) string { return strings.TrimSpace(r.FormValue(k)) }
	if f("MaTB") == "" || f("TenTB") == "" || f("NgayMua") == "" || f("GiaTri") == "" {
		a.flashErr(w, r, s, "/thiet-bi", "Nhập đủ mã, tên, ngày mua và giá trị")
		return
	}
	gia, err := strconv.ParseInt(strings.ReplaceAll(f("GiaTri"), ".", ""), 10, 64)
	if err != nil || gia <= 0 {
		a.flashErr(w, r, s, "/thiet-bi", "Giá trị phải lớn hơn 0")
		return
	}
	_, err = queryTable(a.db(s), "CALL sp_ThemThietBi(?, ?, ?, ?, ?, ?, ?, ?)",
		f("MaTB"), f("TenTB"), nullIfEmpty(f("SoSerial")), f("MaLoai"), f("MaPB"), f("NgayMua"), gia, nullIfEmpty(f("HanBaoHanh")))
	a.flash(w, r, s, "/thiet-bi?q="+url.QueryEscape(f("MaTB")), "Thêm thiết bị thành công", err)
}

func (a *App) thietBiDieuChuyen(w http.ResponseWriter, r *http.Request, s *Session) {
	ma, pb := strings.TrimSpace(r.FormValue("MaTB")), r.FormValue("MaPBMoi")
	_, err := queryTable(a.db(s), "CALL sp_DieuChuyenThietBi(?, ?)", ma, pb)
	a.flash(w, r, s, "/thiet-bi?q="+url.QueryEscape(ma), "Điều chuyển "+ma+" sang "+pb+" thành công", err)
}

func (a *App) thietBiLichSu(w http.ResponseWriter, r *http.Request, s *Session) {
	ma := strings.TrimSpace(r.URL.Query().Get("ma"))
	data := map[string]any{"Ma": ma}
	t, err := queryTable(a.db(s), "CALL sp_LichSuThietBi(?)", ma)
	data["DS"] = t
	if err != nil {
		data["LoadErr"] = friendlyError(err)
	}
	a.page(w, r, s, "lichsu", "Lịch sử thiết bị "+ma, data)
}

// ======================================================= CẤP PHÁT – THU HỒI

func (a *App) capPhat(w http.ResponseWriter, r *http.Request, s *Session) {
	db := a.db(s)
	data := map[string]any{}
	var err error
	load(data, &err, "DSTB", db, "SELECT MaTB, TenTB FROM THIETBI WHERE TinhTrang = 'Sẵn sàng' ORDER BY MaTB")
	load(data, &err, "DSNV", db, "SELECT MaNV, HoTen FROM NHANVIEN WHERE TrangThai = 'Đang làm' ORDER BY MaNV")
	load(data, &err, "DS", db, "SELECT MaPhieu, MaTB, TenTB, MaNV, HoTen, NgayCap, SoNgaySuDung FROM vw_BC_DangCapPhat ORDER BY NgayCap DESC, MaPhieu DESC")
	if err != nil {
		data["LoadErr"] = friendlyError(err)
	}
	a.page(w, r, s, "capphat", "Cấp phát – thu hồi", data)
}

// pick: ô nhập tay (để demo trường hợp lỗi) được ưu tiên hơn ô chọn.
func pick(r *http.Request, typed, chosen string) string {
	if v := strings.TrimSpace(r.FormValue(typed)); v != "" {
		return strings.ToUpper(v)
	}
	return r.FormValue(chosen)
}

func (a *App) capPhatTao(w http.ResponseWriter, r *http.Request, s *Session) {
	tb, nv := pick(r, "MaTBTay", "MaTB"), pick(r, "MaNVTay", "MaNV")
	if tb == "" || nv == "" {
		a.flashErr(w, r, s, "/cap-phat", "Chọn thiết bị và nhân viên nhận")
		return
	}
	row, err := queryOne(a.db(s), "CALL sp_CapPhatThietBi(?, ?, ?, ?, @ma_phieu)", tb, nv, s.MaNV, nullIfEmpty(r.FormValue("GhiChu")))
	a.flash(w, r, s, "/cap-phat", fmt.Sprintf("Cấp phát thành công, mã phiếu %s (%s → %s)", row["MaPhieuMoi"], tb, nv), err)
}

func (a *App) thuHoi(w http.ResponseWriter, r *http.Request, s *Session) {
	tb := strings.ToUpper(strings.TrimSpace(r.FormValue("MaTB")))
	if tb == "" {
		a.flashErr(w, r, s, "/cap-phat", "Nhập mã thiết bị cần thu hồi")
		return
	}
	row, err := queryOne(a.db(s), "CALL sp_ThuHoiThietBi(?, ?, ?)", tb, r.FormValue("TinhTrang"), nullIfEmpty(r.FormValue("GhiChu")))
	a.flash(w, r, s, "/cap-phat", fmt.Sprintf("Thu hồi %s thành công (phiếu %s, tình trạng %s)", tb, row["MaPhieu"], r.FormValue("TinhTrang")), err)
}

func (a *App) thuHoiNghiViec(w http.ResponseWriter, r *http.Request, s *Session) {
	row, err := queryOne(a.db(s), "CALL sp_ThuHoiTheoNhanVienNghiViec()")
	a.flash(w, r, s, "/cap-phat", "Đã thu hồi "+row["SoPhieuDaThuHoi"]+" phiếu của nhân viên nghỉ việc", err)
}

// ======================================================= BẢO TRÌ

func (a *App) baoTri(w http.ResponseWriter, r *http.Request, s *Session) {
	db := a.db(s)
	data := map[string]any{"TB": r.URL.Query().Get("tb")}
	var err error
	load(data, &err, "DSTB", db, "SELECT MaTB, TenTB, TinhTrang FROM THIETBI WHERE TinhTrang <> 'Thanh lý' ORDER BY MaTB")
	load(data, &err, "DangLam", db, `SELECT b.MaBT, b.MaTB, tb.TenTB, b.NgayBatDau, b.NoiDung, b.DonViThucHien
		FROM BAOTRI b JOIN THIETBI tb ON tb.MaTB = b.MaTB WHERE b.TrangThai = 'Đang thực hiện' ORDER BY b.MaBT DESC`)
	load(data, &err, "DaXong", db, `SELECT b.MaBT, b.MaTB, tb.TenTB, b.NgayKetThuc, b.NoiDung, b.ChiPhi
		FROM BAOTRI b JOIN THIETBI tb ON tb.MaTB = b.MaTB WHERE b.TrangThai = 'Hoàn thành' ORDER BY b.NgayKetThuc DESC LIMIT 8`)
	if err != nil {
		data["LoadErr"] = friendlyError(err)
	}
	a.page(w, r, s, "baotri", "Bảo trì", data)
}

func (a *App) baoTriGhiNhan(w http.ResponseWriter, r *http.Request, s *Session) {
	tb := pick(r, "MaTBTay", "MaTB")
	nd := strings.TrimSpace(r.FormValue("NoiDung"))
	if tb == "" || nd == "" {
		a.flashErr(w, r, s, "/bao-tri", "Chọn thiết bị và nhập nội dung bảo trì")
		return
	}
	row, err := queryOne(a.db(s), "CALL sp_GhiNhanBaoTri(?, ?, ?)", tb, nd, nullIfEmpty(r.FormValue("DonVi")))
	a.flash(w, r, s, "/bao-tri", "Đã ghi nhận bảo trì "+row["MaBaoTri"]+" cho "+tb, err)
}

func (a *App) baoTriHoanTat(w http.ResponseWriter, r *http.Request, s *Session) {
	bt := strings.ToUpper(strings.TrimSpace(r.FormValue("MaBT")))
	cp, err := strconv.ParseInt(strings.ReplaceAll(strings.TrimSpace(r.FormValue("ChiPhi")), ".", ""), 10, 64)
	if bt == "" || err != nil || cp < 0 {
		a.flashErr(w, r, s, "/bao-tri", "Nhập mã bảo trì và chi phí (số, không âm)")
		return
	}
	_, err = queryTable(a.db(s), "CALL sp_HoanTatBaoTri(?, ?)", bt, cp)
	a.flash(w, r, s, "/bao-tri", "Hoàn tất bảo trì "+bt+", chi phí "+money(strconv.FormatInt(cp, 10))+" đ", err)
}

// ======================================================= NHẬT KÝ

func (a *App) nhatKy(w http.ResponseWriter, r *http.Request, s *Session) {
	ma := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("ma")))
	data := map[string]any{"Ma": ma}
	t, err := queryTable(a.db(s), `SELECT MaNK, ThoiGian, MaTB, HanhDong, GiaTriCu, GiaTriMoi, NguoiThucHien
		FROM NHATKY_THIETBI WHERE (? = '' OR MaTB = ?) ORDER BY MaNK DESC LIMIT 200`, ma, ma)
	data["DS"] = t
	if err != nil {
		data["LoadErr"] = friendlyError(err)
	}
	a.page(w, r, s, "nhatky", "Nhật ký thiết bị", data)
}

// ======================================================= BÁO CÁO

type report struct {
	Key, Name, SQL     string
	BarLabel, BarValue string // cột dùng vẽ biểu đồ (rỗng = không vẽ)
}

var reports = []report{
	{"tinh-trang", "Tình trạng", "SELECT TinhTrang, SoLuong, TongGiaTri FROM vw_BC_TinhTrang ORDER BY SoLuong DESC", "TinhTrang", "SoLuong"},
	{"phan-bo", "Phân bổ", "SELECT MaPB, TenPB, TenLoai, SoLuong, TongGiaTri FROM vw_BC_PhanBo ORDER BY MaPB, TenLoai", "", ""},
	{"chi-phi-pb", "Chi phí phòng ban", "SELECT MaPB, TenPB, ChiPhiMua, ChiPhiBaoTri, TongChiPhi FROM vw_BC_ChiPhiPhongBan ORDER BY TongChiPhi DESC", "TenPB", "TongChiPhi"},
	{"chi-phi-nam", "Chi phí theo năm", "SELECT Nam, ChiPhiMua, ChiPhiBaoTri, TongChiPhi FROM vw_BC_ChiPhiTheoNam ORDER BY Nam", "Nam", "TongChiPhi"},
	{"dang-cap-phat", "Đang cấp phát", "SELECT MaPhieu, MaTB, TenTB, TenLoai, MaNV, HoTen, PhongBanNhanVien, NgayCap, SoNgaySuDung FROM vw_BC_DangCapPhat ORDER BY PhongBanNhanVien, MaPhieu", "", ""},
	{"kiem-ke", "Kiểm kê (cursor)", "CALL sp_KiemKeTheoPhongBan()", "TenPB", "TongThietBi"},
}

func findReport(key string) report {
	for _, rp := range reports {
		if rp.Key == key {
			return rp
		}
	}
	return reports[0]
}

// Bar là một thanh của biểu đồ cột ngang.
type Bar struct {
	Label, Value string
	Pct          float64
}

func makeBars(t *Table, labelCol, valueCol string) []Bar {
	var bars []Bar
	max := 0.0
	for _, row := range t.Rows {
		v, _ := strconv.ParseFloat(row[valueCol], 64)
		if v > max {
			max = v
		}
	}
	for _, row := range t.Rows {
		v, _ := strconv.ParseFloat(row[valueCol], 64)
		pct := 0.0
		if max > 0 {
			pct = v * 100 / max
		}
		bars = append(bars, Bar{Label: row[labelCol], Value: cell(valueCol, row[valueCol]), Pct: pct})
	}
	return bars
}

func (a *App) baoCao(w http.ResponseWriter, r *http.Request, s *Session) {
	db := a.db(s)
	rp := findReport(r.URL.Query().Get("tab"))
	data := map[string]any{"Reports": reports, "Tab": rp}
	// 4 chỉ số tổng quan lấy từ vw_BC_TinhTrang.
	if tt, err := queryTable(db, "SELECT TinhTrang, SoLuong FROM vw_BC_TinhTrang"); err == nil {
		k := map[string]int{}
		total := 0
		for _, row := range tt.Rows {
			n, _ := strconv.Atoi(row["SoLuong"])
			k[row["TinhTrang"]] = n
			total += n
		}
		data["KPI"] = map[string]int{"Tong": total, "DSD": k["Đang sử dụng"], "SS": k["Sẵn sàng"], "XL": k["Đang bảo trì"] + k["Hỏng"]}
	}
	t, err := queryTable(db, rp.SQL)
	data["DS"] = t
	if err != nil {
		data["LoadErr"] = friendlyError(err)
	} else {
		if rp.BarLabel != "" {
			data["Bars"] = makeBars(t, rp.BarLabel, rp.BarValue)
			data["BarTitle"] = labels[rp.BarValue] + " theo " + strings.ToLower(labels[rp.BarLabel])
		}
	}
	a.page(w, r, s, "baocao", "Báo cáo", data)
}

func (a *App) baoCaoCSV(w http.ResponseWriter, r *http.Request, s *Session) {
	rp := findReport(r.URL.Query().Get("tab"))
	t, err := queryTable(a.db(s), rp.SQL)
	if err != nil {
		http.Error(w, friendlyError(err), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="bao-cao-`+rp.Key+`.csv"`)
	var b strings.Builder
	b.WriteString("\uFEFF") // BOM để Excel đọc đúng tiếng Việt
	q := func(v string) string { return `"` + strings.ReplaceAll(v, `"`, `""`) + `"` }
	var head []string
	for _, c := range t.Cols {
		head = append(head, q(labels[c]+" ("+c+")"))
	}
	b.WriteString(strings.Join(head, ",") + "\r\n")
	for _, row := range t.Rows {
		var line []string
		for _, c := range t.Cols {
			line = append(line, q(row[c]))
		}
		b.WriteString(strings.Join(line, ",") + "\r\n")
	}
	_, _ = w.Write([]byte(b.String()))
}

// ======================================================= THIẾT BỊ CỦA TÔI

func (a *App) cuaToi(w http.ResponseWriter, r *http.Request, s *Session) {
	data := map[string]any{}
	t, err := queryTable(a.db(s), "SELECT MaPhieu, MaTB, TenTB, TenLoai, NgayCap, SoNgaySuDung FROM vw_BC_DangCapPhat WHERE MaNV = ? ORDER BY NgayCap", s.MaNV)
	data["DS"] = t
	if err != nil {
		data["LoadErr"] = friendlyError(err)
	} else {
		maxDays := 0
		for _, row := range t.Rows {
			if n, _ := strconv.Atoi(row["SoNgaySuDung"]); n > maxDays {
				maxDays = n
			}
		}
		data["SoTB"], data["MaxDays"] = len(t.Rows), maxDays
	}
	a.page(w, r, s, "cuatoi", "Thiết bị của tôi", data)
}
