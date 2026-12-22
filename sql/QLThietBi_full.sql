/* =====================================================================
   ĐỒ ÁN IE103 - QUẢN LÝ THÔNG TIN - NHÓM 6
   Đề tài : QUẢN LÝ THIẾT BỊ TRONG CÁC PHÒNG BAN CỦA CÔNG TY
   HQT CSDL: MySQL 8.0 (chạy trên MySQL Workbench)
   Thứ tự chạy: chạy toàn bộ file 1 lần (Ctrl + Shift + Enter)
     PHẦN 1. Tạo CSDL + bảng + khóa + ràng buộc
     PHẦN 2. Trigger      (tạo TRƯỚC khi nhập dữ liệu để trigger tự cập nhật tình trạng)
     PHẦN 3. Function
     PHẦN 4. Stored Procedure (gồm 2 procedure dùng Cursor)
     PHẦN 5. Dữ liệu mẫu
     PHẦN 6. Report (View)
     PHẦN 7. An toàn thông tin: xác thực, phân quyền
     PHẦN 8. Backup / Restore / Import / Export (lệnh tham khảo)
   ===================================================================== */

DROP DATABASE IF EXISTS QLThietBi;
CREATE DATABASE QLThietBi CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE QLThietBi;

/* =====================================================================
   PHẦN 1. TẠO BẢNG
   ===================================================================== */

-- 1. PHONGBAN: mỗi phòng ban có mã riêng, tên, vị trí và số điện thoại
CREATE TABLE PHONGBAN (
    MaPB        VARCHAR(10)  PRIMARY KEY,
    TenPB       VARCHAR(100) NOT NULL UNIQUE,
    ViTri       VARCHAR(100),
    SoDienThoai VARCHAR(15)
);

-- 2. NHANVIEN: nhân viên thuộc đúng 1 phòng ban
CREATE TABLE NHANVIEN (
    MaNV      VARCHAR(10)  PRIMARY KEY,
    HoTen     VARCHAR(100) NOT NULL,
    GioiTinh  ENUM('Nam','Nữ') NOT NULL,
    NgaySinh  DATE,
    Email     VARCHAR(100) UNIQUE,
    SoDienThoai VARCHAR(15),
    ChucVu    VARCHAR(50),
    MaPB      VARCHAR(10)  NOT NULL,
    TrangThai ENUM('Đang làm','Nghỉ việc') NOT NULL DEFAULT 'Đang làm',
    CONSTRAINT FK_NV_PB FOREIGN KEY (MaPB) REFERENCES PHONGBAN(MaPB)
);

-- 3. LOAITHIETBI: nhóm thiết bị (máy tính, máy in, màn hình, ...)
CREATE TABLE LOAITHIETBI (
    MaLoai  VARCHAR(10)  PRIMARY KEY,
    TenLoai VARCHAR(100) NOT NULL UNIQUE,
    MoTa    VARCHAR(255)
);

-- 4. THIETBI: từng thiết bị cụ thể, thuộc 1 loại và do 1 phòng ban quản lý
CREATE TABLE THIETBI (
    MaTB       VARCHAR(10)  PRIMARY KEY,
    TenTB      VARCHAR(100) NOT NULL,
    SoSerial   VARCHAR(50)  UNIQUE,
    MaLoai     VARCHAR(10)  NOT NULL,
    MaPB       VARCHAR(10)  NOT NULL,
    NgayMua    DATE         NOT NULL,
    GiaTri     DECIMAL(15,0) NOT NULL,
    HanBaoHanh DATE,
    TinhTrang  ENUM('Sẵn sàng','Đang sử dụng','Đang bảo trì','Hỏng','Thanh lý')
               NOT NULL DEFAULT 'Sẵn sàng',
    GhiChu     VARCHAR(255),
    CONSTRAINT FK_TB_LOAI FOREIGN KEY (MaLoai) REFERENCES LOAITHIETBI(MaLoai),
    CONSTRAINT FK_TB_PB   FOREIGN KEY (MaPB)   REFERENCES PHONGBAN(MaPB),
    CONSTRAINT CK_TB_GiaTri CHECK (GiaTri > 0)
);

-- 5. PHIEUCAPPHAT: 1 lần bàn giao thiết bị cho 1 nhân viên.
--    NgayThuHoi = NULL nghĩa là nhân viên vẫn đang giữ thiết bị.
CREATE TABLE PHIEUCAPPHAT (
    MaPhieu    VARCHAR(10) PRIMARY KEY,
    MaTB       VARCHAR(10) NOT NULL,
    MaNV       VARCHAR(10) NOT NULL,          -- người nhận
    NguoiCap   VARCHAR(10) NOT NULL,          -- người bàn giao (nhân viên IT)
    NgayCap    DATE        NOT NULL,
    NgayThuHoi DATE        NULL,
    TinhTrangKhiThuHoi ENUM('Tốt','Hỏng') NULL,
    GhiChu     VARCHAR(255),
    CONSTRAINT FK_PCP_TB  FOREIGN KEY (MaTB)     REFERENCES THIETBI(MaTB),
    CONSTRAINT FK_PCP_NV  FOREIGN KEY (MaNV)     REFERENCES NHANVIEN(MaNV),
    CONSTRAINT FK_PCP_NC  FOREIGN KEY (NguoiCap) REFERENCES NHANVIEN(MaNV),
    CONSTRAINT CK_PCP_Ngay CHECK (NgayThuHoi IS NULL OR NgayThuHoi >= NgayCap),
    CONSTRAINT CK_PCP_ThuHoi CHECK (
        (NgayThuHoi IS NULL     AND TinhTrangKhiThuHoi IS NULL) OR
        (NgayThuHoi IS NOT NULL AND TinhTrangKhiThuHoi IS NOT NULL))
);

-- 6. BAOTRI: các lần bảo trì / sửa chữa thiết bị và chi phí
CREATE TABLE BAOTRI (
    MaBT        VARCHAR(10) PRIMARY KEY,
    MaTB        VARCHAR(10) NOT NULL,
    NgayBatDau  DATE        NOT NULL,
    NgayKetThuc DATE        NULL,
    NoiDung     VARCHAR(255) NOT NULL,
    DonViThucHien VARCHAR(100),
    ChiPhi      DECIMAL(15,0) NOT NULL DEFAULT 0,
    TrangThai   ENUM('Đang thực hiện','Hoàn thành') NOT NULL DEFAULT 'Đang thực hiện',
    CONSTRAINT FK_BT_TB FOREIGN KEY (MaTB) REFERENCES THIETBI(MaTB),
    CONSTRAINT CK_BT_ChiPhi CHECK (ChiPhi >= 0),
    CONSTRAINT CK_BT_Ngay CHECK (NgayKetThuc IS NULL OR NgayKetThuc >= NgayBatDau)
);

-- 7. NHATKY_THIETBI: lưu vết mọi thay đổi tình trạng / phòng ban của thiết bị (do trigger ghi)
CREATE TABLE NHATKY_THIETBI (
    MaNK      INT AUTO_INCREMENT PRIMARY KEY,
    MaTB      VARCHAR(10) NOT NULL,
    ThoiGian  DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    HanhDong  VARCHAR(50) NOT NULL,
    GiaTriCu  VARCHAR(100),
    GiaTriMoi VARCHAR(100),
    NguoiThucHien VARCHAR(100),
    CONSTRAINT FK_NK_TB FOREIGN KEY (MaTB) REFERENCES THIETBI(MaTB)
);

