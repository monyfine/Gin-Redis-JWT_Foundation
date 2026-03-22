package main

import (
	"study-go/day7/common"
	"study-go/day7/models"
	"study-go/day7/routes"
)

func main() {
	common.InitDB()
	common.DB.AutoMigrate(&models.User{})// 自动建表
	
	r := routes.InitRouter()
	r.Run(":8080")
}