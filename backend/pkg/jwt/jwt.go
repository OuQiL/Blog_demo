package jwt

import (
	"backend/model"

	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	TokenExpireDuration        = time.Hour * 24     // token过期时间1天
	RefreshTokenExpireDuration = time.Hour * 24 * 7 //刷新token过期时间7天
)

var JwtSecret = []byte("secret_key") // jwt密钥

type MyClaims struct {
	UserID int64 `json:"user_id"`
	jwt.RegisteredClaims
}

// 生成JWT token
func GenJwt(userID int64) (*model.TokenRes, error) {
	claims := &MyClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "violet",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(TokenExpireDuration)),
		},
	}
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedAToken, err := accessToken.SignedString([]byte(JwtSecret))
	if err != nil {
		return nil, err
	}
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, &MyClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "violet",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(RefreshTokenExpireDuration)),
		},
	})
	signedRToken, err := refreshToken.SignedString([]byte(JwtSecret))
	if err != nil {

		return nil, err
	}
	return &model.TokenRes{
		AccessToken:  signedAToken,
		RefreshToken: signedRToken,
	}, nil

}

func RefreshToken(refreshToken string) (res *model.RefreshTokenRes, err error) {
	token, err := jwt.ParseWithClaims(refreshToken, &MyClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(JwtSecret), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*MyClaims)
	if !ok || !token.Valid {
		return nil, err
	}
	newToken, err := GenJwt(claims.UserID)
	if err != nil {
		return nil, err
	}
	return &model.RefreshTokenRes{
		AccessToken:  newToken.AccessToken,
		RefreshToken: refreshToken,
	}, nil
}
