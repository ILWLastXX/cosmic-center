package main

import (
	"demo05/creat"
	"demo05/helper/httpclient"
	"demo05/models"
	_ "demo05/routers"
	"log"
	"os"
	"os/signal"
	"syscall"

	beego "github.com/beego/beego/v2/server/web"
)

func main() {
	models.InitDB()
	creat.SetModel()
	models.InitRedis()
	httpclient.InitHTTPClient()

	// 设置信号处理，在应用退出时关闭数据库连接
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-c
		models.CloseDB()
		log.Println("应用程序收到退出信号，正在关闭...")
		os.Exit(0)
	}()

	// 启动beego应用
	log.Println("启动beego应用...")
	beego.Run()
}
