# Deploy miễn phí: Aiven (MySQL) + Render (web)

Mã nguồn đã có trên GitHub: `lannv1101/quan-ly-thiet-bi-demo`.
App tự đọc cấu hình từ biến môi trường và **tự nạp `sql/QLThietBi_full.sql` lần chạy đầu**, nên không cần mở Workbench.

## Phần 1. Tạo MySQL miễn phí trên Aiven (khoảng 5 phút)

1. Vào https://console.aiven.io/signup, đăng ký (có thể dùng tài khoản Google/GitHub).
2. Bấm **Create service** → chọn **MySQL** → chọn gói **Free** → chọn vùng gần nhất → **Create service**.
3. Chờ trạng thái chuyển sang **Running** (1 đến 3 phút).
4. Ở tab **Overview**, phần **Connection information**, ghi lại 4 giá trị: **Host**, **Port**, **User** (thường là `avnadmin`), **Password** (bấm biểu tượng con mắt để hiện).
5. Cũng ở đó, bấm **Download** cạnh **CA certificate** để tải file `ca.pem`.

## Phần 2. Chạy app trên Render (khoảng 5 phút)

1. Vào https://dashboard.render.com/register, đăng ký bằng **GitHub** (tài khoản `lannv1101`).
2. Bấm **New +** → **Blueprint**. Nếu Render hỏi quyền truy cập GitHub, cho phép repo `quan-ly-thiet-bi-demo`.
3. Chọn repo `quan-ly-thiet-bi-demo` → Render đọc file `render.yaml` và hỏi các biến:
   - `DB_HOST`: Host ở Aiven
   - `DB_PORT`: Port ở Aiven
   - `DB_USER`: `avnadmin`
   - `DB_PASSWORD`: Password ở Aiven
   - `DB_CA_CERT`: mở file `ca.pem` bằng TextEdit, copy **toàn bộ** nội dung (kể cả dòng `-----BEGIN CERTIFICATE-----` và `-----END CERTIFICATE-----`) rồi dán vào
4. Bấm **Apply** / **Deploy Blueprint**. Lần đầu build mất khoảng 3 đến 5 phút.
5. Mở service `quan-ly-thiet-bi` → tab **Logs**. Thấy dòng `✔ Nạp xong ...` và `App đang chạy` là xong.
6. Link cho cả nhóm nằm ở đầu trang service, dạng `https://quan-ly-thiet-bi-xxxx.onrender.com`.

## Lưu ý

- Gói free của Render **ngủ sau khoảng 15 phút không ai truy cập**; người mở đầu tiên phải chờ khoảng 1 phút.
- **User theo vai trò:** mỗi lần khởi động, app dùng `avnadmin` để tạo (nếu chưa có) 5 user `u_admin`, `u_quanly`, `u_truongphong`, `u_nhanvien`, `u_dangnhap`, rồi chạy bằng các user này. Mật khẩu được suy ra từ `DB_PASSWORD`, không cần nhập thêm biến nào. Xem **Logs**:
  - `Mỗi vai trò đang dùng user MySQL riêng.` → phân quyền MySQL đang có hiệu lực.
  - `Không gán được ROLE ...` → `avnadmin` thiếu quyền `ROLE_ADMIN`; app cấp quyền trực tiếp cho từng user, kết quả phân quyền như nhau.
  - `App dùng avnadmin cho mọi vai trò` → không tạo được user; phân quyền chỉ còn ở giao diện.
- **Cập nhật procedure / function:** khi file SQL có thay đổi, chỉ cần deploy lại, app tự tạo lại phần khác biệt và giữ nguyên dữ liệu. Thay đổi về bảng, trigger, view hoặc quyền thì cần nạp lại từ đầu như dưới đây.
- Muốn đưa dữ liệu về ban đầu: trên Render thêm biến `DB_SEED` = `1`, bấm **Manual Deploy → Deploy latest commit**, chờ xong thì **xóa** biến `DB_SEED` (nếu không, mỗi lần khởi động sẽ nạp lại).
- Nếu log báo lỗi có chữ `SUPER privilege` hoặc `binary logging` khi tạo function/trigger: chụp log gửi lại để xử lý.
