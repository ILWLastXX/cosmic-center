package user

import (
	"demo05/controllers/base"
	"demo05/helper/network"
	"demo05/models/files"
	"demo05/models/user"
	"io"
	"log"
	"strconv"
)

type UserController struct {
	base.MainController
}

func (c *UserController) GetUserInfo() {
	network := &network.Network{}
	// 获取请求头
	if !network.GetHeader(c.Ctx.Request.Header, &c.MainController) {
		return
	}

	userModel := &user.UserModel{
		Phone: network.Phone,
	}
	res := userModel.GetUserInfo()
	if !res {
		c.ErrorResponse(400, "获取用户信息失败")
		return
	}

	c.SuccessResponse("获取用户信息成功", userModel)
}

// 用户信息修改
func (c *UserController) UpdateUserInfo() {
	network := &network.Network{}
	// 获取请求头
	if !network.GetHeader(c.Ctx.Request.Header, &c.MainController) {
		return
	}
	// 获取请求参数
	nickname := c.GetString("nickname")
	email := c.GetString("email")
	gender, _ := strconv.Atoi(c.GetString("gender"))
	signature := c.GetString("signature")

	userModel := &user.UserModel{
		Phone:     network.Phone,
		Nickname:  nickname,
		Email:     email,
		Gender:    gender,
		Signature: signature,
	}

	// 获取上传的文件
	if file, header, err := c.GetFile("file"); err == nil && file != nil {
		log.Println("上传文件到云盘")
		// 读取文件内容
		content, err := io.ReadAll(file)
		if err != nil {
			log.Printf("读取文件内容失败: %v", err)
			file.Close()
			c.ErrorResponse(400, "读取文件内容失败")
			return
		}
		file.Close() // 关闭文件，因为已经读取完毕
		log.Println("file:", header.Filename)
		// 上传文件到云盘
		filesModel := &files.FilesModel{
			Content:    content,
			FileHeader: header,
		}
		fileURL, err := filesModel.UploadFile()
		if err != nil {
			log.Printf("上传文件到云盘失败: %v", err)
			c.ErrorResponse(400, "上传文件到云盘失败")
			return
		}
		userModel.Avatar = fileURL
	}

	userModel.Id = network.UserId
	res := userModel.UpdateUserInfo()
	if !res {
		c.ErrorResponse(400, "更新用户信息失败")
		return
	}
	// 更新用户信息
	updateModel := &user.UserModel{
		Phone: userModel.Phone,
	}
	res = updateModel.GetUserInfo()
	if !res {
		c.ErrorResponse(400, "获取用户信息失败")
		return
	}

	c.SuccessResponse("更新用户信息成功", updateModel)
}
