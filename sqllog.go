package main

import (
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
)

// ===================== SQL console =====================
// Mỗi câu SQL ứng dụng gửi xuống MySQL được ghi lại cho phiên đăng nhập và
// hiện ở khung "SQL console" dưới đáy trang. Câu nào gọi đối tượng có trong
// slide / báo cáo (procedure, function, view, trigger được kích hoạt) thì
// được đóng khung, tô màu và ghi rõ slide số mấy, mục nào của báo cáo.

const maxLog = 150

// SQLEntry là một câu SQL đã thực thi.
type SQLEntry struct {
	Seq      int
	Time     string
	User     string // user MySQL đã chạy câu lệnh (u_quanly, u_dangnhap…)
	SQL      string // câu lệnh đã ghép tham số (để hiển thị)
	Ms       string
	Result   string // "12 dòng", "1 dòng bị ảnh hưởng"…
	Err      string
	Refs     []DocRef // đối tượng có trong slide / báo cáo
	Triggers string   // trigger được kích hoạt kèm theo
}

// DocRef: một đối tượng CSDL và nơi nó xuất hiện trong slide / báo cáo.
type DocRef struct{ Name, Where string }

// Hot cho biết câu lệnh này có cần đóng khung hay không.
func (e SQLEntry) Hot() bool { return len(e.Refs) > 0 || e.Triggers != "" }

// SQLLog là nhật ký SQL của một phiên.
type SQLLog struct {
	Temp  bool // nhật ký tạm của màn hình đăng nhập (chưa có phiên)
	mu    sync.Mutex
	seq   int
	Items []SQLEntry
}

func (l *SQLLog) add(e SQLEntry) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.seq++
	e.Seq = l.seq
	l.Items = append(l.Items, e)
	if len(l.Items) > maxLog {
		l.Items = l.Items[len(l.Items)-maxLog:]
	}
}

// Snapshot trả về bản sao để template đọc an toàn.
func (l *SQLLog) Snapshot() []SQLEntry {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]SQLEntry(nil), l.Items...)
}

// Clearable: chỉ phiên đã đăng nhập mới có nút xóa log.
func (l *SQLLog) Clearable() bool { return !l.Temp }

func (l *SQLLog) clear() {
	l.mu.Lock()
	l.Items = nil
	l.mu.Unlock()
}

// HotCount: số câu có trong slide / báo cáo.
func (l *SQLLog) HotCount() int {
	n := 0
	for _, e := range l.Snapshot() {
		if e.Hot() {
			n++
		}
	}
	return n
}

// sqlRunner: *sql.DB hoặc *sql.Tx.
type sqlRunner interface {
	Query(query string, args ...any) (*sql.Rows, error)
	Exec(query string, args ...any) (sql.Result, error)
}

// DB bọc *sql.DB (hoặc *sql.Tx): mọi Query / Exec đều được ghi vào nhật ký SQL của phiên.
type DB struct {
	db   sqlRunner
	user string
	log  *SQLLog
}

func (d *DB) Query(q string, args ...any) (*sql.Rows, time.Time, error) {
	start := time.Now()
	rows, err := d.db.Query(q, args...)
	return rows, start, err
}

// record được gọi khi câu lệnh đã chạy xong (đã đọc hết kết quả).
func (d *DB) record(q string, args []any, start time.Time, result string, err error) {
	if d.log == nil {
		return
	}
	e := SQLEntry{
		Time:   start.Format("15:04:05.000"),
		User:   d.user,
		SQL:    showSQL(q, args),
		Ms:     fmt.Sprintf("%.1f ms", float64(time.Since(start).Microseconds())/1000),
		Result: result,
	}
	if err != nil {
		e.Err = friendlyError(err)
	}
	e.Refs, e.Triggers = docRefs(q)
	d.log.add(e)
}

func (d *DB) Exec(q string, args ...any) (sql.Result, error) {
	start := time.Now()
	res, err := d.db.Exec(q, args...)
	result := ""
	if err == nil {
		if n, e := res.RowsAffected(); e == nil {
			result = fmt.Sprintf("%d dòng bị ảnh hưởng", n)
		}
	}
	d.record(q, args, start, result, err)
	return res, err
}

var reSpace = regexp.MustCompile(`\s+`)