-- 8. TAIKHOAN: tài khoản đăng nhập ứng dụng (mật khẩu lưu dạng băm SHA-256)
CREATE TABLE TAIKHOAN (
    TenDangNhap VARCHAR(50) PRIMARY KEY,
    MatKhau     CHAR(64)    NOT NULL,
    MaNV        VARCHAR(10) NOT NULL UNIQUE,
    VaiTro      ENUM('Admin','QuanLyThietBi','TruongPhong','NhanVien') NOT NULL,
    TrangThai   ENUM('Hoạt động','Khóa') NOT NULL DEFAULT 'Hoạt động',
    LanDangNhapCuoi DATETIME NULL,
    CONSTRAINT FK_TK_NV FOREIGN KEY (MaNV) REFERENCES NHANVIEN(MaNV)
);


/* =====================================================================
   PHẦN 2. TRIGGER (8 trigger)
   ===================================================================== */
DELIMITER $$

-- T1. Kiểm tra khi thêm thiết bị: ngày mua không ở tương lai, hạn bảo hành >= ngày mua
CREATE TRIGGER trg_ThietBi_BI
BEFORE INSERT ON THIETBI
FOR EACH ROW
BEGIN
    IF NEW.NgayMua > CURDATE() THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Ngày mua không được lớn hơn ngày hiện tại';
    END IF;
    IF NEW.HanBaoHanh IS NOT NULL AND NEW.HanBaoHanh < NEW.NgayMua THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Hạn bảo hành phải sau ngày mua';
    END IF;
END$$

-- T2. Ghi nhật ký khi thiết bị đổi tình trạng hoặc đổi phòng ban
CREATE TRIGGER trg_ThietBi_AU
AFTER UPDATE ON THIETBI
FOR EACH ROW
BEGIN
    IF OLD.TinhTrang <> NEW.TinhTrang THEN
        INSERT INTO NHATKY_THIETBI(MaTB, HanhDong, GiaTriCu, GiaTriMoi, NguoiThucHien)
        VALUES (NEW.MaTB, 'Đổi tình trạng', OLD.TinhTrang, NEW.TinhTrang, USER());
    END IF;
    IF OLD.MaPB <> NEW.MaPB THEN
        INSERT INTO NHATKY_THIETBI(MaTB, HanhDong, GiaTriCu, GiaTriMoi, NguoiThucHien)
        VALUES (NEW.MaTB, 'Điều chuyển phòng ban', OLD.MaPB, NEW.MaPB, USER());
    END IF;
END$$

-- T3. Kiểm tra khi lập phiếu cấp phát:
--     ngày cấp hợp lệ; nếu là phiếu đang hiệu lực thì thiết bị phải "Sẵn sàng"
--     và nhân viên nhận phải "Đang làm"
CREATE TRIGGER trg_CapPhat_BI
BEFORE INSERT ON PHIEUCAPPHAT
FOR EACH ROW
BEGIN
    DECLARE v_TinhTrang VARCHAR(20);
    DECLARE v_NgayMua   DATE;
    DECLARE v_TrangThaiNV VARCHAR(20);
    DECLARE v_msg VARCHAR(128);

    SELECT TinhTrang, NgayMua INTO v_TinhTrang, v_NgayMua
    FROM THIETBI WHERE MaTB = NEW.MaTB;

    IF NEW.NgayCap < v_NgayMua THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Ngày cấp phát không được trước ngày mua thiết bị';
    END IF;
    IF NEW.NgayCap > CURDATE() THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Ngày cấp phát không được lớn hơn ngày hiện tại';
    END IF;

    IF NEW.NgayThuHoi IS NULL THEN
        IF v_TinhTrang <> 'Sẵn sàng' THEN
            SET v_msg = CONCAT('Không thể cấp phát. Thiết bị đang ở trạng thái: ', v_TinhTrang);
            SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = v_msg;
        END IF;

        SELECT TrangThai INTO v_TrangThaiNV FROM NHANVIEN WHERE MaNV = NEW.MaNV;
        IF v_TrangThaiNV <> 'Đang làm' THEN
            SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Nhân viên đã nghỉ việc, không thể cấp phát';
        END IF;
    END IF;
END$$

-- T4. Sau khi cấp phát: tự động chuyển thiết bị sang "Đang sử dụng"
CREATE TRIGGER trg_CapPhat_AI
AFTER INSERT ON PHIEUCAPPHAT
FOR EACH ROW
BEGIN
    IF NEW.NgayThuHoi IS NULL THEN
        UPDATE THIETBI SET TinhTrang = 'Đang sử dụng' WHERE MaTB = NEW.MaTB;
    END IF;
END$$

-- T5. Không cho sửa phiếu đã thu hồi, không cho đổi thiết bị trên phiếu
CREATE TRIGGER trg_CapPhat_BU
BEFORE UPDATE ON PHIEUCAPPHAT
FOR EACH ROW
BEGIN
    IF OLD.NgayThuHoi IS NOT NULL THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Phiếu đã thu hồi, không được chỉnh sửa';
    END IF;
    IF NEW.MaTB <> OLD.MaTB THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Không được đổi thiết bị trên phiếu đã lập';
    END IF;
END$$

-- T6. Khi thu hồi: thiết bị "Tốt" -> "Sẵn sàng", thiết bị "Hỏng" -> "Hỏng"
CREATE TRIGGER trg_CapPhat_AU
AFTER UPDATE ON PHIEUCAPPHAT
FOR EACH ROW
BEGIN
    IF OLD.NgayThuHoi IS NULL AND NEW.NgayThuHoi IS NOT NULL THEN
        UPDATE THIETBI
        SET TinhTrang = IF(NEW.TinhTrangKhiThuHoi = 'Tốt', 'Sẵn sàng', 'Hỏng')
        WHERE MaTB = NEW.MaTB;
    END IF;
END$$

-- T7. Khi bắt đầu bảo trì: thiết bị chuyển sang "Đang bảo trì"
CREATE TRIGGER trg_BaoTri_AI
AFTER INSERT ON BAOTRI
FOR EACH ROW
BEGIN
    IF NEW.TrangThai = 'Đang thực hiện' THEN
        UPDATE THIETBI SET TinhTrang = 'Đang bảo trì' WHERE MaTB = NEW.MaTB;
    END IF;
END$$

-- T8. Khi bảo trì hoàn thành: thiết bị quay về "Sẵn sàng"
CREATE TRIGGER trg_BaoTri_AU
AFTER UPDATE ON BAOTRI
FOR EACH ROW
BEGIN
    IF OLD.TrangThai = 'Đang thực hiện' AND NEW.TrangThai = 'Hoàn thành' THEN
        UPDATE THIETBI SET TinhTrang = 'Sẵn sàng' WHERE MaTB = NEW.MaTB;
    END IF;
END$$

DELIMITER ;


/* =====================================================================
   PHẦN 3. FUNCTION (4 function)
   ===================================================================== */
DELIMITER $$

-- F1. Tổng giá trị thiết bị (chưa thanh lý) của 1 phòng ban
CREATE FUNCTION fn_TongGiaTriPhongBan(p_MaPB VARCHAR(10))
RETURNS DECIMAL(15,0)
READS SQL DATA
BEGIN
    DECLARE v_Tong DECIMAL(15,0);
    SELECT IFNULL(SUM(GiaTri), 0) INTO v_Tong
    FROM THIETBI
    WHERE MaPB = p_MaPB AND TinhTrang <> 'Thanh lý';
    RETURN v_Tong;
