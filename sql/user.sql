-- 1. Password는 반드시 요청 받은 값에서 해시 처리 후 저장하도록 해야한다. [권장: SHA-256]
CREATE TABLE IF NOT EXISTS user_table (
    id INT PRIMARY KEY AUTO_INCREMENT,
    username VARCHAR(255) NOT NULL,
    password VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);