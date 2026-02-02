package middlewares

import (
	"backend/pkg/ecode"
	myjwt "backend/pkg/jwt"
	"backend/pkg/response"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func JWTAuthMiddleware() func(c *gin.Context) {
	return func(c *gin.Context) {
		authorizationValue := c.GetHeader("Authorization")
		if len(authorizationValue) == 0 || !strings.HasPrefix(authorizationValue, "Bearer ") {
			response.Error(c, ecode.ErrTokenInvalid)
			c.Abort()
			return
		}
		accessToken := strings.TrimPrefix(authorizationValue, "Bearer ")
		// 解析token获取用户id
		var claim myjwt.MyClaims
		token, err := jwt.ParseWithClaims(accessToken, &claim, func(token *jwt.Token) (interface{}, error) {
			return []byte(myjwt.JwtSecret), nil
		})
		if err != nil || !token.Valid {
			response.Error(c, ecode.ErrTokenInvalid)
			c.Abort()
			return
		}
		// 将当前请求的userid信息保存到请求的上下文c上
		c.Set("userID", claim.UserID)
		c.Next() // 后续的处理函数可以用过c.Get("userID")来获取当前请求的用户信息
	}
}
