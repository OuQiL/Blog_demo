package controller

import (
	"backend/pkg/ecode"
	"backend/pkg/jwt"
	"backend/pkg/response"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
)

func RefreshTokenHandler(c *gin.Context) {
	refreshToken := c.Request.Header.Get("Authorization")
	if refreshToken == "" {
		response.BadRequest(c)
		return
	}
	parts := strings.SplitN(refreshToken, " ", 2)
	if !(len(parts) == 2 && parts[0] == "Bearer") {
		response.Error(c, ecode.ErrTokenInvalid)
		return
	}
	refreshToken = parts[1]

	res, err := jwt.RefreshToken(refreshToken)
	if err != nil {
		fmt.Println(err)
		response.Error(c, ecode.ErrTokenInvalid)
		return
	}
	response.Success(c, res)
}