END$$

-- F2. Số thiết bị 1 nhân viên đang giữ
CREATE FUNCTION fn_SoThietBiDangGiu(p_MaNV VARCHAR(10))
RETURNS INT
READS SQL DATA
BEGIN
    DECLARE v_SoLuong INT;
    SELECT COUNT(*) INTO v_SoLuong
    FROM PHIEUCAPPHAT
    WHERE MaNV = p_MaNV AND NgayThuHoi IS NULL;
    RETURN v_SoLuong;
END$$

-- F3. Giá trị còn lại của thiết bị (khấu hao đều trong 5 năm = 60 tháng)
CREATE FUNCTION fn_GiaTriConLai(p_MaTB VARCHAR(10))
RETURNS DECIMAL(15,0)
READS SQL DATA
BEGIN
    DECLARE v_GiaTri DECIMAL(15,0);
    DECLARE v_SoThang INT;
    SELECT GiaTri, TIMESTAMPDIFF(MONTH, NgayMua, CURDATE())
    INTO v_GiaTri, v_SoThang
    FROM THIETBI WHERE MaTB = p_MaTB;
    IF v_GiaTri IS NULL THEN
        RETURN 0;
    END IF;
    RETURN ROUND(v_GiaTri * GREATEST(0, 1 - v_SoThang / 60), 0);
END$$

-- F4. Tổng chi phí bảo trì của 1 thiết bị
CREATE FUNCTION fn_TongChiPhiBaoTri(p_MaTB VARCHAR(10))
RETURNS DECIMAL(15,0)
READS SQL DATA
BEGIN
    DECLARE v_Tong DECIMAL(15,0);
    SELECT IFNULL(SUM(ChiPhi), 0) INTO v_Tong FROM BAOTRI WHERE MaTB = p_MaTB;
    RETURN v_Tong;
END$$

DELIMITER ;


/* =====================================================================
   PHẦN 4. STORED PROCEDURE
   - 5 procedure nghiệp vụ chính (SP1 - SP5)
   - Các procedure hỗ trợ (SP6 - SP9)
   - 2 procedure dùng CURSOR (CUR1, CUR2)
   ===================================================================== */
DELIMITER $$

-- SP1. Thêm thiết bị mới (mặc định tình trạng "Sẵn sàng")
CREATE PROCEDURE sp_ThemThietBi(
    IN p_MaTB VARCHAR(10), IN p_TenTB VARCHAR(100), IN p_SoSerial VARCHAR(50),
    IN p_MaLoai VARCHAR(10), IN p_MaPB VARCHAR(10), IN p_NgayMua DATE,
    IN p_GiaTri DECIMAL(15,0), IN p_HanBaoHanh DATE)
BEGIN
    IF EXISTS (SELECT 1 FROM THIETBI WHERE MaTB = p_MaTB) THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Mã thiết bị đã tồn tại';
    END IF;
    INSERT INTO THIETBI(MaTB, TenTB, SoSerial, MaLoai, MaPB, NgayMua, GiaTri, HanBaoHanh)
    VALUES (p_MaTB, p_TenTB, p_SoSerial, p_MaLoai, p_MaPB, p_NgayMua, p_GiaTri, p_HanBaoHanh);
    SELECT 'Thêm thiết bị thành công' AS ThongBao;
END$$

-- SP2. Cấp phát thiết bị cho nhân viên (tự sinh mã phiếu, dùng transaction)
CREATE PROCEDURE sp_CapPhatThietBi(
    IN p_MaTB VARCHAR(10), IN p_MaNV VARCHAR(10), IN p_NguoiCap VARCHAR(10),
    IN p_GhiChu VARCHAR(255), OUT p_MaPhieu VARCHAR(10))
BEGIN
    DECLARE EXIT HANDLER FOR SQLEXCEPTION
    BEGIN
        ROLLBACK;
        RESIGNAL;
    END;

    START TRANSACTION;
    SELECT CONCAT('PCP', LPAD(IFNULL(MAX(CAST(SUBSTRING(MaPhieu, 4) AS UNSIGNED)), 0) + 1, 3, '0'))
    INTO p_MaPhieu FROM PHIEUCAPPHAT;

    INSERT INTO PHIEUCAPPHAT(MaPhieu, MaTB, MaNV, NguoiCap, NgayCap, GhiChu)
    VALUES (p_MaPhieu, p_MaTB, p_MaNV, p_NguoiCap, CURDATE(), p_GhiChu);
    COMMIT;

    SELECT p_MaPhieu AS MaPhieuMoi, 'Cấp phát thành công' AS ThongBao;
END$$

-- SP3. Thu hồi thiết bị đang cấp phát
CREATE PROCEDURE sp_ThuHoiThietBi(
    IN p_MaTB VARCHAR(10), IN p_TinhTrang VARCHAR(10), IN p_GhiChu VARCHAR(255))
BEGIN
    DECLARE v_MaPhieu VARCHAR(10) DEFAULT NULL;

    SELECT MaPhieu INTO v_MaPhieu
    FROM PHIEUCAPPHAT
    WHERE MaTB = p_MaTB AND NgayThuHoi IS NULL
    LIMIT 1;

    IF v_MaPhieu IS NULL THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Thiết bị này hiện không được cấp phát cho ai';
    END IF;

    UPDATE PHIEUCAPPHAT
    SET NgayThuHoi = CURDATE(),
        TinhTrangKhiThuHoi = p_TinhTrang,
        GhiChu = CONCAT_WS('; ', GhiChu, p_GhiChu)
    WHERE MaPhieu = v_MaPhieu;

    SELECT v_MaPhieu AS MaPhieu, 'Thu hồi thành công' AS ThongBao;
END$$

-- SP4. Điều chuyển thiết bị sang phòng ban khác (không áp dụng cho thiết bị đang có người dùng)
CREATE PROCEDURE sp_DieuChuyenThietBi(IN p_MaTB VARCHAR(10), IN p_MaPBMoi VARCHAR(10))
BEGIN
    DECLARE v_TinhTrang VARCHAR(20) DEFAULT NULL;

    SELECT TinhTrang INTO v_TinhTrang FROM THIETBI WHERE MaTB = p_MaTB;
    IF v_TinhTrang IS NULL THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Không tìm thấy thiết bị';
    END IF;
    IF v_TinhTrang IN ('Đang sử dụng', 'Thanh lý') THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Thiết bị đang sử dụng hoặc đã thanh lý, không thể điều chuyển';
    END IF;
    IF NOT EXISTS (SELECT 1 FROM PHONGBAN WHERE MaPB = p_MaPBMoi) THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Phòng ban mới không tồn tại';
    END IF;

    UPDATE THIETBI SET MaPB = p_MaPBMoi WHERE MaTB = p_MaTB;
    SELECT 'Điều chuyển thành công' AS ThongBao;
END$$

-- SP5. Ghi nhận đưa thiết bị đi bảo trì (tự sinh mã bảo trì)
CREATE PROCEDURE sp_GhiNhanBaoTri(
    IN p_MaTB VARCHAR(10), IN p_NoiDung VARCHAR(255), IN p_DonVi VARCHAR(100))
