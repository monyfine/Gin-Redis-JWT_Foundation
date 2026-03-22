package controller

import (
	"fmt"
	"math/rand"
	"study-go/day7/common"
	"study-go/day7/models"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"study-go/day7/utils"
)

func Register(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
		Phone    string `json:"phone" binding:"required"`
		Code     string `json:"code" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "参数错误或缺失"})
		return
	}

	// 校验验证码
	realCode, err := common.RDB.Get(common.Ctx, "code:"+req.Phone).Result()
	if err != nil {
		c.JSON(400, gin.H{"msg": "验证码已失效"})
		return
	}
	if realCode != req.Code {
		c.JSON(400, gin.H{"msg": "验证码错误"})
		return
	}

	// 判断手机号是否已注册
	var count int64
	common.DB.Model(&models.User{}).Where("phone = ?", req.Phone).Count(&count)
	if count > 0 {
		c.JSON(400, gin.H{"error": "手机号已被注册"})
		return
	}

	// 密码加密
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)

	newUser := models.User{
		Username: req.Username,
		Password: string(hashedPassword),
		Phone:    req.Phone,
	}

	// ✅ 只执行一次创建
	if err := common.DB.Create(&newUser).Error; err != nil {
		fmt.Printf("[致命错误] 写入MySQL失败: %v\n", err)
		c.JSON(500, gin.H{"error": "注册失败"})
		return
	}

	// ✅ 使用过的验证码删除
	common.RDB.Del(common.Ctx, "code:"+req.Phone)

	c.JSON(200, gin.H{"msg": "注册成功"})
}

func SendCode(c *gin.Context) {
	phone := c.Query("phone")
	if phone == "" {
		c.JSON(400, gin.H{"msg": "手机号码为空"})
		return
	}

	lockKey := "limit:" + phone
	isFirst, err := common.RDB.SetNX(common.Ctx, lockKey, "1", 60*time.Second).Result()
	if err != nil {
		c.JSON(500, gin.H{"msg": "服务器错误"})
		return
	}
	if !isFirst {
		c.JSON(429, gin.H{"msg": "发送太频繁，请1分钟后再试"})
		return
	}

	code := fmt.Sprintf("%06v", rand.New(rand.NewSource(time.Now().UnixNano())).Int31n(1000000))

	err = common.RDB.Set(common.Ctx, "code:"+phone, code, 5*time.Minute).Err()
	if err != nil {
		common.RDB.Del(common.Ctx, lockKey)
		c.JSON(500, gin.H{"error": "验证码生成失败"})
		return
	}

	fmt.Printf("【模拟短信】向 %s 发送验证码：%s\n", phone, code)
	c.JSON(200, gin.H{"msg": "验证码已发送", "code": code})
}

func Login(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "参数错误"})
		return
	}

	var user models.User
	// ✅ 这里必须加 .Error ！！！
	if err := common.DB.Where("username=?", req.Username).First(&user).Error; err != nil {
		c.JSON(400, gin.H{"error": "用户不存在"})
		return
	}

	// 校验密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		c.JSON(400, gin.H{"error": "密码错误"})
		return
	}

	// 生成Token
	token, err := utils.GenerateToken(user.ID)
	if err != nil {
		c.JSON(500, gin.H{"error": "Token生成失败"})
		return
	}

	c.JSON(200, gin.H{
		"msg":   "登录成功",
		"token": token,
	})
}

func GetProfile(c *gin.Context) {
	uid, _ := c.Get("user_id")
	c.JSON(200, gin.H{"msg": "成功访问受保护数据", "user_id": uid})
}