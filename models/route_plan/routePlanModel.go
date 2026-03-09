package routeplan

import (
	"demo05/models"
	"log"

	"github.com/beego/beego/v2/client/orm"
)

type RoutePlanModel struct {
	models.BaseModel
	Title         string `json:"title"`                      // 路线标题
	ImageUrl      string `json:"imageUrl"`                   // 路线图片url
	RoutePlan     string `orm:"type(text)" json:"routePlan"` // 路线计划
	AttractionIds string `json:"attractionIds"`              // 景点id列表
	Info          string `json:"info"`                       // 其他信息
	UserId        int    `json:"userId"`                     // 用户id
	Time          string `json:"time"`                       // 时间
}

type RoutePlanListModel struct {
	RoutePlanList []*RoutePlanModel `json:"routePlanList"`
	AddRouteList  []*RouteAddModel  `json:"addRouteList"`
}

func (r *RoutePlanModel) GetRoutePlan(userId int64) (*RoutePlanListModel, error) {
	routeList := []*RoutePlanModel{}
	num, err := orm.NewOrm().QueryTable(r).Filter("UserId", userId).All(&routeList)
	if err != nil || num == 0 {
		return nil, err
	}
	addRouteList := []*RouteAddModel{}
	num, err = orm.NewOrm().QueryTable(&RouteAddModel{}).Filter("UserId", userId).All(&addRouteList)
	if err != nil || num == 0 {
		return nil, err
	}

	routePlan := RoutePlanListModel{
		RoutePlanList: routeList,
		AddRouteList:  addRouteList,
	}

	log.Println("routePlan:", routePlan)

	return &routePlan, nil
}
