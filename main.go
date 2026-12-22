package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"flag"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
)

//go:embed templates/*.html
var tplFS embed.FS

//go:embed static/*
var staticFS embed.FS

// Session lưu người đăng nhập và thông báo một lần (flash).
type Session struct {
	User, Role, MaNV, HoTen, MaPB string
	FlashOK, FlashErr             string
	Log                           *SQLLog
}

type App struct {
	cfg      *Config
	pools    *Pools
	tpl      *template.Template
	mu       sync.Mutex
	sessions map[string]*Session
}

// Menu và quyền vào màn hình (A = Admin, Q = Quản lý thiết bị, T = Trưởng phòng, N = Nhân viên).
type MenuItem struct{ Path, Name, Roles string }

var menu = []MenuItem{
	{"/phong-ban", "Phòng ban & NV", "A"},
	{"/loai-tb", "Loại thiết bị", "AQ"},
	{"/thiet-bi", "Thiết bị", "AQT"},
	{"/cap-phat", "Cấp phát – thu hồi", "AQ"},
	{"/bao-tri", "Bảo trì", "AQ"},
	{"/nhat-ky", "Nhật ký", "AQ"},
	{"/bao-cao", "Báo cáo", "AQT"},
	{"/an-toan", "An toàn thông tin", "A"},
	{"/cua-toi", "Thiết bị của tôi", "AQTN"},
}

var roleCode = map[string]string{"Admin": "A", "QuanLyThietBi": "Q", "TruongPhong": "T", "NhanVien": "N"}
var roleName = map[string]string{"Admin": "Admin", "QuanLyThietBi": "Quản lý thiết bị", "TruongPhong": "Trưởng phòng", "NhanVien": "Nhân viên"}

func (s *Session) can(roles string) bool { return strings.Contains(roles, roleCode[s.Role]) }

func main() {
	noSetup := flag.Bool("no-setup", false, "bỏ qua bước hỏi kết nối, dùng nguyên config.json")
	flag.Parse()
	cfg, err := loadConfig("config.json")
	if err != nil {
		fail("Không đọc được config.json", err)
	}
	if cloudMode() {
		cloudSeed(cfg)
	} else if !*noSetup {
		interactiveSetup(cfg)
	}
	pools, err := openPools(cfg)
	if err != nil {
		fail("Không mở được kết nối MySQL", err)
	}
	if err := pools.Login.Ping(); err != nil {
		fail("Không kết nối được MySQL bằng user đăng nhập. Kiểm tra MySQL đang chạy và đã nạp dữ liệu mẫu.", err)
	}
	app := &App{cfg: cfg, pools: pools, sessions: map[string]*Session{}}
	app.tpl = template.Must(template.New("").Funcs(funcs).ParseFS(tplFS, "templates/*.html"))

	mux := http.NewServeMux()
	st, _ := fs.Sub(staticFS, "static")
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(st))))
	mux.HandleFunc("/dang-nhap", app.login)
	mux.HandleFunc("/dang-xuat", app.logout)
	mux.HandleFunc("/sql-log/xoa", app.clearSQLLog)
	mux.HandleFunc("/", app.home)

	app.route(mux, "/phong-ban", "A", app.phongBan)
	app.routePost(mux, "/phong-ban/luu", "A", app.phongBanLuu)
	app.routePost(mux, "/nhan-vien/luu", "A", app.nhanVienLuu)
	app.route(mux, "/loai-tb", "AQ", app.loaiTB)
	app.routePost(mux, "/loai-tb/luu", "AQ", app.loaiTBLuu)
	app.route(mux, "/thiet-bi", "AQT", app.thietBi)
	app.routePost(mux, "/thiet-bi/them", "AQ", app.thietBiThem)
	app.routePost(mux, "/thiet-bi/dieu-chuyen", "AQ", app.thietBiDieuChuyen)
	app.route(mux, "/thiet-bi/lich-su", "AQ", app.thietBiLichSu)
	app.route(mux, "/cap-phat", "AQ", app.capPhat)
	app.routePost(mux, "/cap-phat/tao", "AQ", app.capPhatTao)
	app.routePost(mux, "/cap-phat/thu-hoi", "AQ", app.thuHoi)
	app.routePost(mux, "/cap-phat/nghi-viec", "AQ", app.thuHoiNghiViec)
	app.route(mux, "/bao-tri", "AQ", app.baoTri)
	app.routePost(mux, "/bao-tri/ghi-nhan", "AQ", app.baoTriGhiNhan)
	app.routePost(mux, "/bao-tri/hoan-tat", "AQ", app.baoTriHoanTat)
	app.route(mux, "/nhat-ky", "AQ", app.nhatKy)
	app.route(mux, "/bao-cao", "AQT", app.baoCao)
	app.route(mux, "/bao-cao/csv", "AQT", app.baoCaoCSV)
	app.route(mux, "/cua-toi", "AQTN", app.cuaToi)
	app.route(mux, "/an-toan", "A", app.anToan)
	app.route(mux, "/an-toan/csv-mau", "A", app.csvMau)
	app.routePost(mux, "/an-toan/backup", "A", app.taiBackup)

	ln, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		fail("Không mở được cổng "+cfg.Listen+" (có thể app đang chạy ở cửa sổ khác – hãy đóng cửa sổ đó).", err)
	}
	url := "http://" + cfg.Listen
	fmt.Println("\n==============================================================")
	fmt.Println("  ✔ App đang chạy: " + url)
	fmt.Println("  Tài khoản (mật khẩu 123456): admin · ql.khoa · tp.dung · nv.hai")
	fmt.Println("  GIỮ CỬA SỔ NÀY MỞ trong lúc demo. Đóng cửa sổ (hoặc Ctrl+C) để dừng.")
	fmt.Println("==============================================================")
	if !cloudMode() {
		openBrowser(url)
	}
	log.Fatal(http.Serve(ln, mux))
}

