package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func SignInUser(ctx *gin.Context) {
	email := ctx.PostForm("email")
	password := ctx.PostForm("password")

	if email == "" || password == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"email":    email,
			"password": password,
			"error":    "이메일과 패스워드 미입력",
			"alert":    "이메일과 패스워드를 입력해주세요.",
			"status":   http.StatusBadRequest,
		})

		return
	}

	if password != "" {
		if len(password) < 9 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"password": password,
				"error":    "패스워드 자릿 수 부족",
				"alert":    "매우 짧은 비밀번호 입니다.",
				"status":   http.StatusBadRequest,
			})

			return
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"email":    email,
		"password": password,
		"message":  "사용자가 성공적으로 로그인했습니다.",
		"status":   http.StatusOK,
	})
}
