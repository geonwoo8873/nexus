# 1. PostgrSQL Table [v1]

> [!NOTE]
> SQL 데이터 타입과 형식에 대한 키워드 설명은 NOTE 임베드내 작성
> - **BIGINT** = 8 bytes 정수형으로 가장 큰 정수까지 저장 가능
> - **AUTO_INCREMENT** = 자동 증가 설정
> - **CURRENT_TIMESTAMP** = 현재 로컬 시간 기준으로 기록 [Time.Now()와 같은 개념이지만 SQL만의 키워드 방식]
> - **ENUM** = 여러 타입을 정의를 하여 하나의 배열 형태로 선언

## 1.1 User

```go
router.GET("/api/v1/users/*")
router.POST("/api/v1/sigin/*")
router.PUT("/api/v1/register/*")
router.DELETE("/api/v1/delete/*")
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
| created_at   | TIMESTAMP | -                                                                         | 사용자 생성, 업데이트, 삭제 시점 시간 [TIME DURECTION = NOW()]                                                                     |

## 1.2 File

```go
router.POST("/api/v1/storage/*")
router.GET("/api/v1/storage/*")
router.PUT("/api/v1/storage/*")
router.DELETE("/api/v1/storage/*")
```

```sql
CREATE TABLE files (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    filename VARCHAR(255) NOT NULL,
    filepath VARCHAR(500) NOT NULL,
    file_type ENUM('UPLOAD', 'RESULT') NOT NULL,
    size INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

| NAME       | TYPE       | API                                  | DESCRIPTION                                            |
| ---------- | ---------- | ------------------------------------ | ------------------------------------------------------ |
| id         | BIGINT     | -                                    | 파일의 고유한 아이디 번호 생성                         |
| filename   | VARCHAR    | `/api/v1/storage/{:filename}{:type}` | -                                                      |
| filepath   | VARCHAR    | `/api/v1/storage/{:filepath}`        | -                                                      |
| file_type  | ENUM       | -                                    | 사용자의 행동에 따라 Upload와 Result(`Download`)       |
| size       | INT        | -                                    | 파일의 크기                                            |
| created_at | TIMESTAMPE | -                                    | 파일이 업로드 완료된 시간과 기타 행위에 대한 시간 기록 |


## 1.3 Computing

```go
router.POST("/api/v1/computing/*")
router.GET("/api/v1/computing/*")
router.PUT("/api/v1/computing/*")
router.DELETE("/api/v1/computing/*")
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

| NAME           | TYPE      | API                                                                                | DESCRIPTION                                                                                                         |
| -------------- | --------- | ---------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| id             | BIGINT    | -                                                                                  | 고유한 Container 번호 생성                                                                                          |
| name           | VARCHAR   | POST /api/v1/computing/instance/{:contianer_name}                                  | 컨테이너가 생성되면 중복 데이터 검증 혹은 삭제되었을 시 데이터 삭제 검증                                            |
| image          | VARCHAR   | POST /api/v1/computing/image/{:image_name}                                         | 이미지가 생성되면 중복 데이터 검증 혹은 삭제되었을 시 데이터 삭제 검증                                              |
| host_port      | VARCHAR   | `GET /api/v1/computing/instance/{:port}`, `PUT /api/v1/computing/instance/{:port}` | 사용자가 컨테이너통해 접근하는한 Port                                                                               |
| container_port | VARCHAR   | -                                                                                  | 기본적으로 컨테이너의 포트는 공개되지 않도록 하는 것이 우선이지만 사용자의 추가 설정으로 노출될 수 있도록 해야한다. |
| status         | ENUM      | GET /api/v1/computing/{:container}                                                 | 컨테이너의 기본적인 시각적 상태 정보를 제공                                                                         |
| create_at      | TIMESTAMP | -                                                                                  | 컨테이너의 생성과 삭제 시간을 기록할 수 있도록 정의                                                                 |

> [!NOTE]
> Container 환경에서 Port는 내부적으로 Int 타입으로 표현이 될 수 보일 수 있지만, Terminal 또는 Arg를 통해 입력되는 값은 String 타입으로 수신된다. 따라서 포트 번호에 대한 입력 검증 및 변환 로직을 반드시 포함해야 한다.
> 한편, 10,000번 이하의 포트는 시스템 서비스에서 사용하는 경우가 많으므로 기본 권장 범위는 20,000~60,000번으로 설정하는 것이 바람직하다. 다만 10,000번대 포트도 사용 가능하도록 허용하되, 사용 시 경고 문구를 표시하여 사용자가 잠재적인 포트 충돌 위험을 인지할 수 있도록 해야 한다.