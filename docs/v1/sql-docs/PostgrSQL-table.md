# 1. PostgrSQL Table [v1]

## 1.1 User

```go
router.POST("/api/v1/sigin/*")
router.PUT("/api/v1/register/*")
```

```sql
CREATE TABLE users (
    id BIGINT PRIMARY KEY,
    email VARCHAR(320) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
```

| NAME       | TYPE      | API                                                                       | DESCRIPTION                                                                         |
| ---------- | --------- | ------------------------------------------------------------------------- | ----------------------------------------------------------------------------------- |
| id         | BIGINT    | -                                                                         | 사용자의 고유한 아이디 번호 생성 번호                                               |
| email      | VARCHAR   | `POST /api/v1/signin/user/{:email}`, `PUT /api/v1/register/user/{:email}` | 사용자 Signin에서 이메일 검증과 Register에서 이메일 등록 시 동일 이메일 데이터 확인 |
| password   | VARCHAR   | -                                                                         | 사용자 Signin에서 패스워드 검증과 Register에서 패스워드 등록                        |
| created_at | TIMESTAMP | -                                                                         | 사용자 생성과 삭제 시점 시간 [TIME DURECTION = NOW()]                               |

## 1.2 File

```sql
CREATE TABLE files (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    filename VARCHAR(255) NOT NULL,
    filepath VARCHAR(500) NOT NULL,
    file_type ENUM('UPLOAD', 'RESULT') NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

| NAME       | TYPE       | API                                | DESCRIPTION                                            |
| ---------- | ---------- | ---------------------------------- | ------------------------------------------------------ |
| id         | BIGINT     | -                                  | 파일의 고유한 아이디 번호 생성                         |
| filename   | VARCHAR    | /api/v1/storage/{:filename}{:type} | -                                                      |
| filepath   | VARCHAR    | -                                  | -                                                      |
| file_type  | ENUM       | -                                  | 사용자의 행동에 따라 Upload와 Result(`Download`)       |
| created_at | TIMESTAMPE | -                                  | 파일이 업로드 완료된 시간과 기타 행위에 대한 시간 기록 |


## 1.3 Container

```go
router.POST("/api/v1/docker/*")
```

```sql
CREATE TABLE containers (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    image VARCHAR(255) NOT NULL,
    host_port INT NOT NULL,
    container_port INT NOT NULL,
    status ENUM('RUNNING', 'STOPPED', 'PAUSED') NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

- BIGINT = 8 bytes 정수형으로 가장 큰 정수까지 저장 가능
- AUTO_INCREMENT = 자동 증가 설정

| NAME      | TYPE    | API                                            | DESCRIPTION                                                              |
| --------- | ------- | ---------------------------------------------- | ------------------------------------------------------------------------ |
| id        | BIGINT  | -                                              | 고유한 Container 번호 생성                                               |
| name      | VARCHAR | POST /api/v1/docker/instance/{:contianer-name} | 컨테이너가 생성되면 중복 데이터 검증 혹은 삭제되었을 시 데이터 삭제 검증 |
| image     | VARCHAR | POST /api/v1/docker/image/{:image-name}        | 이미지가 생성되면 중복 데이터 검증 혹은 삭제되었을 시 데이터 삭제 검증   |
| host_port | INT     | POST /api/v1/docker/host/{:port}               | 사용자가 컨테이너통해 접근하는한 Port                                    |
|           |