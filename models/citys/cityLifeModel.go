package citys

import (
	"demo05/models"

	"github.com/beego/beego/v2/client/orm"
)

type CityLifeModel struct {
	models.BaseModel
	CityId     int    `json:"cityId"`     // 城市id
	LifeName   string `json:"lifeName"`   // 生活名称
	LifeEnName string `json:"lifeEnName"` // 生活英文名称
	LifeLogo   string `json:"lifeLogo"`   // 生活logo
	LifeType   string `json:"lifeType"`   // 生活类型
	LifeTitle  string `json:"lifeTitle"`  // 生活标题
	LifeInfo   string `json:"lifeInfo"`   // 生活简介
	LifeUrl    string `json:"lifeUrl"`    // 生活url
}

func (m *CityLifeModel) GetCityLifeList() (interface{}, error) {
	var list []*CityLifeModel
	orm := orm.NewOrm()
	qs := orm.QueryTable(&m)
	_, err := qs.Filter("CityId", m.CityId).All(&list)
	if err != nil {
		return nil, err
	}
	return list, nil
}
