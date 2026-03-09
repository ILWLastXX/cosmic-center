package base

import (
	"encoding/json"
	"log"
	"net/http"

	beego "github.com/beego/beego/v2/server/web"
)

type MainController struct {
	beego.Controller
}

// ResponseData 统一响应数据结构
type ResponseData struct {
	Success bool        `json:"success"`         // 请求是否成功
	Message string      `json:"message"`         // 响应消息
	Data    interface{} `json:"data"`            // 响应数据
	Error   string      `json:"error,omitempty"` // 错误信息（可选）
	Code    int         `json:"code"`            // 业务状态码
	Token   string      `json:"token,omitempty"` // token（可选）
}

// jsonResponse 统一JSON响应方法
// @param statusCode HTTP状态码
// @param success 请求是否成功
// @param message 响应消息
// @param data 响应数据
func (c *MainController) jsonResponse(statusCode int, success bool, message string, data interface{}, token string) {
	// 设置HTTP状态码
	c.Ctx.ResponseWriter.WriteHeader(statusCode)

	// 设置响应头
	c.Ctx.ResponseWriter.Header().Set("Content-Type", "application/json; charset=utf-8")

	// 构建响应数据
	response := ResponseData{
		Success: success,
		Message: message,
		Data:    data,
		Code:    statusCode,
	}

	if len(token) > 0 {
		response.Token = token
	}

	// 如果是失败响应，设置默认错误信息
	if !success && statusCode >= 400 {
		if message == "" {
			response.Message = "请求失败"
		}
	}

	// 序列化JSON
	jsonData, err := json.Marshal(response)
	if err != nil {
		// 如果JSON序列化失败，记录日志
		log.Printf("JSON序列化失败: %v", err)
		c.Ctx.ResponseWriter.Write([]byte(`{"success":false,"message":"服务器内部错误","data":null,"code":500}`))
		return
	}

	// 输出响应
	_, err = c.Ctx.ResponseWriter.Write(jsonData)
	if err != nil {
		log.Printf("响应写入失败: %v", err)
	}
}

// SuccessResponse 成功响应
func (c *MainController) SuccessResponse(message string, data interface{}) {
	c.jsonResponse(http.StatusOK, true, message, data, "")
}

func (c *MainController) SuccessResponseWithToken(message string, data interface{}, token string) {
	c.jsonResponse(http.StatusOK, true, message, data, token)
}

// ErrorResponse 错误响应
func (c *MainController) ErrorResponse(statusCode int, message string) {
	c.jsonResponse(statusCode, false, message, nil, "")
}

func (c *MainController) Get() {
	c.Data["Website"] = "beego.vip"
	c.Data["Email"] = "astaxie@gmail.com"
	c.TplName = "index.tpl"
}