BEGIN
    DECLARE v_TinhTrang VARCHAR(20) DEFAULT NULL;
    DECLARE v_MaBT VARCHAR(10);

    SELECT TinhTrang INTO v_TinhTrang FROM THIETBI WHERE MaTB = p_MaTB;
    IF v_TinhTrang IS NULL THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Không tìm thấy thiết bị';
    END IF;
    IF v_TinhTrang = 'Đang sử dụng' THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Cần thu hồi thiết bị trước khi đưa đi bảo trì';
    END IF;
    IF v_TinhTrang IN ('Đang bảo trì', 'Thanh lý') THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Thiết bị đang bảo trì hoặc đã thanh lý';
    END IF;

    SELECT CONCAT('BT', LPAD(IFNULL(MAX(CAST(SUBSTRING(MaBT, 3) AS UNSIGNED)), 0) + 1, 3, '0'))
    INTO v_MaBT FROM BAOTRI;

    INSERT INTO BAOTRI(MaBT, MaTB, NgayBatDau, NoiDung, DonViThucHien, TrangThai)
    VALUES (v_MaBT, p_MaTB, CURDATE(), p_NoiDung, p_DonVi, 'Đang thực hiện');

    SELECT v_MaBT AS MaBaoTri, 'Đã ghi nhận bảo trì' AS ThongBao;
END$$

-- SP6. Hoàn tất bảo trì, cập nhật chi phí
CREATE PROCEDURE sp_HoanTatBaoTri(IN p_MaBT VARCHAR(10), IN p_ChiPhi DECIMAL(15,0))
BEGIN
    IF NOT EXISTS (SELECT 1 FROM BAOTRI WHERE MaBT = p_MaBT AND TrangThai = 'Đang thực hiện') THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Không có phiếu bảo trì đang thực hiện với mã này';
    END IF;
    UPDATE BAOTRI
    SET TrangThai = 'Hoàn thành', NgayKetThuc = CURDATE(), ChiPhi = p_ChiPhi
    WHERE MaBT = p_MaBT;
    SELECT 'Hoàn tất bảo trì' AS ThongBao;
END$$

-- SP7. Tra cứu thiết bị theo tên, loại hoặc mã (tham số NULL = không lọc)
CREATE PROCEDURE sp_TraCuuThietBi(
    IN p_TuKhoa VARCHAR(100), IN p_MaPB VARCHAR(10), IN p_TinhTrang VARCHAR(20))
BEGIN
    SELECT tb.MaTB, tb.TenTB, l.TenLoai, pb.TenPB, tb.NgayMua, tb.GiaTri, tb.TinhTrang,
           nv.HoTen AS NguoiDangGiu
    FROM THIETBI tb
    JOIN LOAITHIETBI l ON l.MaLoai = tb.MaLoai
    JOIN PHONGBAN pb   ON pb.MaPB  = tb.MaPB
    LEFT JOIN PHIEUCAPPHAT p ON p.MaTB = tb.MaTB AND p.NgayThuHoi IS NULL
    LEFT JOIN NHANVIEN nv    ON nv.MaNV = p.MaNV
    WHERE (p_TuKhoa IS NULL OR tb.TenTB LIKE CONCAT('%', p_TuKhoa, '%')
           OR l.TenLoai LIKE CONCAT('%', p_TuKhoa, '%') OR tb.MaTB = p_TuKhoa)
      AND (p_MaPB IS NULL OR tb.MaPB = p_MaPB)
      AND (p_TinhTrang IS NULL OR tb.TinhTrang = p_TinhTrang)
    ORDER BY tb.MaTB;
END$$

-- SP8. Lịch sử của 1 thiết bị (cấp phát + bảo trì)
CREATE PROCEDURE sp_LichSuThietBi(IN p_MaTB VARCHAR(10))
BEGIN
    SELECT 'Cấp phát' AS Loai, p.MaPhieu AS Ma, p.NgayCap AS TuNgay, p.NgayThuHoi AS DenNgay,
           CONCAT('Giao cho ', nv.HoTen) AS NoiDung, NULL AS ChiPhi
    FROM PHIEUCAPPHAT p JOIN NHANVIEN nv ON nv.MaNV = p.MaNV
    WHERE p.MaTB = p_MaTB
    UNION ALL
    SELECT 'Bảo trì', b.MaBT, b.NgayBatDau, b.NgayKetThuc, b.NoiDung, b.ChiPhi
    FROM BAOTRI b
    WHERE b.MaTB = p_MaTB
    ORDER BY TuNgay;
END$$

-- SP9. Đăng nhập ứng dụng (xác thực): kiểm tra tài khoản + mật khẩu băm SHA-256
CREATE PROCEDURE sp_DangNhap(IN p_TenDangNhap VARCHAR(50), IN p_MatKhau VARCHAR(100))
BEGIN
    DECLARE v_TrangThai VARCHAR(20) DEFAULT NULL;

    SELECT TrangThai INTO v_TrangThai
    FROM TAIKHOAN
    WHERE TenDangNhap = p_TenDangNhap AND MatKhau = SHA2(p_MatKhau, 256);

    IF v_TrangThai IS NULL THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Sai tên đăng nhập hoặc mật khẩu';
    END IF;
    IF v_TrangThai = 'Khóa' THEN
        SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'Tài khoản đã bị khóa';
    END IF;

    UPDATE TAIKHOAN SET LanDangNhapCuoi = NOW() WHERE TenDangNhap = p_TenDangNhap;

    SELECT tk.TenDangNhap, tk.VaiTro, nv.MaNV, nv.HoTen, nv.MaPB
    FROM TAIKHOAN tk JOIN NHANVIEN nv ON nv.MaNV = tk.MaNV
    WHERE tk.TenDangNhap = p_TenDangNhap;
END$$

-- CUR1. Tự động thu hồi toàn bộ thiết bị của nhân viên đã nghỉ việc (dùng CURSOR)
CREATE PROCEDURE sp_ThuHoiTheoNhanVienNghiViec()
BEGIN
    DECLARE v_done INT DEFAULT 0;
    DECLARE v_MaPhieu VARCHAR(10);
    DECLARE v_Dem INT DEFAULT 0;

    DECLARE cur_Phieu CURSOR FOR
        SELECT p.MaPhieu
        FROM PHIEUCAPPHAT p JOIN NHANVIEN nv ON nv.MaNV = p.MaNV
        WHERE p.NgayThuHoi IS NULL AND nv.TrangThai = 'Nghỉ việc';
    DECLARE CONTINUE HANDLER FOR NOT FOUND SET v_done = 1;

    OPEN cur_Phieu;
    doc_phieu: LOOP
        FETCH cur_Phieu INTO v_MaPhieu;
        IF v_done = 1 THEN
            LEAVE doc_phieu;
        END IF;

        UPDATE PHIEUCAPPHAT
        SET NgayThuHoi = CURDATE(),
            TinhTrangKhiThuHoi = 'Tốt',
            GhiChu = CONCAT_WS('; ', GhiChu, 'Thu hồi tự động do nhân viên nghỉ việc')
        WHERE MaPhieu = v_MaPhieu;

        SET v_Dem = v_Dem + 1;
    END LOOP;
    CLOSE cur_Phieu;

    SELECT v_Dem AS SoPhieuDaThuHoi;
END$$

