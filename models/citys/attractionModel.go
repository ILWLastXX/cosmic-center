package citys

import (
	"demo05/models"

	"github.com/beego/beego/v2/client/orm"
)

type AttractionModel struct {
	models.BaseModel
	CityId         int    `json:"cityId"`         // 景点城市id
	Name           string `json:"name"`           // 景点名称
	EnName         string `json:"enName"`         // 景点英文名称
	LogoUrl        string `json:"logoUrl"`        // 景点logo
	Info           string `json:"info"`           // 景点简介
	AttractionType string `json:"attractionType"` // 景点类型
	Status         int    `json:"status"`         // 景点状态
	Url            string `json:"url"`            // 景点url
	DetailsId      string `json:"detailsId"`      // 景点详情id
	VideoUrl       string `json:"videoUrl"`       // 景点视频url
	ImageUrl       string `json:"imageUrl"`       // 景点图片url
}

type AttractionImagesModel struct {
	models.BaseModel
	AttractionId int    `json:"attractionId"` // 景点id
	ImageUrl     string `json:"imageUrl"`     // 景点图片url
	Status       int    `json:"status"`       // 景点图片状态
	DetailsId    int    `json:"detailsId"`    // 景点图片id
}

type AttractionVideosModel struct {
	models.BaseModel
	AttractionId int    `json:"attractionId"` // 景点id
	VideoUrl     string `json:"videoUrl"`     // 景点视频url
	Status       int    `json:"status"`       // 景点视频状态
	DetailsId    int    `json:"detailsId"`    // 景点视频id
}

type AttractionsModel struct {
	AttractionModel
	Images []*AttractionImagesModel `json:"images"`
	Videos []*AttractionVideosModel `json:"videos"`
}

func (m *AttractionModel) GetAttractionsList() (interface{}, error) {
	orm := orm.NewOrm()
	qs := orm.QueryTable(&m)
	var list []*AttractionModel
	_, err := qs.Filter("CityId", m.CityId).All(&list)
	if err != nil {
		return nil, err
	}

	return list, nil
}

// 获取城市景点图片列表
/*func (a *AttractionModel) GetAttractionsList() (interface{}, error) {
	var newModel = AttractionsModel{}
	var newList []*AttractionsModel

	orm := orm.NewOrm()
	qs := orm.QueryTable(&a)
	var list []*AttractionModel
	_, err := qs.Filter("CityId", a.CityId).All(&list)
	if err != nil {
		return nil, err
	}

	for _, item := range list {
		newModel.AttractionModel = *item

		var images []*AttractionImagesModel
		qs = orm.QueryTable(&AttractionImagesModel{})
		_, err := qs.Filter("AttractionId", item.Id).All(&images)
		if err != nil {
			return nil, err
		}
		newModel.Images = images

		qs = orm.QueryTable(&AttractionVideosModel{})
		var videos []*AttractionVideosModel
		_, err = qs.Filter("AttractionId", item.Id).All(&videos)
		if err != nil {
			return nil, err
		}
		newModel.Videos = videos

		newList = append(newList, &newModel)
	}

	return newList, nil
}
*/
