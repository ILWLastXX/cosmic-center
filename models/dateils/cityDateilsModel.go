package dateils

import "demo05/models"

type CityDateilsModel struct {
	models.BaseModel
	CityId      int    `json:"cityId"`      // 城市id
	DetailsType string `json:"detailsType"` // 详情类型
	DetailsInfo string `json:"detailsInfo"` // 详情信息
}