// showSQL ghép tham số vào câu lệnh để người xem đọc được (chỉ để hiển thị).
// Mật khẩu truyền vào sp_DangNhap được che lại.
func showSQL(q string, args []any) string {
	q = strings.TrimSpace(reSpace.ReplaceAllString(q, " "))
	hidePass := strings.Contains(q, "sp_DangNhap")
	var b strings.Builder
	i := 0
	for _, ch := range q {
		if ch == '?' && i < len(args) {
			v := args[i]
			if hidePass && i == 1 {
				b.WriteString("'******'")
			} else {
				b.WriteString(sqlLiteral(v))
			}
			i++
			continue
		}
		b.WriteRune(ch)
	}
	return b.String()
}

func sqlLiteral(v any) string {
	switch x := v.(type) {
	case nil:
		return "NULL"
	case int, int64, int32, float64:
		return fmt.Sprint(x)
	case []byte:
		return "'" + strings.ReplaceAll(string(x), "'", "''") + "'"
	default:
		return "'" + strings.ReplaceAll(fmt.Sprint(x), "'", "''") + "'"
	}
}

// ---- Đối tượng CSDL có trong slide và báo cáo ----
// Slide: số trang trong deck 20 slide. BC: mục trong file báo cáo Word.
var docMap = []DocRef{
	{"sp_DangNhap", "Slide 15 · BC 4.2.1 (xác thực)"},
	{"sp_ThemThietBi", "Slide 12 · BC 4.1.1"},
	{"sp_CapPhatThietBi", "Slide 12 (code mẫu) · BC 4.1.1 (code mẫu)"},
	{"sp_ThuHoiThietBi", "Slide 12 · BC 4.1.1"},
	{"sp_DieuChuyenThietBi", "Slide 12 · BC 4.1.1"},
	{"sp_GhiNhanBaoTri", "Slide 12 · BC 4.1.1"},
	{"sp_HoanTatBaoTri", "Slide 12 · BC 4.1.1"},
	{"sp_TraCuuThietBi", "Slide 12 · BC 4.1.1"},
	{"sp_LichSuThietBi", "Slide 12 · BC 4.1.1"},
	{"sp_ThuHoiTheoNhanVienNghiViec", "Slide 14 (cursor) · BC 4.1.4 (code mẫu)"},
	{"sp_KiemKeTheoPhongBan", "Slide 14 (cursor) · BC 4.1.4"},
	{"fn_TongGiaTriPhongBan", "Slide 14 · BC 4.1.3"},
	{"fn_SoThietBiDangGiu", "Slide 14 · BC 4.1.3"},
	{"fn_GiaTriConLai", "Slide 14 · BC 4.1.3 (code mẫu)"},
	{"fn_TongChiPhiBaoTri", "Slide 14 · BC 4.1.3"},
	{"vw_BC_TinhTrang", "Slide 17 · BC 4.3"},
	{"vw_BC_PhanBo", "Slide 17 (biểu đồ) · BC 4.3"},
	{"vw_BC_ChiPhiPhongBan", "Slide 17 · BC 4.3"},
	{"vw_BC_ChiPhiTheoNam", "Slide 17 · BC 4.3"},
	{"vw_BC_DangCapPhat", "Slide 16 (export) · Slide 17 · BC 4.2.3, 4.3"},
}

// Trigger chạy kèm khi gọi procedure (Slide 13 · BC 4.1.2).
var triggerMap = map[string]string{
	"sp_ThemThietBi":                "T1 trg_ThietBi_BI",
	"sp_CapPhatThietBi":             "T3 trg_CapPhat_BI → T4 trg_CapPhat_AI → T2 trg_ThietBi_AU",
	"sp_ThuHoiThietBi":              "T5 trg_CapPhat_BU → T6 trg_CapPhat_AU → T2 trg_ThietBi_AU",
	"sp_ThuHoiTheoNhanVienNghiViec": "mỗi phiếu: T5 → T6 → T2",
	"sp_DieuChuyenThietBi":          "T2 trg_ThietBi_AU",
	"sp_GhiNhanBaoTri":              "T7 trg_BaoTri_AI → T2 trg_ThietBi_AU",
	"sp_HoanTatBaoTri":              "T8 trg_BaoTri_AU → T2 trg_ThietBi_AU",
}

func docRefs(q string) ([]DocRef, string) {
	var refs []DocRef
	trig := ""
	for _, d := range docMap {
		if strings.Contains(q, d.Name) {
			refs = append(refs, d)
			if t, ok := triggerMap[d.Name]; ok {
				trig = t + " (Slide 13 · BC 4.1.2)"
			}
		}
	}
	return refs, trig
}
