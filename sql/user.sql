-- 현재 버전: v1
-- Password는 해시 처리 후 저장하도록 개선한다. [적용 알고리즘은 추후 조사 및 검토 후 결정한다.]
-- Account의 타입은 관리자 0, 일반 사용자는 1로 고정하되 별도 테스트는 필요 시 추가로 정의할 수 있다.
CREATE TABLE users (
    id BIGINT PRIMARY KEY,
    email VARCHAR(320) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    account_type INT NOT NULL DEFAULT 1,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP DEFAULT NULL
);

INSERT INTO users (id, email, password, account_type, created_at)
VALUES 
    (1, 'admin@example.com', '1234', 0, CURRENT_TIMESTAMP),
    (2, 'user@example.com', '1234', 1, CURRENT_TIMESTAMP),
    (3, 'test@example.com', '1234', 1, CURRENT_TIMESTAMP),
    (4, 'example@example.com', '1234', 1, CURRENT_TIMESTAMP),
    (5, 'sample@example.com', '1234', 1, CURRENT_TIMESTAMP);