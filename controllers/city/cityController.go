package city

import (
	"demo05/controllers/base"
	"demo05/helper/network"
	"demo05/models"
	"demo05/models/dateils"
	"log"
	"strconv"
)

type CityController struct {
	base.MainController
}

func (c *CityController) PostCityDetails() {
	network := &network.Network{}
	// 获取请求头
	if !network.GetHeader(c.Ctx.Request.Header, &c.MainController) {
		return
	}

	detailsId, err := strconv.Atoi(c.GetString("detailsId"))
	page, err := strconv.Atoi(c.GetString("page"))
	pageSize, err := strconv.Atoi(c.GetString("pageSize"))

	if err != nil {
		c.ErrorResponse(400, err.Error())
		return
	}
	log.Println("detailsId:", detailsId)

	detailsModel := dateils.AttractionDateilsModel{
		BaseModel: models.BaseModel{Id: int64(detailsId)},
	}

	res, err := detailsModel.GetAttractionDateils(page, pageSize, network.UserId)
	if err != nil {
		c.ErrorResponse(400, err.Error())
		return
	}

	c.SuccessResponse("success", res)
}
