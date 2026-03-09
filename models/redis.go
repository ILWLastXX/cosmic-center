package models

import (
	"context"
	"fmt"
	"log"
	"time"

	beego "github.com/beego/beego/v2/server/web"
	"github.com/redis/go-redis/v9"
)

var Ctx = context.Background()
var Rdb *redis.Client // 全局Redis客户端

func init() {
	fmt.Printf("------------------------------\n")
}

func InitRedis() {
	fmt.Printf("------------------------------\n")

	addr, _ := beego.AppConfig.String("redis_host")
	addr2, _ := beego.AppConfig.String("redis_port")
	addr3 := addr + ":" + addr2
	password, _ := beego.AppConfig.String("redis_password")
	db := beego.AppConfig.DefaultInt("redis_db", 0)
	// 初始化Redis客户端
	Rdb = redis.NewClient(&redis.Options{
		Addr:     addr3,
		Password: password,
		DB:       db,
	})
	log.Printf("Redis连接地址: %s, 数据库: %d", addr3, db)
	// 测试连接是否通畅
	_, err := Rdb.Ping(Ctx).Result()
	if err != nil {
		log.Println("Redis连接失败:", err)
	} else {
		log.Println("Redis连接成功")
	}
}

func SetSave(key string, value interface{}, expiration time.Duration) error {
	return Rdb.Set(Ctx, key, value, expiration).Err()
}

func Get(key string) (string, error) {
	return Rdb.Get(Ctx, key).Result()
}

func Delete(key string) {
	Rdb.Del(Ctx, key)
}
