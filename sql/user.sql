-- 현재 버전: v1
-- Password는 해시 처리 후 저장하도록 개선한다.
-- 적용 알고리즘은 추후 조사 및 검토 후 결정한다.
CREATE TABLE users (
    id BIGINT PRIMARY KEY,
    email VARCHAR(320) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);