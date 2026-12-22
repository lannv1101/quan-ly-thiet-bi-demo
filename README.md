# QLThietBi – ứng dụng demo (Go + MySQL)

Ứng dụng web demo cho đồ án IE103 Nhóm 6 “Quản lý thiết bị trong các phòng ban của công ty”.
Mọi nghiệp vụ gọi stored procedure, function, view có sẵn trong `QLThietBi_full.sql`;
ứng dụng không viết lại logic nghiệp vụ, lỗi nghiệp vụ hiện nguyên văn câu `SIGNAL` từ CSDL.

## Cần cài

- MySQL Server 8.0 (kèm MySQL Workbench)
- Go 1.21 trở lên: https://go.dev/dl/

## Chạy

Cách nhanh (không cần Go): dùng file chạy sẵn ở thư mục ngoài, xem `HUONG_DAN.txt`.

Chạy từ mã nguồn:

```
go run .
```

Chương trình hỏi thông tin kết nối MySQL (Enter = mặc định `127.0.0.1:3306`, user `root`, CSDL `QLThietBi`),
tự nạp `sql/QLThietBi_full.sql` (đã nhúng sẵn trong chương trình) rồi mở http://127.0.0.1:8080.
Thêm `-no-setup` để bỏ qua bước hỏi và dùng nguyên `config.json`.

Tài khoản đăng nhập (mật khẩu `123456`):

| Tài khoản | Vai trò | Màn hình |
|---|---|---|
| admin | Admin | Tất cả 9 màn hình |
| ql.khoa, ql.nhi | Quản lý thiết bị | Loại TB, Thiết bị, Cấp phát – thu hồi, Bảo trì, Nhật ký, Báo cáo, Của tôi |
| tp.binh, tp.dung, tp.giang | Trưởng phòng | Thiết bị (chỉ xem), Báo cáo, Của tôi |
| nv.cuong, nv.hai, nv.huong | Nhân viên | Thiết bị của tôi |
| nv.son | Nhân viên | Bị khóa – dùng để thử lỗi đăng nhập |

## SQL console (khung dưới đáy trang)

- Mọi câu SQL ứng dụng gửi xuống MySQL đều hiện ở khung **SQL console**: thời gian, user MySQL đã chạy, thời gian chạy, số dòng, lỗi (nếu có). Câu mới nhất ở dưới cùng.
- **Kéo mép trên** của khung để đổi chiều cao; **bấm chữ "SQL console"** để ẩn / hiện; nút **Xóa log** để làm sạch trước khi quay demo. Chiều cao và trạng thái ẩn được trình duyệt nhớ.
- Câu lệnh gọi procedure, function, view có trong **slide / báo cáo** được **đóng khung cam, tô nền** và gắn nhãn 📌 ghi rõ slide số mấy, mục nào của báo cáo (ví dụ `sp_CapPhatThietBi — Slide 12 · BC 4.1.1`). Dòng ⚡ cho biết các trigger chạy kèm (Slide 13 · BC 4.1.2).
- Ô **"Chỉ câu có trong slide / báo cáo"** lọc bớt các câu SELECT nạp trang, chỉ để lại các câu cần trình bày.
- Mật khẩu truyền vào `sp_DangNhap` được che thành `'******'`.
- Bảng đối chiếu nằm trong `sqllog.go` (`docMap`, `triggerMap`); sửa số slide ở đó nếu deck thay đổi.

## Cách ứng dụng kết nối MySQL (phân quyền 2 lớp)

- Màn hình đăng nhập dùng user `u_dangnhap` – chỉ có quyền `EXECUTE` trên `sp_DangNhap`.
- Đăng nhập xong, mọi thao tác dùng user MySQL của vai trò (`u_admin`, `u_quanly`, `u_truongphong`, `u_nhanvien`).
  Vì vậy thao tác vượt quyền bị chính MySQL từ chối, không chỉ bị ẩn trên giao diện.
- Thông tin kết nối nằm trong `config.json`. Trên Render, app tự tạo 5 user `u_*` với mật khẩu suy ra từ `DB_PASSWORD`, không dùng mật khẩu trong `config.json`.

## Bảng màn hình ↔ SQL

| Màn hình | Đường dẫn | SQL gọi |
|---|---|---|
| Đăng nhập | /dang-nhap | `CALL sp_DangNhap` |
| Phòng ban & NV | /phong-ban | `SELECT/INSERT/UPDATE PHONGBAN, NHANVIEN` |
| Loại thiết bị | /loai-tb | `SELECT/INSERT/UPDATE LOAITHIETBI` |
| Thiết bị | /thiet-bi | `sp_TraCuuThietBi`, `fn_GiaTriConLai`, `sp_ThemThietBi`, `sp_DieuChuyenThietBi`, `sp_LichSuThietBi` |
| Cấp phát – thu hồi | /cap-phat | `sp_CapPhatThietBi`, `sp_ThuHoiThietBi`, `sp_ThuHoiTheoNhanVienNghiViec` (cursor), `vw_BC_DangCapPhat` |
| Bảo trì | /bao-tri | `sp_GhiNhanBaoTri`, `sp_HoanTatBaoTri` |
| Nhật ký | /nhat-ky | `SELECT NHATKY_THIETBI` (do trigger ghi) |
| Báo cáo | /bao-cao | 5 view `vw_BC_*`, `sp_KiemKeTheoPhongBan` (cursor), xuất CSV |
| An toàn thông tin (Admin) | /an-toan | Thử quyền bằng `u_truongphong`, `u_quanly`; backup, kiểm tra restore; import CSV vào `THIETBI` |
| Thiết bị của tôi | /cua-toi | `vw_BC_DangCapPhat WHERE MaNV = ?` |

## Gặp lỗi

| Thông báo | Cách xử lý |
|---|---|
| `Access denied for user 'u_dangnhap'@'localhost'` | Chưa chạy lại bản `QLThietBi_full.sql` mới nhất (có user `u_dangnhap`). |
| `Access denied ... @'127.0.0.1'` hoặc `'::1'` | MySQL đang bật `skip_name_resolve`. Tạm thời điền tài khoản `root` vào `root_fallback` trong `config.json` (mọi vai trò dùng root – mất phần phân quyền CSDL), hoặc tạo thêm các user với host `'127.0.0.1'`. |
| `go: ... missing go.sum entry` | Chạy `go mod tidy` khi có Internet. |
| Port 8080 đang bận | Đổi `listen` trong `config.json`, ví dụ `127.0.0.1:8090`. |

## Cấu trúc mã nguồn

```
main.go       khởi động, định tuyến, phiên đăng nhập, menu theo vai trò
db.go         đọc config, mở kết nối theo vai trò, chạy truy vấn, dịch lỗi MySQL
handlers.go   xử lý từng màn hình
antoan.go     màn hình An toàn thông tin (thử quyền, import CSV)
backup.go     tạo file backup .sql, kiểm tra restore trên CSDL phụ
cloud.go      chạy trên Render + Aiven: biến môi trường, tạo user theo vai trò, cập nhật procedure
templates/    giao diện HTML (html/template)
static/       style.css
config.json   thông tin kết nối MySQL
```
