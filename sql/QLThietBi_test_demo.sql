/* =====================================================================
   FILE KIỂM THỬ / KỊCH BẢN DEMO - QLThietBi (chạy SAU file QLThietBi_full.sql)
   Mỗi khối có thể chạy riêng (bôi đen + Ctrl + Enter) để quay video demo.
   ===================================================================== */
USE QLThietBi;

-- ---------------------------------------------------------------
-- 0. Xem nhanh dữ liệu sau khi nhập (trigger đã tự cập nhật tình trạng)
-- ---------------------------------------------------------------
SELECT MaTB, TenTB, MaPB, TinhTrang FROM THIETBI;
SELECT * FROM NHATKY_THIETBI;           -- nhật ký do trigger ghi khi nhập phiếu

-- ---------------------------------------------------------------
-- 1. XÁC THỰC
-- ---------------------------------------------------------------
CALL sp_DangNhap('ql.khoa', '123456');   -- thành công, trả về vai trò QuanLyThietBi
CALL sp_DangNhap('ql.khoa', 'sai_mk');   -- lỗi: Sai tên đăng nhập hoặc mật khẩu
CALL sp_DangNhap('nv.son',  '123456');   -- lỗi: Tài khoản đã bị khóa

-- ---------------------------------------------------------------
-- 2. STORED PROCEDURE + TRIGGER
-- ---------------------------------------------------------------
-- 2.1 Thêm thiết bị mới
CALL sp_ThemThietBi('TB021','Dell Latitude 5440','DLL54-N001','LTB02','PB02',
                    CURDATE(), 23500000, DATE_ADD(CURDATE(), INTERVAL 3 YEAR));
-- Trigger T1 chặn ngày mua trong tương lai:
CALL sp_ThemThietBi('TB022','Laptop lỗi ngày','ERR-001','LTB02','PB02',
                    DATE_ADD(CURDATE(), INTERVAL 5 DAY), 10000000, NULL);
-- CHECK chặn giá trị âm:
CALL sp_ThemThietBi('TB023','Laptop giá âm','ERR-002','LTB02','PB02',
                    CURDATE(), -5, NULL);

-- 2.2 Cấp phát TB021 cho NV003 (trigger T4 -> "Đang sử dụng", trigger T2 ghi nhật ký)
CALL sp_CapPhatThietBi('TB021','NV003','NV012','Cấp máy mới', @maphieu);
SELECT @maphieu;
SELECT MaTB, TinhTrang FROM THIETBI WHERE MaTB = 'TB021';

-- Trigger T3 chặn cấp phát thiết bị đang có người dùng:
CALL sp_CapPhatThietBi('TB021','NV020','NV012',NULL, @maphieu);
-- Trigger T3 chặn cấp phát thiết bị hỏng:
CALL sp_CapPhatThietBi('TB011','NV020','NV012',NULL, @maphieu);

-- 2.3 Thu hồi (trigger T6 -> "Sẵn sàng")
CALL sp_ThuHoiThietBi('TB021','Tốt','Nhân viên trả máy');
SELECT MaTB, TinhTrang FROM THIETBI WHERE MaTB = 'TB021';
-- Trigger T5 chặn sửa phiếu đã thu hồi:
UPDATE PHIEUCAPPHAT SET GhiChu = 'sửa thử' WHERE MaPhieu = 'PCP001';

-- 2.4 Điều chuyển phòng ban
CALL sp_DieuChuyenThietBi('TB010','PB04');      -- thành công
CALL sp_DieuChuyenThietBi('TB001','PB04');      -- lỗi: đang sử dụng

-- 2.5 Bảo trì (trigger T7 -> "Đang bảo trì", T8 -> "Sẵn sàng")
CALL sp_GhiNhanBaoTri('TB017','Máy chiếu bị mờ','Epson Việt Nam');
SELECT MaTB, TinhTrang FROM THIETBI WHERE MaTB = 'TB017';
CALL sp_HoanTatBaoTri('BT013', 450000);
SELECT MaTB, TinhTrang FROM THIETBI WHERE MaTB = 'TB017';

-- 2.6 Tra cứu & lịch sử
CALL sp_TraCuuThietBi('Dell', NULL, NULL);
CALL sp_TraCuuThietBi(NULL, 'PB04', 'Đang sử dụng');
CALL sp_LichSuThietBi('TB003');

-- 2.7 Nhật ký thay đổi
SELECT * FROM NHATKY_THIETBI ORDER BY MaNK DESC;

-- ---------------------------------------------------------------
-- 3. FUNCTION
-- ---------------------------------------------------------------
SELECT MaPB, TenPB, fn_TongGiaTriPhongBan(MaPB) AS TongGiaTri FROM PHONGBAN;
SELECT MaNV, HoTen, fn_SoThietBiDangGiu(MaNV) AS SoTB FROM NHANVIEN
WHERE fn_SoThietBiDangGiu(MaNV) > 0;
SELECT MaTB, TenTB, NgayMua, GiaTri,
       fn_GiaTriConLai(MaTB)    AS GiaTriConLai,
       fn_TongChiPhiBaoTri(MaTB) AS ChiPhiBaoTri
FROM THIETBI;

-- ---------------------------------------------------------------
-- 4. CURSOR
-- ---------------------------------------------------------------
-- 4.1 Nhân viên NV019 (thủ kho, đang giữ TB013) nghỉ việc -> thu hồi tự động
UPDATE NHANVIEN SET TrangThai = 'Nghỉ việc' WHERE MaNV = 'NV019';
CALL sp_ThuHoiTheoNhanVienNghiViec();
SELECT MaTB, TinhTrang FROM THIETBI WHERE MaTB = 'TB013';

-- 4.2 Kiểm kê theo phòng ban
CALL sp_KiemKeTheoPhongBan();

-- ---------------------------------------------------------------
-- 5. REPORT
-- ---------------------------------------------------------------
SELECT * FROM vw_BC_TinhTrang;
SELECT * FROM vw_BC_PhanBo ORDER BY MaPB;
SELECT * FROM vw_BC_ChiPhiPhongBan ORDER BY TongChiPhi DESC;
SELECT * FROM vw_BC_ChiPhiTheoNam ORDER BY Nam;
SELECT * FROM vw_BC_DangCapPhat ORDER BY PhongBanNhanVien;

-- ---------------------------------------------------------------
-- 6. PHÂN QUYỀN (đăng nhập Workbench bằng từng user để thử)
-- ---------------------------------------------------------------
SHOW GRANTS FOR 'u_quanly'@'localhost'      USING 'r_quanly_tb';
SHOW GRANTS FOR 'u_truongphong'@'localhost' USING 'r_truongphong';
-- Đăng nhập u_truongphong rồi chạy:  SELECT * FROM QLThietBi.THIETBI;   -> bị từ chối
--                                   SELECT * FROM QLThietBi.vw_BC_PhanBo; -> được phép
-- Đăng nhập u_quanly rồi chạy:       UPDATE QLThietBi.BAOTRI SET ChiPhi = 0; -> bị từ chối (đã REVOKE)
--                                   CALL QLThietBi.sp_HoanTatBaoTri(...);  -> được phép
