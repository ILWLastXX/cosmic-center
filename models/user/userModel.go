package user

import (
	"log"
	"time"

	"demo05/helper/utils"

	"github.com/beego/beego/v2/client/orm"
)

type UserModel struct {
	Id            int64      `json:"userId"`
	CreateTime    time.Time  `orm:"auto_now_add;type(datetime)"`
	UpdateTime    time.Time  `orm:"auto_now_add;type(datetime)"`
	Phone         string     `json:"phone"`
	Nickname      string     `json:"nickname"`
	Email         string     `json:"email"`
	Avatar        string     `json:"avatar"`                     // 头像URL
	Signature     string     `json:"signature"`                  // 签名
	Gender        int        `json:"gender"`                     // 性别: 0未知, 1男, 2女
	Birthday      time.Time  `json:"birthday" orm:"null"`        // 生日，允许为空
	Status        int        `json:"status"`                     // 用户状态: 0禁用, 1启用
	LastLoginTime *time.Time `json:"last_login_time" orm:"null"` // 最后登录时间，允许为空
	IsVerified    bool       `json:"is_verified"`                // 是否验证
}

func (u *UserModel) CreateUserInfo() bool {
	//生成8位随机大写和数字组合的昵称
	u.Nickname = utils.GenerateRandomNickname()
	// 设置默认值
	u.Gender = 0 // 默认未知性别
	u.Status = 1 // 默认启用状态
	now := time.Now()
	u.LastLoginTime = &now                                                                      // 当前时间作为最后登录时间
	u.IsVerified = false                                                                        // 默认未验证
	u.Avatar = "https://q9.itc.cn/q_70/images03/20250730/7e535ac6918d44c4a0ab740ed9aa349d.jpeg" // 默认头像URL
	u.Signature = "说点什么吧"                                                                       // 默认签名

	res, err := orm.NewOrm().Insert(u)
	// 插入数据
	if err != nil {
		log.Printf("创建用户信息失败: %v", err)
		return false
	}
	log.Println("用户信息创建成功", res)
	return true
}

// 获取user信息
func (u *UserModel) GetUserInfo() bool {
	o := orm.NewOrm()
	qs := o.QueryTable(new(UserModel))
	err := qs.Filter("Phone", u.Phone).One(u)
	if err != nil {
		log.Printf("获取用户信息失败: %v", err)
		return false
	}
	return true
}

// 更新用户最后登录时间
func (u *UserModel) UpdateLastLoginTime() bool {
	now := time.Now()
	u.LastLoginTime = &now

	res, err := orm.NewOrm().Update(u, "LastLoginTime")
	if err != nil {
		log.Printf("更新用户最后登录时间失败: %v", err)
		return false
	}

	log.Printf("更新用户最后登录时间成功，影响行数: %d", res)
	return true
}

// 更新用户信息
func (u *UserModel) UpdateUserInfo() bool {
	println("u.Nickname:", u.Nickname)
	// 只更新需要修改的字段，避免影响创建时间等不可修改的字段
	updateFields := []string{"Nickname", "Email", "Gender", "Birthday", "Status", "IsVerified", "Avatar", "Signature"}
	if len(u.Avatar) == 0 {
		//删除avatar
		for i, v := range updateFields {
			if v == "Avatar" {
				updateFields = append(updateFields[:i], updateFields[i+1:]...)
			}
		}
	}
	if len(u.Signature) == 0 {
		//删除signature
		for i, v := range updateFields {
			if v == "Signature" {
				updateFields = append(updateFields[:i], updateFields[i+1:]...)
			}
		}
	}
	res, err := orm.NewOrm().Update(u, updateFields...)
	if err != nil {
		log.Printf("更新用户信息失败: %v", err)
		return false
	}

	log.Printf("更新用户信息成功，影响行数: %d", res)
	return true
}
