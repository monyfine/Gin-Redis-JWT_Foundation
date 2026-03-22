package middleware

import (
	"net/http"
	"strings"
	"study-go/day7/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware() gin.HandlerFunc{
	return func(c *gin.Context) {
		authHeader := c.GetHeader("authorization")
		// 校验 authHeade 是否存在且格式正确 (通常是 Authorization: token)
		if authHeader == ""{
			c.JSON(http.StatusUnauthorized,gin.H{"error":"缺少认证 Token"})
			c.Abort()
			return
		}

		// 行业规范：截取 "Bearer " 后面的真实 Token
		parts := strings.SplitN(authHeader," ",2)
		tokenString := authHeader
		if len(parts) != 2 || parts[0] != "Bearer"{
			// 如果格式不对，直接拒绝！
			c.JSON(http.StatusUnauthorized,gin.H{"error": "Token 格式错误，必须为 'Bearer <token>'"})
			c.Abort()
			return
		}
		// 3. 拿到真正的 Token 字符串
		tokenString = parts[1]
		
		// 解析 Token
		token, _ := jwt.ParseWithClaims(tokenString, &utils.MyClaims{}, func(t *jwt.Token) (interface{}, error) {
			return utils.JwtKey, nil
		})

		if claims, ok := token.Claims.(*utils.MyClaims); ok && token.Valid {
			c.Set("user_id", claims.UserID) // 校验成功，放行并记录 ID
			c.Next()
		} else {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token 无效或已过期"})
			c.Abort()
		}
	}
}