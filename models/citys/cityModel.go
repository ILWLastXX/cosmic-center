package citys

import (
	"demo05/models"
	"log"

	"github.com/beego/beego/v2/client/orm"
)

type CityModel struct {
	models.BaseModel
	CityId     int     `json:"cityId"`     // 城市id
	CityName   string  `json:"cityName"`   // 城市名称
	CityEnName string  `json:"cityEnName"` // 城市英文名称
	CityLogo   string  `json:"cityLogo"`   // 城市logo
	CityInfo   string  `json:"cityInfo"`   // 城市简介
	Latitude   float64 `json:"latitude"`   // 纬度
	Longitude  float64 `json:"longitude"`  // 经度
	Climate    string  `json:"climate"`    // 气候
	Traffic    string  `json:"traffic"`    // 交通
	CityType   int     `json:"cityType"`   // 城市类型
	ImageUrl   string  `json:"imageUrl"`   // 城市图片url
}

type CityInfoModel struct {
	CityModel
	Attractons []*AttractionModel `json:"attractions"`
	Activity   []*ActivityModel   `json:"activity"`
	Life       []*CityLifeModel   `json:"life"`
}

func (m *CityModel) GetCityInfoList() (interface{}, error) {
	var info CityInfoModel

	var newCityModel = CityModel{}

	orm := orm.NewOrm()
	qs := orm.QueryTable(&m)
	err := qs.Filter("CityId", m.CityId).One(&newCityModel)
	if err != nil {
		return nil, err
	}
	log.Println(newCityModel)

	// 城市列表
	info.CityModel = newCityModel

	// 景点
	attraction := AttractionModel{CityId: m.CityId}
	res, err := attraction.GetAttractionsList()
	if err != nil {
		return nil, err
	}
	info.Attractons = res.([]*AttractionModel)

	// // 活动
	activity := ActivityModel{CityId: m.CityId}
	res, err = activity.GetActivityList()
	if err != nil {
		return nil, err
	}
	info.Activity = res.([]*ActivityModel)

	// // 生活
	cityLife := CityLifeModel{CityId: m.CityId}
	res, err = cityLife.GetCityLifeList()
	if err != nil {
		return nil, err
	}
	info.Life = res.([]*CityLifeModel)

	return info, nil
}
