package common

import (
	"context"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)
var (
	DB *gorm.DB
	RDB *redis.Client
	Ctx = context.Background()
)
func InitDB(){
	// 搬移 MySQL 初始化
	dsn := "root:123456@tcp(127.0.0.1:3306)/test_db?charset=utf8mb4&parseTime=True&loc=Local"

	db, _ := gorm.Open(mysql.Open(dsn),&gorm.Config{})

	DB = db

	// 搬移 Redis 初始化
	RDB = redis.NewClient(&redis.Options{Addr:"localhost:6379"})
}