-- CUR2. Kiểm kê thiết bị theo từng phòng ban (dùng CURSOR duyệt từng phòng ban)
CREATE PROCEDURE sp_KiemKeTheoPhongBan()
BEGIN
    DECLARE v_done INT DEFAULT 0;
    DECLARE v_MaPB VARCHAR(10);
    DECLARE v_TenPB VARCHAR(100);
    DECLARE v_Tong INT;
    DECLARE v_DangDung INT;
    DECLARE v_Hong INT;
    DECLARE v_ConLai DECIMAL(15,0);

    DECLARE cur_PB CURSOR FOR SELECT MaPB, TenPB FROM PHONGBAN ORDER BY MaPB;
    DECLARE CONTINUE HANDLER FOR NOT FOUND SET v_done = 1;

    DROP TEMPORARY TABLE IF EXISTS tmp_KiemKe;
    CREATE TEMPORARY TABLE tmp_KiemKe (
        MaPB VARCHAR(10) PRIMARY KEY,   -- MySQL trên cloud bật sql_require_primary_key
        TenPB VARCHAR(100),
        TongThietBi INT, DangSuDung INT, Hong INT,
        TongGiaTri DECIMAL(15,0), GiaTriConLai DECIMAL(15,0)
    );

    OPEN cur_PB;
    duyet_pb: LOOP
        FETCH cur_PB INTO v_MaPB, v_TenPB;
        IF v_done = 1 THEN
            LEAVE duyet_pb;
        END IF;

        SELECT COUNT(*),
               IFNULL(SUM(TinhTrang = 'Đang sử dụng'), 0),
               IFNULL(SUM(TinhTrang = 'Hỏng'), 0),
               IFNULL(SUM(fn_GiaTriConLai(MaTB)), 0)
        INTO v_Tong, v_DangDung, v_Hong, v_ConLai
        FROM THIETBI
        WHERE MaPB = v_MaPB AND TinhTrang <> 'Thanh lý';

        INSERT INTO tmp_KiemKe
        VALUES (v_MaPB, v_TenPB, v_Tong, v_DangDung, v_Hong,
                fn_TongGiaTriPhongBan(v_MaPB), v_ConLai);
    END LOOP;
    CLOSE cur_PB;

    SELECT * FROM tmp_KiemKe;
END$$

DELIMITER ;


/* =====================================================================
   PHẦN 5. DỮ LIỆU MẪU
   (Chạy sau trigger: khi nhập phiếu cấp phát / bảo trì, trigger sẽ
    tự cập nhật tình trạng thiết bị và ghi nhật ký)
   ===================================================================== */

INSERT INTO PHONGBAN VALUES
('PB01','Ban Giám đốc','Tầng 5','028 3800 0101'),
('PB02','Phòng Hành chính - Nhân sự','Tầng 2','028 3800 0102'),
('PB03','Phòng Kế toán - Tài chính','Tầng 3','028 3800 0103'),
('PB04','Phòng Kinh doanh','Tầng 1','028 3800 0104'),
('PB05','Phòng Marketing','Tầng 1','028 3800 0105'),
('PB06','Phòng Công nghệ thông tin','Tầng 4','028 3800 0106'),
('PB07','Phòng Kỹ thuật - Sản xuất','Xưởng A','028 3800 0107'),
('PB08','Phòng Chăm sóc khách hàng','Tầng 2','028 3800 0108'),
('PB09','Phòng Kho vận','Kho B','028 3800 0109'),
('PB10','Phòng Pháp chế','Tầng 3','028 3800 0110');

INSERT INTO NHANVIEN VALUES
('NV001','Trần Văn An','Nam','1975-03-12','an.tv@congty.vn','0901000001','Giám đốc','PB01','Đang làm'),
('NV002','Lê Thị Bình','Nữ','1985-07-20','binh.lt@congty.vn','0901000002','Trưởng phòng','PB02','Đang làm'),
('NV003','Phạm Minh Cường','Nam','1988-11-02','cuong.pm@congty.vn','0901000003','Nhân viên hành chính','PB02','Đang làm'),
('NV004','Hoàng Thu Dung','Nữ','1983-05-15','dung.ht@congty.vn','0901000004','Trưởng phòng','PB03','Đang làm'),
('NV005','Võ Quốc Em','Nam','1992-09-09','em.vq@congty.vn','0901000005','Kế toán viên','PB03','Đang làm'),
('NV006','Đặng Thị Giang','Nữ','1990-01-25','giang.dt@congty.vn','0901000006','Trưởng phòng','PB04','Đang làm'),
('NV007','Bùi Văn Hải','Nam','1995-04-18','hai.bv@congty.vn','0901000007','Nhân viên kinh doanh','PB04','Đang làm'),
('NV008','Ngô Thanh Hương','Nữ','1997-12-30','huong.nt@congty.vn','0901000008','Nhân viên kinh doanh','PB04','Đang làm'),
('NV009','Đỗ Khánh Linh','Nữ','1993-06-06','linh.dk@congty.vn','0901000009','Trưởng phòng','PB05','Đang làm'),
('NV010','Lý Hoàng Long','Nam','1998-08-08','long.lh@congty.vn','0901000010','Chuyên viên Marketing','PB05','Đang làm'),
('NV011','Trịnh Công Minh','Nam','1987-02-14','minh.tc@congty.vn','0901000011','Trưởng phòng','PB06','Đang làm'),
('NV012','Mai Anh Khoa','Nam','1996-10-10','khoa.ma@congty.vn','0901000012','Kỹ thuật viên IT','PB06','Đang làm'),
('NV013','Châu Ngọc Nhi','Nữ','1999-03-03','nhi.cn@congty.vn','0901000013','Kỹ thuật viên IT','PB06','Đang làm'),
('NV014','Phan Đức Phúc','Nam','1986-07-07','phuc.pd@congty.vn','0901000014','Trưởng phòng','PB07','Đang làm'),
('NV015','Tạ Văn Quang','Nam','1994-05-21','quang.tv@congty.vn','0901000015','Kỹ sư','PB07','Đang làm'),
('NV016','Vũ Thị Rạng','Nữ','1991-09-19','rang.vt@congty.vn','0901000016','Trưởng phòng','PB08','Đang làm'),
('NV017','Kiều Minh Sơn','Nam','2000-01-01','son.km@congty.vn','0901000017','Nhân viên CSKH','PB08','Nghỉ việc'),
('NV018','Lâm Thanh Tâm','Nữ','1989-11-11','tam.lt@congty.vn','0901000018','Trưởng phòng','PB09','Đang làm'),
('NV019','Dương Văn Tùng','Nam','1996-04-04','tung.dv@congty.vn','0901000019','Thủ kho','PB09','Đang làm'),
('NV020','Hồ Thị Uyên','Nữ','1992-12-12','uyen.ht@congty.vn','0901000020','Chuyên viên pháp chế','PB10','Đang làm');

INSERT INTO LOAITHIETBI VALUES
('LTB01','Máy tính để bàn','PC văn phòng, workstation'),
('LTB02','Laptop','Máy tính xách tay'),
('LTB03','Màn hình','Màn hình rời'),
('LTB04','Máy in','Máy in laser, máy in phun'),
('LTB05','Bàn phím','Bàn phím có dây / không dây'),
('LTB06','Chuột','Chuột máy tính'),
('LTB07','Máy chiếu','Máy chiếu phòng họp'),
('LTB08','Thiết bị mạng','Switch, router, access point'),
('LTB09','Điện thoại IP','Điện thoại bàn VoIP'),
('LTB10','Máy scan','Máy quét tài liệu');

