-- 현재 버전: v1
-- Container 정보 테이블와 상태 관리 및 포트 매핑 관련 추가 기능 포함
-- created_at은 removed_at으로도 활용 가능
--------------------------------------------------------------

-- BIGINT = 8 bytes 정수형으로 가장 큰 정수까지 저장 가능
-- AUTO_INCREMENT = 자동 증가 설정
CREATE TABLE containers (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    image VARCHAR(255) NOT NULL,
    tag VARCHAR(255) NOT NULL,
    host_port VARCHAR(5) NOT NULL,
    container_port VARCHAR(5) NOT NULL,
    status ENUM('RUNNING', 'STOPPED', 'PAUSED') NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    removed_at TIMESTAMP NULL DEFAULT NULL
);