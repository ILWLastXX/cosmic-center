package dateils

import (
	"demo05/models"
	routeplan "demo05/models/route_plan"
	"log"

	"github.com/beego/beego/v2/client/orm"
)

type AttractionDateilsModel struct {
	models.BaseModel
	CityId         int     `json:"cityId"`         // 城市id
	AttractionId   int     `json:"attractionId"`   // 景点id
	DetailsType    string  `json:"detailsType"`    // 详情类型
	DetailsInfo    string  `json:"detailsInfo"`    // 详情信息
	StartTime      uint64  `json:"startTime"`      // 开始时间
	EndTime        uint64  `json:"endTime"`        // 结束时间
	AttractionType string  `json:"attractionType"` // 景点类型
	Status         int     `json:"status"`         // 景点状态
	Price          float64 `json:"price"`          // 景点价格
	Style          string  `json:"style"`          // 景点样式
	Name           string  `json:"name"`           // 景点名称
	Introduction   string  `json:"introduction"`   // 景点简介
	Address        string  `json:"address"`        // 景点地址
	VideoUrl       string  `json:"videoUrl"`       // 景点视频url
}

type DateilsModel struct {
	AttractionDateilsModel
	IsAdd bool `json:"isAdd"` // 是否添加到用户的路线中
}

func (m *AttractionDateilsModel) GetAttractionDateils(page, pageSize int, userId int64) (interface{}, error) {

	orm := orm.NewOrm()
	qs := orm.QueryTable(&m)

	var dateils = AttractionDateilsModel{}
	err := qs.Filter("Id", m.Id).One(&dateils)
	if err != nil {
		log.Println("获取景点详情失败:", err)
		return nil, err
	}

	offset := pageSize * (page - 1)

	var list []*AttractionDateilsModel
	// 分页查询景点详情
	num, err := qs.Limit(pageSize, offset).Filter("AttractionId", dateils.AttractionId).All(&list)
	if err != nil {
		return nil, err
	}
	log.Println("num:", num)

	if num == 0 {
		_, err := qs.Limit(pageSize, offset).Filter("CityId", dateils.CityId).All(&list)
		if err != nil {
			return nil, err
		}
		return list, nil
	}

	var newList []*DateilsModel
	route := routeplan.RouteAddModel{}
	for _, v := range list {
		err := orm.QueryTable(&route).Filter("AttractionId", v.AttractionId).Filter("UserId", userId).One(&route)
		if err != nil {
			log.Println("查询用户路线失败:", err)
			dateilsModel := DateilsModel{
				AttractionDateilsModel: *v,
				IsAdd:                  false,
			}
			newList = append(newList, &dateilsModel)
			continue
		}
		dateilsModel := DateilsModel{
			AttractionDateilsModel: *v,
			IsAdd:                  true,
		}
		newList = append(newList, &dateilsModel)
	}

	return newList, nil
}
