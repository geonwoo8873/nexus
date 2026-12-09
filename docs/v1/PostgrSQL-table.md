# 1. PostgrSQL Table [v1]

## 1.1 User

```go
router.POST("/api/v1/sigin/*")
router.GET("/api/v1/users/*")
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

| NAME         | TYPE      | API                                                                       | DESCRIPTION                                                                                                                        |
| ------------ | --------- | ------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------- |
| id           | BIGINT    | -                                                                         | 사용자의 고유한 아이디 번호 생성 번호                                                                                              |
| email        | VARCHAR   | `POST /api/v1/signin/user/{:email}`, `PUT /api/v1/register/user/{:email}` | 사용자 Signin에서 이메일 검증과 Register에서 이메일 등록 시 동일 이메일 데이터 확인                                                |
| password     | VARCHAR   | -                                                                         | 사용자 Signin에서 패스워드 검증과 Register에서 패스워드 등록                                                                       |
| account_type | INT       | -                                                                         | 사용자의 계정은 기본적으로 1로 설정되지만, 관리자는 0, 기타는 2로 정의한다. [단 기타는 추후 별도의 관리 방식이 필요할 것으로 추측] |
| created_at   | TIMESTAMP | -                                                                         | 사용자 생성과 삭제 시점 시간 [TIME DURECTION = NOW()]                                                                              |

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

| NAME       | TYPE       | API                                  | DESCRIPTION                                            |
| ---------- | ---------- | ------------------------------------ | ------------------------------------------------------ |
| id         | BIGINT     | -                                    | 파일의 고유한 아이디 번호 생성                         |
| filename   | VARCHAR    | `/api/v1/storage/{:filename}{:type}` | -                                                      |
| filepath   | VARCHAR    | `/api/v1/storage/{:filepath}`        | -                                                      |
| file_type  | ENUM       | -                                    | 사용자의 행동에 따라 Upload와 Result(`Download`)       |
| created_at | TIMESTAMPE | -                                    | 파일이 업로드 완료된 시간과 기타 행위에 대한 시간 기록 |


## 1.3 Container

```go
router.POST("/api/v1/docker/*")
router.GET("/api/v1/docker/*")
router.DELETE("/api/v1/docker/*")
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

| NAME           | TYPE      | API                                            | DESCRIPTION                                                                                                         |
| -------------- | --------- | ---------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| id             | BIGINT    | -                                              | 고유한 Container 번호 생성                                                                                          |
| name           | VARCHAR   | POST /api/v1/docker/instance/{:contianer_name} | 컨테이너가 생성되면 중복 데이터 검증 혹은 삭제되었을 시 데이터 삭제 검증                                            |
| image          | VARCHAR   | POST /api/v1/docker/image/{:image_name}        | 이미지가 생성되면 중복 데이터 검증 혹은 삭제되었을 시 데이터 삭제 검증                                              |
| host_port      | INT       | POST /api/v1/docker/host/{:port}               | 사용자가 컨테이너통해 접근하는한 Port                                                                               |
| container_port | INT       | -                                              | 기본적으로 컨테이너의 포트는 공개되지 않도록 하는 것이 우선이지만 사용자의 추가 설정으로 노출될 수 있도록 해야한다. |
| status         | ENUM      | GET /api/v1/docker/{:container}                | 컨테이너의 기본적인 시각적 상태 정보를 제공                                                                         |
| create_at      | TIMESTAMP | -                                              | 컨테이너의 생성과 삭제 시간을 기록할 수 있도록 정의                                                                 |