-- Thiết bị nhập ban đầu đều "Sẵn sàng" (trừ 1 máy hỏng, 1 máy đã thanh lý).
-- Tình trạng "Đang sử dụng" / "Đang bảo trì" sẽ do trigger tự cập nhật ở bước sau.
INSERT INTO THIETBI(MaTB,TenTB,SoSerial,MaLoai,MaPB,NgayMua,GiaTri,HanBaoHanh,TinhTrang,GhiChu) VALUES
('TB001','Dell OptiPlex 7090','DL7090-A001','LTB01','PB03','2021-03-15',18500000,'2024-03-15','Sẵn sàng',NULL),
('TB002','Dell OptiPlex 7090','DL7090-A002','LTB01','PB03','2021-03-15',18500000,'2024-03-15','Sẵn sàng',NULL),
('TB003','HP ProBook 450 G9','HP450-B101','LTB02','PB04','2023-02-10',21900000,'2025-02-10','Sẵn sàng',NULL),
('TB004','HP ProBook 450 G9','HP450-B102','LTB02','PB04','2023-02-10',21900000,'2025-02-10','Sẵn sàng',NULL),
('TB005','MacBook Air M2 13 inch','MBA-M2-C201','LTB02','PB05','2023-08-01',27990000,'2024-08-01','Sẵn sàng',NULL),
('TB006','Lenovo ThinkPad T14 Gen 4','LNT14-D301','LTB02','PB06','2024-05-20',29500000,'2027-05-20','Sẵn sàng',NULL),
('TB007','Lenovo ThinkPad X1 Carbon Gen 11','LNX1-E401','LTB02','PB01','2024-01-05',42000000,'2027-01-05','Sẵn sàng','Máy của Giám đốc'),
('TB008','Dell UltraSharp U2422H','DLU24-F501','LTB03','PB06','2022-06-12',6200000,'2025-06-12','Sẵn sàng',NULL),
('TB009','LG 27UL500 27 inch','LG27-F502','LTB03','PB05','2022-06-12',5490000,'2024-06-12','Sẵn sàng',NULL),
('TB010','Samsung S24R350 24 inch','SS24-F503','LTB03','PB08','2020-09-01',3100000,'2022-09-01','Sẵn sàng','Để trong kho phòng'),
('TB011','HP LaserJet Pro M404dn','HPM404-G601','LTB04','PB02','2020-04-10',7800000,'2021-04-10','Hỏng','Hỏng main, chờ thanh lý'),
('TB012','Canon LBP2900','CN2900-G602','LTB04','PB03','2018-07-15',3500000,'2019-07-15','Thanh lý','Đã thanh lý 01/2024'),
('TB013','Brother HL-L2321D','BRL23-G603','LTB04','PB09','2022-11-20',2990000,'2023-11-20','Sẵn sàng',NULL),
('TB014','Logitech K120','LGK120-H701','LTB05','PB08','2024-03-01',190000,NULL,'Sẵn sàng',NULL),
('TB015','Logitech MX Keys','LGMX-H702','LTB05','PB06','2025-01-15',2490000,'2026-01-15','Sẵn sàng',NULL),
('TB016','Logitech M331 Silent','LGM331-I801','LTB06','PB04','2025-01-15',350000,NULL,'Sẵn sàng',NULL),
('TB017','Epson EB-X51','EPX51-J901','LTB07','PB01','2021-10-10',12900000,'2023-10-10','Sẵn sàng','Máy chiếu phòng họp lớn'),
('TB018','Cisco Catalyst 2960 24 cổng','CS2960-K001','LTB08','PB06','2019-05-05',15600000,'2022-05-05','Sẵn sàng','Switch tầng 4'),
('TB019','Yealink T31P','YLT31-L101','LTB09','PB08','2023-04-04',1450000,'2024-04-04','Sẵn sàng',NULL),
('TB020','Canon DR-C225 II','CNDR-M201','LTB10','PB07','2025-09-01',9800000,'2027-09-01','Sẵn sàng',NULL);

-- Phiếu cấp phát: nhập phiếu ĐÃ THU HỒI (lịch sử) trước, phiếu ĐANG HIỆU LỰC sau
INSERT INTO PHIEUCAPPHAT(MaPhieu,MaTB,MaNV,NguoiCap,NgayCap,NgayThuHoi,TinhTrangKhiThuHoi,GhiChu) VALUES
('PCP001','TB003','NV007','NV012','2023-02-15','2024-06-30','Tốt','Thu hồi để đổi máy'),
('PCP002','TB010','NV017','NV012','2020-09-05','2025-10-31','Tốt','Nhân viên nghỉ việc'),
('PCP003','TB011','NV003','NV012','2020-04-15','2025-08-20','Hỏng','Kẹt giấy, hỏng main'),
('PCP004','TB005','NV010','NV013','2023-08-05','2025-12-15','Tốt','Điều chuyển cho trưởng phòng'),
('PCP005','TB012','NV005','NV012','2018-07-20','2023-12-31','Hỏng','Hết khấu hao, đề xuất thanh lý'),
('PCP006','TB009','NV010','NV013','2022-06-15','2026-03-01','Tốt','Đổi sang màn hình khác');

INSERT INTO PHIEUCAPPHAT(MaPhieu,MaTB,MaNV,NguoiCap,NgayCap,GhiChu) VALUES
('PCP007','TB001','NV005','NV012','2021-03-20','Máy làm việc kế toán'),
('PCP008','TB002','NV004','NV012','2021-03-20',NULL),
('PCP009','TB003','NV008','NV013','2024-07-01','Cấp lại sau khi thu hồi từ NV007'),
('PCP010','TB004','NV007','NV013','2024-07-01',NULL),
('PCP011','TB005','NV009','NV013','2025-12-20',NULL),
('PCP012','TB006','NV012','NV011','2024-05-25',NULL),
('PCP013','TB007','NV001','NV011','2024-01-10','Máy của Giám đốc'),
('PCP014','TB008','NV011','NV012','2022-06-15',NULL),
('PCP015','TB014','NV016','NV013','2024-03-05',NULL),
('PCP016','TB015','NV013','NV012','2025-01-20',NULL),
('PCP017','TB016','NV007','NV013','2025-01-20',NULL),
('PCP018','TB019','NV016','NV012','2023-04-10',NULL),
('PCP019','TB013','NV019','NV012','2022-11-25','Máy in tại kho'),
('PCP020','TB020','NV015','NV013','2025-09-05',NULL);

