-- 현재 버전: v1
-- Upload 파일은 서버에 업로드된 파일 정보를 저장한다.
CREATE TABLE files (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    filename VARCHAR(255) NOT NULL,
    filepath VARCHAR(500) NOT NULL,
    file_type ENUM('UPLOAD', 'RESULT') NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);