package httpclient

import (
	"log"
	"net"
	"net/http"
	"time"
)

// 创建一个全局的HTTP客户端实例
var Client *http.Client

// InitHTTPClient 初始化HTTP客户端，设置超时时间
func InitHTTPClient() {
	// 设置超时时间
	Client = &http.Client{
		// 连接超时时间：建立TCP连接的超时时间
		Timeout: 30 * time.Second,
		// 传输层超时设置
		Transport: &http.Transport{
			// 连接超时时间
			DialContext: (&net.Dialer{
				Timeout:   10 * time.Second, // 拨号超时
				KeepAlive: 30 * time.Second, // 保持连接时间
			}).DialContext,
			// TLS握手超时时间
			TLSHandshakeTimeout: 10 * time.Second,
			// 读取响应头超时时间
			ResponseHeaderTimeout: 10 * time.Second,
			// 最大空闲连接数
			MaxIdleConns: 100,
			// 每个主机的最大空闲连接数
			MaxIdleConnsPerHost: 10,
			// 空闲连接的最大保持时间
			IdleConnTimeout: 90 * time.Second,
			// 禁用HTTP/2
			// ForceAttemptHTTP2: true,
		},
	}

	log.Println("HTTP客户端初始化完成，已设置超时时间")
}

// GetHTTPClient 获取HTTP客户端实例
func GetHTTPClient() *http.Client {
	if Client == nil {
		InitHTTPClient()
	}
	return Client
}
