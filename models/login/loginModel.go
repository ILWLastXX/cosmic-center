package login

import (
	"demo05/components/verification"
	"log"
	"math/rand"

	beego "github.com/beego/beego/v2/server/web"
)

type LoginModel struct {
	Phone   string `json:"phone"`
	Captcha int    `json:"captcha"`
}

// GetCaptcha 生成并存储验证码
func (m *LoginModel) GetCaptcha() bool {
	// 生成六位随机验证码
	captcha := rand.Intn(900000) + 100000
	log.Println("生成的验证码:", captcha)

	// 创建验证码对象
	captchaObj := verification.Captcha{
		Phone:   m.Phone,
		Captcha: captcha,
	}

	// 存储验证码到Redis
	err := captchaObj.StoreCaptcha()
	if err != nil {
		log.Printf("验证码存储失败: %v", err)
		return false
	}
	m.Captcha = captcha
	return true
}

// CheckCaptcha 校验验证码
func (m *LoginModel) CheckCaptcha() bool {
	// 校验验证码
	captchaObj := verification.Captcha{
		Phone:   m.Phone,
		Captcha: m.Captcha,
	}
	// 测试账号 如果是8888开头 则验证码为123456
	if beego.BConfig.RunMode == "dev" {
		if m.Phone[:4] == "8888" {
			captchaObj.Captcha = 888888
			return true
		}
	}

	// 校验验证码
	res, err := captchaObj.VerifyCaptcha()
	if err != nil {
		log.Printf("验证码校验失败: %v", err)
		return false
	}
	return res
}