// route bọc handler: bắt buộc đăng nhập và đúng vai trò.
func (a *App) route(mux *http.ServeMux, path, roles string, h func(http.ResponseWriter, *http.Request, *Session)) {
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		s := a.session(r)
		if s == nil {
			http.Redirect(w, r, "/dang-nhap", http.StatusSeeOther)
			return
		}
		if !s.can(roles) {
			http.Error(w, "Vai trò của bạn không được vào màn hình này", http.StatusForbidden)
			return
		}
		h(w, r, s)
	})
}

// routePost: route ghi dữ liệu chỉ nhận POST, để mở một đường link không thể sửa dữ liệu.
func (a *App) routePost(mux *http.ServeMux, path, roles string, h func(http.ResponseWriter, *http.Request, *Session)) {
	a.route(mux, path, roles, func(w http.ResponseWriter, r *http.Request, s *Session) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "Thao tác này phải gửi từ biểu mẫu trên trang (POST)", http.StatusMethodNotAllowed)
			return
		}
		h(w, r, s)
	})
}

// db trả về kết nối MySQL theo vai trò của người đăng nhập.
func (a *App) db(s *Session) *DB {
	return &DB{db: a.pools.Role[s.Role], user: a.cfg.mysqlUser(a.cfg.Roles[s.Role]), log: s.Log}
}

