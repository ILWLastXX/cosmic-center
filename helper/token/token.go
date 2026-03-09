package token

import (
	"errors"
	"time"

	beego "github.com/beego/beego/v2/server/web"
	"github.com/dgrijalva/jwt-go"
)

type Token struct {
	UserID int64  `json:"userId"`
	Phone  string `json:"phone"`
	Token  string `json:"token"`
	jwt.StandardClaims
}

// 生成token
func (t *Token) CreateToken() (string, error) {
	// 设置Token过期时间，例如2小时后过期
	expireTime := time.Now().Add(time.Hour * 24 * 7).Unix()

	t.StandardClaims = jwt.StandardClaims{
		ExpiresAt: expireTime,
		Issuer:    "demo05",
	}

	jwtSecret, _ := beego.AppConfig.String("jwt.secret")
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, t)
	tokenString, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		return "", err
	}
	t.Token = tokenString
	return tokenString, nil
}

// token解析
func (t *Token) ParseToken(tokenString string) (*Token, error) {
	jwtSecret, _ := beego.AppConfig.String("jwt.secret")
	token, err := jwt.ParseWithClaims(tokenString, t, func(token *jwt.Token) (interface{}, error) {
		return []byte(jwtSecret), nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*Token); ok && token.Valid {
		claims.Token = tokenString
		return claims, nil
	}
	return nil, errors.New("invalid token")
}
