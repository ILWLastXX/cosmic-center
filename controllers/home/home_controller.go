package home

import (
	"demo05/controllers/base"
	"demo05/models/citys"
	"strconv"
)

type HomeController struct {
	base.MainController
}

func (c *HomeController) GetHomeList() {

	// network := &network.Network{}
	// // 获取请求头
	// if !network.GetHeader(c.Ctx.Request.Header) {
	// 	c.ErrorResponse(400, "请求失败，请稍后再试")
	// 	return
	// }

	cityId, err := strconv.Atoi(c.GetString("cityId"))
	if err != nil {
		c.ErrorResponse(400, err.Error())
		return
	}
	city := citys.CityModel{CityId: cityId}
	res, err := city.GetCityInfoList()
	if err != nil {
		c.ErrorResponse(400, err.Error())
		return
	}

	c.SuccessResponse("success", res)
}
