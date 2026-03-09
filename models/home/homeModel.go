package home

import "demo05/models"

type HomeModel struct {
	models.BaseModel
	HeaderList   []string `json:"headerList"`   // 首页头列表
	CityInfo     string   `json:"cityInfo"`     // 城市简介
	CityLogo     string   `json:"cityLogo"`     // 城市logo
	HotAdList    []string `json:"hotAdList"`    // 热门广告列表
	CategoryList []string `json:"categoryList"` // 分类列表
}
