package login

import (
	"demo05/controllers/base"
	"demo05/helper/token"
	"demo05/models"
	"demo05/models/login"
	"demo05/models/user"
	"log"
	"strconv"
	"time"
)

type LoginController struct {
	base.MainController
}

func (c *LoginController) PostCaptcha() {
	log.Printf("---------------------------------\n")
	phone := c.GetString("phone")

	//手机号校验
	if phone == "" {
		c.ErrorResponse(400, "手机号不能为空")
		return
	}

	// network := &network.Network{
	// 	IP: c.Ctx.Input.IP(),
	// }

	// ip校验
	// if !network.CheckIP() {
	// 	c.ErrorResponse(400, "请求失败，请稍后再试")
	// 	return
	// }

	loginModel := &login.LoginModel{
		Phone: phone,
	}
	loginModel.GetCaptcha()

	if loginModel.Captcha == 0 {
		c.ErrorResponse(500, "验证码生成失败")
		return
	}
	data := map[string]string{
		"phone":   phone,
		"captcha": strconv.Itoa(loginModel.Captcha),
	}
	c.SuccessResponse("验证码发送成功", data)
}

func (c *LoginController) PostLogin() {
	log.Printf("登录请求")
	phone := c.GetString("phone")
	captcha := c.GetString("captcha")

	//手机号校验
	if phone == "" {
		c.ErrorResponse(400, "手机号不能为空")
		return
	}

	//验证码校验
	if captcha == "" {
		c.ErrorResponse(400, "验证码不能为空")
		return
	}
	code, _ := strconv.Atoi(captcha)
	// 校验验证码
	loginModel := &login.LoginModel{
		Phone:   phone,
		Captcha: code,
	}

	if !loginModel.CheckCaptcha() {
		c.ErrorResponse(400, "验证码错误")
		return
	}

	// 生产token
	tokenModel := &token.Token{
		Phone: phone,
	}
	tokenString, err := tokenModel.CreateToken()
	if err != nil {
		c.ErrorResponse(500, "token生成失败")
		return
	}

	// 生成userinfo
	userModel := &user.UserModel{
		Phone: phone,
	}

	isHave := userModel.GetUserInfo()
	if !isHave {
		res := userModel.CreateUserInfo()
		if !res {
			c.ErrorResponse(500, "用户信息创建失败")
			return
		}
	} else {
		// 更新用户最后登录时间
		userModel.UpdateLastLoginTime()
	}
	// 关联user和token
	models.SetSave(phone, tokenString, time.Hour*24)
	c.SuccessResponseWithToken("登录成功", userModel, tokenString)

}
