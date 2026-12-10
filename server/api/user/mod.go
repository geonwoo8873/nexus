package api

/*
현재 버전: v1
1. User의 권한은 Role 필드로 분리하고, Admin [0], User [1], Test [2]로 정의한다.
*/
type User struct {
	Username string
	Email    string
	Password string
	Role     int
}
