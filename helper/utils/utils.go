package utils

import (
	"math/rand"
	"time"
)

// 生成随机昵称
func GenerateRandomNickname() string {
	// 初始化随机种子
	rand.Seed(time.Now().UnixNano())

	// 定义字符集
	letters := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digits := "0123456789"
	allChars := letters + digits

	// 首位必须是大写字母
	result := make([]byte, 6)
	result[0] = letters[rand.Intn(len(letters))]

	// 后5位可以是数字或大写字母
	for i := 1; i < 6; i++ {
		result[i] = allChars[rand.Intn(len(allChars))]
	}

	return string(result)
}
