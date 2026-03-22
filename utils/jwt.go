//生成和解析“假条”。
package utils

import (
	"time"
	"github.com/golang-jwt/jwt/v5"
)
var JwtKey = []byte("your_secret_key")
type MyClaims struct {
	UserID uint
	jwt.RegisteredClaims
}
func GenerateToken(userID uint)(string,error){
	expirationTime := time.Now().Add(24*time.Hour)// 有效期24小时
	claims := &MyClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt: jwt.NewNumericDate(time.Now()),
			Issuer: "my_app",
			Subject: "user_token",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(JwtKey)
}