func (a *App) session(r *http.Request) *Session {
	c, err := r.Cookie("qltb")
	if err != nil {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.sessions[c.Value]
}

func newToken() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (a *App) home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	s := a.session(r)
	if s == nil {
		http.Redirect(w, r, "/dang-nhap", http.StatusSeeOther)
		return
	}
	for _, m := range menu {
		if s.can(m.Roles) {
			http.Redirect(w, r, m.Path, http.StatusSeeOther)
			return
		}
	}
}

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	data := map[string]any{"User": ""}
	tmp := &SQLLog{Temp: true}
	data["SQLLog"] = tmp
	if r.Method == http.MethodPost {
		user := strings.TrimSpace(r.FormValue("user"))
		pass := r.FormValue("pass")
		data["User"] = user
		if user == "" || pass == "" {
			data["Err"] = "Nhập tên đăng nhập và mật khẩu"
		} else if row, err := queryOne(&DB{db: a.pools.Login, user: a.cfg.mysqlUser(a.cfg.Login), log: tmp}, "CALL sp_DangNhap(?, ?)", user, pass); err != nil {
			data["Err"] = friendlyError(err)
		} else if _, ok := a.pools.Role[row["VaiTro"]]; !ok {
			data["Err"] = "config.json chưa có kết nối cho vai trò " + row["VaiTro"]
		} else {
			tmp.Temp = false
			tok := newToken()
			a.mu.Lock()
			a.sessions[tok] = &Session{User: row["TenDangNhap"], Role: row["VaiTro"], MaNV: row["MaNV"], HoTen: row["HoTen"], MaPB: row["MaPB"], Log: tmp}
			a.mu.Unlock()
			http.SetCookie(w, &http.Cookie{Name: "qltb", Value: tok, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
	}
	a.render(w, "login.html", data)
}

// clearSQLLog xóa nhật ký SQL của phiên rồi quay lại trang đang xem.
func (a *App) clearSQLLog(w http.ResponseWriter, r *http.Request) {
	if s := a.session(r); s != nil && s.Log != nil && r.Method == http.MethodPost {
		s.Log.clear()
	}
	back := "/"
	if u, err := url.Parse(r.Header.Get("Referer")); err == nil && strings.HasPrefix(u.Path, "/") {
		back = u.Path
		if u.RawQuery != "" {
			back += "?" + u.RawQuery
		}
	}
	http.Redirect(w, r, back, http.StatusSeeOther)
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("qltb"); err == nil {
		a.mu.Lock()
		delete(a.sessions, c.Value)
		a.mu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: "qltb", Value: "", Path: "/", MaxAge: -1})
	http.Redirect(w, r, "/dang-nhap", http.StatusSeeOther)
}

// flash ghi thông báo rồi chuyển hướng (Post/Redirect/Get).
func (a *App) flash(w http.ResponseWriter, r *http.Request, s *Session, to string, ok string, err error) {
	a.mu.Lock()
	if err != nil {
		s.FlashErr = friendlyError(err)
	} else {
		s.FlashOK = ok
	}
	a.mu.Unlock()
	http.Redirect(w, r, to, http.StatusSeeOther)
}

func (a *App) flashErr(w http.ResponseWriter, r *http.Request, s *Session, to, msg string) {
	a.mu.Lock()
	s.FlashErr = msg
	a.mu.Unlock()
	http.Redirect(w, r, to, http.StatusSeeOther)
}

// page dựng trang trong khung chung (menu theo vai trò + thông báo).
func (a *App) page(w http.ResponseWriter, r *http.Request, s *Session, tpl, title string, data map[string]any) {
	a.mu.Lock()
	ok, bad := s.FlashOK, s.FlashErr
	s.FlashOK, s.FlashErr = "", ""
	a.mu.Unlock()
	var items []MenuItem
	for _, m := range menu {
		if s.can(m.Roles) {
			items = append(items, m)
		}
	}
	if data == nil {
		data = map[string]any{}
	}
	data["S"] = s
	data["RoleName"] = roleName[s.Role]
	data["Menu"] = items
	data["Active"] = "/" + strings.Split(strings.TrimPrefix(r.URL.Path, "/"), "/")[0]
	data["Title"] = title
	data["OK"], data["Err"] = ok, bad
	data["Body"] = tpl
	data["SQLLog"] = s.Log
	a.render(w, "layout.html", data)
}

func (a *App) render(w http.ResponseWriter, name string, data map[string]any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := a.tpl.ExecuteTemplate(w, name, data); err != nil {
		log.Println("template:", err)
	}
}

// ----------------------------------------------------------------- template helpers

var labels = map[string]string{
	"MaPB": "Mã PB", "TenPB": "Phòng ban", "ViTri": "Vị trí", "SoDienThoai": "Điện thoại",
	"MaNV": "Mã NV", "HoTen": "Họ tên", "GioiTinh": "Giới tính", "NgaySinh": "Ngày sinh", "Email": "Email",
	"ChucVu": "Chức vụ", "TrangThai": "Trạng thái", "MaLoai": "Mã loại", "TenLoai": "Loại", "MoTa": "Mô tả",
	"MaTB": "Mã TB", "TenTB": "Thiết bị", "SoSerial": "Serial", "NgayMua": "Ngày mua", "GiaTri": "Giá trị (đ)",
	"HanBaoHanh": "Hạn BH", "TinhTrang": "Tình trạng", "GhiChu": "Ghi chú", "NguoiDangGiu": "Người giữ",
	"MaPhieu": "Phiếu", "NgayCap": "Ngày cấp", "NgayThuHoi": "Ngày thu hồi", "SoNgaySuDung": "Số ngày",
	"PhongBanNhanVien": "Phòng ban NV", "MaBT": "Mã BT", "NgayBatDau": "Bắt đầu", "NgayKetThuc": "Kết thúc",
	"NoiDung": "Nội dung", "DonViThucHien": "Đơn vị", "ChiPhi": "Chi phí (đ)", "MaNK": "#", "ThoiGian": "Thời gian",
	"HanhDong": "Hành động", "GiaTriCu": "Giá trị cũ", "GiaTriMoi": "Giá trị mới", "NguoiThucHien": "Người thực hiện",
	"SoLuong": "Số lượng", "TongGiaTri": "Tổng giá trị (đ)", "ChiPhiMua": "Chi phí mua (đ)", "ChiPhiBaoTri": "Chi phí bảo trì (đ)",
	"TongChiPhi": "Tổng chi phí (đ)", "Nam": "Năm", "TongThietBi": "Tổng TB", "DangSuDung": "Đang dùng", "Hong": "Hỏng",
	"GiaTriConLai": "Giá trị còn lại (đ)", "Loai": "Loại", "Ma": "Mã", "TuNgay": "Từ ngày", "DenNgay": "Đến ngày",
	"SoThietBi": "Số TB",
}

var moneyCols = regexp.MustCompile(`^(GiaTri|ChiPhi|TongGiaTri|ChiPhiMua|ChiPhiBaoTri|TongChiPhi|GiaTriConLai)$`)
var reDate = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})( (\d{2}:\d{2})(:\d{2})?)?$`)

func money(v string) string {
	if v == "" {
		return ""
	}
	neg := strings.HasPrefix(v, "-")
	v = strings.TrimPrefix(v, "-")
	if i := strings.Index(v, "."); i >= 0 {
		v = v[:i]
	}
	var b strings.Builder
	for i, c := range v {
		if i > 0 && (len(v)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

func cell(col, v string) string {
	if moneyCols.MatchString(col) {
		return money(v)
	}
	if m := reDate.FindStringSubmatch(v); m != nil {
		out := m[3] + "/" + m[2] + "/" + m[1]
		if m[5] != "" {
			out += " " + m[5]
		}
		return out
	}
	return v
}

var badgeClass = map[string]string{"Đang sử dụng": "dsd", "Sẵn sàng": "ss", "Đang bảo trì": "bt", "Hỏng": "h", "Thanh lý": "tl",
	"Đang thực hiện": "bt", "Hoàn thành": "ss", "Đang làm": "ss", "Nghỉ việc": "tl"}

var funcs = template.FuncMap{
	"label": func(c string) string {
		if l, ok := labels[c]; ok {
			return l
		}
		return c
	},
	"cell":  cell,
	"money": money,
	"badge": func(v string) template.HTML {
		if c, ok := badgeClass[v]; ok {
			return template.HTML(`<span class="bd ` + c + `">` + template.HTMLEscapeString(v) + `</span>`)
		}
		return template.HTML(template.HTMLEscapeString(v))
	},
	"isStatus": func(c string) bool { return c == "TinhTrang" || c == "TrangThai" },
	"isNum": func(c string) bool {
		return moneyCols.MatchString(c) || c == "SoLuong" || c == "SoNgaySuDung" || c == "TongThietBi" || c == "DangSuDung" || c == "Hong"
	},
	"eq2": func(a, b any) bool { return fmt.Sprint(a) == fmt.Sprint(b) },
	"pct": func(v, max float64) float64 {
		if max <= 0 {
			return 0
		}
		return v * 100 / max
	},
}
