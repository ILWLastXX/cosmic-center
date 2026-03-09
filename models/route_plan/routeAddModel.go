package routeplan

import (
	"demo05/models"
	"demo05/models/citys"
	"demo05/models/user"
	"log"

	"github.com/beego/beego/v2/client/orm"
)

type RouteAddModel struct {
	models.BaseModel
	UserId       int64  `json:"userId"`       // 用户id
	AttractionId string `json:"attractionId"` // 景点id
	Status       int    `json:"status"`       // 状态
}

func (r *RouteAddModel) AddRoute(isAdd bool) bool {
	// 校验用户是否存在
	user := &user.UserModel{}
	err := orm.NewOrm().QueryTable(user).Filter("Id", r.UserId).One(user)
	if err != nil {
		log.Println("用户不存在")
		return false
	}

	// 校验景点是否存在
	attraction := &citys.AttractionModel{}
	err = orm.NewOrm().QueryTable(attraction).Filter("Id", r.AttractionId).One(attraction)
	if err != nil {
		log.Println("景点不存在")
		return false
	}

	// 校验景点是否已添加到用户的路线中
	routeAdd := &RouteAddModel{}
	err = orm.NewOrm().QueryTable(routeAdd).Filter("UserId", r.UserId).Filter("AttractionId", r.AttractionId).One(routeAdd)
	if err == nil && isAdd {
		log.Println("景点已添加到用户的路线中")
		return true
	}

	if isAdd {
		// 添加景点到用户的路线中
		r.Status = 1
		_, err = orm.NewOrm().Insert(r)
		if err != nil {
			return false
		}
		return true
	} else {
		// 从用户的路线中移除景点
		_, err = orm.NewOrm().Delete(routeAdd)
		if err != nil {
			log.Println("从用户的路线中移除景点失败")
			return false
		}
		return true
	}

}