-- Bảo trì: các lần đã hoàn thành + 1 lần đang thực hiện (TB009)
INSERT INTO BAOTRI(MaBT,MaTB,NgayBatDau,NgayKetThuc,NoiDung,DonViThucHien,ChiPhi,TrangThai) VALUES
('BT001','TB018','2022-05-10','2022-05-12','Thay bộ nguồn switch','Công ty Mạng Sao Việt',1200000,'Hoàn thành'),
('BT002','TB011','2024-03-01','2024-03-03','Thay trục sấy máy in','Trung tâm bảo hành HP',850000,'Hoàn thành'),
('BT003','TB001','2023-09-15','2023-09-16','Vệ sinh, thay keo tản nhiệt','Phòng CNTT',300000,'Hoàn thành'),
('BT004','TB002','2024-11-11','2024-11-11','Nâng cấp RAM lên 16GB','Phòng CNTT',1100000,'Hoàn thành'),
('BT005','TB003','2025-04-02','2025-04-05','Thay pin laptop','Trung tâm bảo hành HP',1650000,'Hoàn thành'),
('BT006','TB017','2025-06-20','2025-06-22','Thay bóng đèn máy chiếu','Epson Việt Nam',2300000,'Hoàn thành'),
('BT007','TB010','2025-11-05','2025-11-05','Kiểm tra định kỳ','Phòng CNTT',150000,'Hoàn thành'),
('BT008','TB008','2026-02-14','2026-02-20','Thay tấm nền (còn bảo hành)','Dell Việt Nam',0,'Hoàn thành'),
('BT009','TB013','2026-05-05','2026-05-06','Thay cụm drum','Phòng CNTT',650000,'Hoàn thành'),
('BT010','TB018','2026-08-08','2026-08-08','Cập nhật firmware, kiểm tra cổng','Công ty Mạng Sao Việt',500000,'Hoàn thành'),
('BT011','TB004','2025-10-10','2025-10-10','Cài lại hệ điều hành','Phòng CNTT',0,'Hoàn thành'),
('BT012','TB009','2026-11-20',NULL,'Màn hình chớp, chập chờn','Trung tâm bảo hành LG',0,'Đang thực hiện');

-- Tài khoản ứng dụng (mật khẩu demo: 123456, lưu dạng SHA-256)
INSERT INTO TAIKHOAN(TenDangNhap,MatKhau,MaNV,VaiTro,TrangThai) VALUES
('admin',    SHA2('123456',256),'NV011','Admin','Hoạt động'),
('ql.khoa',  SHA2('123456',256),'NV012','QuanLyThietBi','Hoạt động'),
('ql.nhi',   SHA2('123456',256),'NV013','QuanLyThietBi','Hoạt động'),
('tp.binh',  SHA2('123456',256),'NV002','TruongPhong','Hoạt động'),
('tp.dung',  SHA2('123456',256),'NV004','TruongPhong','Hoạt động'),
('tp.giang', SHA2('123456',256),'NV006','TruongPhong','Hoạt động'),
('nv.cuong', SHA2('123456',256),'NV003','NhanVien','Hoạt động'),
('nv.hai',   SHA2('123456',256),'NV007','NhanVien','Hoạt động'),
('nv.huong', SHA2('123456',256),'NV008','NhanVien','Hoạt động'),
('nv.son',   SHA2('123456',256),'NV017','NhanVien','Khóa');


/* =====================================================================
   PHẦN 6. REPORT - 5 báo cáo dạng VIEW
   ===================================================================== */

-- R1. Thống kê thiết bị theo tình trạng
CREATE VIEW vw_BC_TinhTrang AS
SELECT TinhTrang,
       COUNT(*)    AS SoLuong,
       SUM(GiaTri) AS TongGiaTri
FROM THIETBI
GROUP BY TinhTrang;

-- R2. Phân bổ thiết bị theo phòng ban và loại thiết bị (không tính thiết bị đã thanh lý)
CREATE VIEW vw_BC_PhanBo AS
SELECT pb.MaPB, pb.TenPB, l.TenLoai,
       COUNT(*)       AS SoLuong,
       SUM(tb.GiaTri) AS TongGiaTri
FROM THIETBI tb
JOIN PHONGBAN pb   ON pb.MaPB  = tb.MaPB
JOIN LOAITHIETBI l ON l.MaLoai = tb.MaLoai
WHERE tb.TinhTrang <> 'Thanh lý'
GROUP BY pb.MaPB, pb.TenPB, l.TenLoai;

-- R3. Chi phí thiết bị theo phòng ban (chi phí mua + chi phí bảo trì)
CREATE VIEW vw_BC_ChiPhiPhongBan AS
SELECT pb.MaPB, pb.TenPB,
       IFNULL((SELECT SUM(tb.GiaTri) FROM THIETBI tb WHERE tb.MaPB = pb.MaPB), 0) AS ChiPhiMua,
       IFNULL((SELECT SUM(bt.ChiPhi) FROM BAOTRI bt JOIN THIETBI tb ON tb.MaTB = bt.MaTB
               WHERE tb.MaPB = pb.MaPB), 0) AS ChiPhiBaoTri,
       IFNULL((SELECT SUM(tb.GiaTri) FROM THIETBI tb WHERE tb.MaPB = pb.MaPB), 0)
     + IFNULL((SELECT SUM(bt.ChiPhi) FROM BAOTRI bt JOIN THIETBI tb ON tb.MaTB = bt.MaTB
               WHERE tb.MaPB = pb.MaPB), 0) AS TongChiPhi
FROM PHONGBAN pb;

-- R4. Chi phí thiết bị theo năm
CREATE VIEW vw_BC_ChiPhiTheoNam AS
SELECT Nam,
       SUM(ChiPhiMua)    AS ChiPhiMua,
       SUM(ChiPhiBaoTri) AS ChiPhiBaoTri,
       SUM(ChiPhiMua + ChiPhiBaoTri) AS TongChiPhi
FROM (
    SELECT YEAR(NgayMua) AS Nam, GiaTri AS ChiPhiMua, 0 AS ChiPhiBaoTri FROM THIETBI
    UNION ALL
    SELECT YEAR(NgayBatDau), 0, ChiPhi FROM BAOTRI
) t
GROUP BY Nam;

-- R5. Danh sách thiết bị đang cấp phát cho nhân viên
CREATE VIEW vw_BC_DangCapPhat AS
SELECT p.MaPhieu, tb.MaTB, tb.TenTB, l.TenLoai,
       nv.MaNV, nv.HoTen, pb.TenPB AS PhongBanNhanVien,
       p.NgayCap, DATEDIFF(CURDATE(), p.NgayCap) AS SoNgaySuDung
FROM PHIEUCAPPHAT p
JOIN THIETBI tb    ON tb.MaTB  = p.MaTB
JOIN LOAITHIETBI l ON l.MaLoai = tb.MaLoai
JOIN NHANVIEN nv   ON nv.MaNV  = p.MaNV
JOIN PHONGBAN pb   ON pb.MaPB  = nv.MaPB
WHERE p.NgayThuHoi IS NULL;


/* =====================================================================
   PHẦN 7. AN TOÀN THÔNG TIN - XÁC THỰC & PHÂN QUYỀN
   - Xác thực mức ứng dụng: bảng TAIKHOAN + sp_DangNhap (mật khẩu SHA-256)
   - Xác thực/phân quyền mức CSDL: tạo ROLE, USER và GRANT / REVOKE
     (MySQL không có lệnh DENY như SQL Server -> chỉ GRANT/REVOKE)
   ===================================================================== */

DROP USER IF EXISTS 'u_admin'@'localhost', 'u_quanly'@'localhost',
                    'u_truongphong'@'localhost', 'u_nhanvien'@'localhost',
                    'u_dangnhap'@'localhost';
DROP ROLE IF EXISTS 'r_admin', 'r_quanly_tb', 'r_truongphong', 'r_nhanvien';

CREATE ROLE 'r_admin', 'r_quanly_tb', 'r_truongphong', 'r_nhanvien';

-- Admin: toàn quyền trên CSDL
GRANT ALL PRIVILEGES ON QLThietBi.* TO 'r_admin';

