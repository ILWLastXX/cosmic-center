package network

import (
	"demo05/controllers/base"
	userToken "demo05/helper/token"
	"demo05/models"
	"demo05/models/user"
	"log"
	"net/http"
	"time"
)

type Network struct {
	IP     string `json:"ip"`
	Phone  string `json:"phone"`
	UserId int64  `json:"userId"`
}

// 获取请求头
func (n *Network) GetHeader(header http.Header, c *base.MainController) bool {
	// 校验请求头是否包含必要字段
	tokenString := header.Get("token")
	log.Println("tokenString:", tokenString)
	if tokenString == "" {
		c.ErrorResponse(401, "token不能为空")
		return false
	}
	// 校验token是否有效
	tokenModel := &userToken.Token{}
	claims, err := tokenModel.ParseToken(tokenString)
	if err != nil {
		c.ErrorResponse(401, "token无效或已过期")
		return false
	}
	redisToken, _ := models.Get(claims.Phone)

	if redisToken != claims.Token {
		c.ErrorResponse(401, "token已失效，请重新登录")
		return false
	}
	// 获取用户userid
	userModel := &user.UserModel{
		Phone: claims.Phone,
	}
	res := userModel.GetUserInfo()
	if res {
		n.UserId = userModel.Id
	}
	n.Phone = claims.Phone
	return true
}

// ip防刷
func (n *Network) CheckIP() bool {

	// 校验请求头是否包含必要字段
	if n.IP == "" {
		return false
	}

	redisIp, _ := models.Get(n.IP)
	if n.IP == redisIp {
		return false
	}
	models.SetSave(n.IP, n.IP, time.Minute)
	return true
}
