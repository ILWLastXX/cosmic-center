package citys

import (
	"demo05/models"

	"github.com/beego/beego/v2/client/orm"
)

type ActivityModel struct {
	models.BaseModel
	ActivityName      string `json:"activityName"`      // 活动名称
	ActivityInfo      string `json:"activityInfo"`      // 活动简介
	CityId            int    `json:"cityId"`            // 活动城市id
	ActivityStartTime uint64 `json:"activityStartTime"` // 活动开始时间
	ActivityEndTime   uint64 `json:"activityEndTime"`   // 活动结束时间
	ActivityUrl       string `json:"activityUrl"`       // 活动url
	ActivityType      string `json:"activityType"`      // 活动类型
	ActivityStatus    int    `json:"activityStatus"`    // 活动状态
	PosterImage       string `json:"posterImage"`       // 活动海报
}

func (m *ActivityModel) GetActivityList() (interface{}, error) {
	var list []*ActivityModel
	orm := orm.NewOrm()
	qs := orm.QueryTable(&m)
	_, err := qs.Filter("CityId", m.CityId).All(&list)
	if err != nil {
		return nil, err
	}
	return list, nil
}
