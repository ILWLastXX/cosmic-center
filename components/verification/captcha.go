package verification

import (
	"demo05/models"
	"log"
	"strconv"
	"time"
)

type Captcha struct {
	Phone   string `json:"phone"`
	Captcha int    `json:"captcha"`
}

// StoreCaptcha 存储验证码到Redis
func (c *Captcha) StoreCaptcha() error {
	// 将验证码转换为字符串
	captchaStr := strconv.Itoa(c.Captcha)
	// 设置验证码有效期5分钟
	expiration := 5 * time.Minute
	// 存储到Redis
	err := models.SetSave(c.Phone, captchaStr, expiration)
	if err != nil {
		log.Printf("存储验证码失败: %v, 手机号: %s, 验证码: %d", err, c.Phone, c.Captcha)
		return err
	}

	// TODO: 这里可以添加发送短信验证码的逻辑
	log.Printf("验证码已发送, 手机号: %s, 验证码: %d", c.Phone, c.Captcha)

	return nil
}

// GetStoredCaptcha 从Redis获取验证码
func (c *Captcha) GetStoredCaptcha() (string, error) {
	captcha, err := models.Get(c.Phone)
	if err != nil {
		log.Printf("获取验证码失败: %v, 手机号: %s", err, c.Phone)
		return "", err
	}
	log.Printf("从Redis获取到验证码: %s, 手机号: %s", captcha, c.Phone)

	return captcha, nil
}

// VerifyCaptcha 验证用户输入的验证码是否正确
func (c *Captcha) VerifyCaptcha() (bool, error) {
	// 从Redis获取存储的验证码
	storedCaptcha, err := c.GetStoredCaptcha()
	if err != nil {
		return false, err
	}

	// 将用户输入的验证码转换为字符串
	inputCaptcha := strconv.Itoa(c.Captcha)

	// 比较验证码是否一致
	if storedCaptcha == inputCaptcha {
		log.Printf("验证码验证成功, 手机号: %s", c.Phone)
		// 验证成功后删除Redis中的验证码
		models.Delete(c.Phone)
		return true, nil
	}

	log.Printf("验证码验证失败, 手机号: %s, 输入: %d, 存储: %s", c.Phone, c.Captcha, storedCaptcha)
	return false, nil
}
