// 建立“中枢神经” (routes 文件夹)
// 把路由（URL 地址）统一管理。
package routes

import (
	"study-go/day7/controller"
	"study-go/day7/middleware"

	"github.com/gin-gonic/gin"
)
func InitRouter() *gin.Engine{
	r := gin.Default()
	r.POST("/send-code",controller.SendCode)
	r.POST("/register",controller.Register)
	r.POST("/login",controller.Login)

	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware())
	{
		api.GET("/profile",controller.GetProfile)
	}

	return r
}