-- Quản lý thiết bị (phòng IT): xem mọi thứ, thêm/sửa thiết bị, chạy các nghiệp vụ
GRANT SELECT ON QLThietBi.* TO 'r_quanly_tb';
GRANT INSERT, UPDATE ON QLThietBi.THIETBI      TO 'r_quanly_tb';
GRANT INSERT, UPDATE ON QLThietBi.PHIEUCAPPHAT TO 'r_quanly_tb';
GRANT INSERT, UPDATE ON QLThietBi.BAOTRI       TO 'r_quanly_tb';
GRANT INSERT, UPDATE ON QLThietBi.LOAITHIETBI  TO 'r_quanly_tb';   -- màn hình Loại thiết bị
GRANT EXECUTE ON PROCEDURE QLThietBi.sp_ThemThietBi       TO 'r_quanly_tb';
GRANT EXECUTE ON PROCEDURE QLThietBi.sp_CapPhatThietBi    TO 'r_quanly_tb';
GRANT EXECUTE ON PROCEDURE QLThietBi.sp_ThuHoiThietBi     TO 'r_quanly_tb';
GRANT EXECUTE ON PROCEDURE QLThietBi.sp_DieuChuyenThietBi TO 'r_quanly_tb';
GRANT EXECUTE ON PROCEDURE QLThietBi.sp_GhiNhanBaoTri     TO 'r_quanly_tb';
GRANT EXECUTE ON PROCEDURE QLThietBi.sp_HoanTatBaoTri     TO 'r_quanly_tb';
GRANT EXECUTE ON PROCEDURE QLThietBi.sp_TraCuuThietBi     TO 'r_quanly_tb';
GRANT EXECUTE ON PROCEDURE QLThietBi.sp_LichSuThietBi     TO 'r_quanly_tb';

-- Trưởng phòng: chỉ xem báo cáo và tra cứu
GRANT SELECT ON QLThietBi.vw_BC_TinhTrang      TO 'r_truongphong';
GRANT SELECT ON QLThietBi.vw_BC_PhanBo         TO 'r_truongphong';
GRANT SELECT ON QLThietBi.vw_BC_ChiPhiPhongBan TO 'r_truongphong';
GRANT SELECT ON QLThietBi.vw_BC_ChiPhiTheoNam  TO 'r_truongphong';
GRANT SELECT ON QLThietBi.vw_BC_DangCapPhat    TO 'r_truongphong';
GRANT EXECUTE ON PROCEDURE QLThietBi.sp_TraCuuThietBi TO 'r_truongphong';

-- Nhân viên: chỉ xem danh sách thiết bị đang cấp phát
GRANT SELECT ON QLThietBi.vw_BC_DangCapPhat TO 'r_nhanvien';

-- Bổ sung: procedure dùng cursor và function cho các vai trò cần dùng trên ứng dụng
GRANT EXECUTE ON PROCEDURE QLThietBi.sp_ThuHoiTheoNhanVienNghiViec TO 'r_quanly_tb';
GRANT EXECUTE ON PROCEDURE QLThietBi.sp_KiemKeTheoPhongBan TO 'r_quanly_tb', 'r_truongphong';
GRANT EXECUTE ON FUNCTION QLThietBi.fn_GiaTriConLai       TO 'r_quanly_tb', 'r_truongphong';
GRANT EXECUTE ON FUNCTION QLThietBi.fn_TongGiaTriPhongBan TO 'r_quanly_tb';
GRANT EXECUTE ON FUNCTION QLThietBi.fn_SoThietBiDangGiu   TO 'r_quanly_tb';
GRANT EXECUTE ON FUNCTION QLThietBi.fn_TongChiPhiBaoTri   TO 'r_quanly_tb';

-- Tạo user và gán role
CREATE USER 'u_admin'@'localhost'       IDENTIFIED BY 'Admin@123';
CREATE USER 'u_quanly'@'localhost'      IDENTIFIED BY 'QuanLy@123';
CREATE USER 'u_truongphong'@'localhost' IDENTIFIED BY 'TruongPhong@123';
CREATE USER 'u_nhanvien'@'localhost'    IDENTIFIED BY 'NhanVien@123';

-- User riêng cho màn hình đăng nhập: chỉ được gọi sp_DangNhap.
-- Ứng dụng dùng user này để xác thực, sau đó mở kết nối bằng user theo vai trò.
CREATE USER 'u_dangnhap'@'localhost'    IDENTIFIED BY 'DangNhap@123';
GRANT EXECUTE ON PROCEDURE QLThietBi.sp_DangNhap TO 'u_dangnhap'@'localhost';

GRANT 'r_admin'       TO 'u_admin'@'localhost';
GRANT 'r_quanly_tb'   TO 'u_quanly'@'localhost';
GRANT 'r_truongphong' TO 'u_truongphong'@'localhost';
GRANT 'r_nhanvien'    TO 'u_nhanvien'@'localhost';

SET DEFAULT ROLE ALL TO 'u_admin'@'localhost', 'u_quanly'@'localhost',
                        'u_truongphong'@'localhost', 'u_nhanvien'@'localhost';

-- Ví dụ THU HỒI QUYỀN: quản lý thiết bị không được sửa trực tiếp bảng BAOTRI nữa
-- (chỉ được thao tác qua procedure)
REVOKE UPDATE ON QLThietBi.BAOTRI FROM 'r_quanly_tb';

-- Kiểm tra quyền:  SHOW GRANTS FOR 'u_quanly'@'localhost' USING 'r_quanly_tb';


/* =====================================================================
   PHẦN 8. BACKUP / RESTORE / IMPORT / EXPORT  (lệnh tham khảo)
   ---------------------------------------------------------------------
   8.1 BACKUP (chạy trong Command Prompt / Terminal, không chạy trong Workbench)
       mysqldump -u root -p --routines --triggers --events QLThietBi > QLThietBi_backup.sql
       -> --routines: kèm procedure/function, --triggers: kèm trigger
       Cách GUI: Workbench > Server > Data Export > chọn QLThietBi
                 > tick "Dump Stored Procedures and Functions", "Dump Triggers"

   8.2 RESTORE
       mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS QLThietBi"
       mysql -u root -p QLThietBi < QLThietBi_backup.sql
       Cách GUI: Workbench > Server > Data Import > Import from Self-Contained File

   8.3 EXPORT dữ liệu ra CSV (thư mục phải nằm trong secure_file_priv,
       kiểm tra bằng: SHOW VARIABLES LIKE 'secure_file_priv';)
       SELECT * FROM vw_BC_DangCapPhat
       INTO OUTFILE 'C:/ProgramData/MySQL/MySQL Server 8.0/Uploads/thietbi_dangcapphat.csv'
       CHARACTER SET utf8mb4
       FIELDS TERMINATED BY ',' ENCLOSED BY '"'
       LINES TERMINATED BY '\n';
       Cách GUI: chạy SELECT > nút "Export" trên lưới kết quả (CSV/JSON/Excel)

   8.4 IMPORT danh sách thiết bị mới từ CSV
       LOAD DATA INFILE 'C:/ProgramData/MySQL/MySQL Server 8.0/Uploads/thietbi_moi.csv'
       INTO TABLE THIETBI
       CHARACTER SET utf8mb4
       FIELDS TERMINATED BY ',' ENCLOSED BY '"'
       LINES TERMINATED BY '\n'
       IGNORE 1 LINES
       (MaTB, TenTB, SoSerial, MaLoai, MaPB, NgayMua, GiaTri, HanBaoHanh);
       -> trigger trg_ThietBi_BI vẫn kiểm tra từng dòng khi import
       Cách GUI: chuột phải bảng THIETBI > Table Data Import Wizard
   ===================================================================== */
