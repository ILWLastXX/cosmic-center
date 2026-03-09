package route_plan

import (
	"demo05/controllers/base"
	"demo05/helper/network"
	routeplan "demo05/models/route_plan"
	"log"
	"strconv"
)

type PFRouteController struct {
	base.MainController
}

// 添加景点
func (c *PFRouteController) AddAttraction() {
	network := &network.Network{}
	// 获取请求头
	if !network.GetHeader(c.Ctx.Request.Header, &c.MainController) {
		return
	}

	userId := network.UserId
	attractionId := c.GetString("attractionId")
	//删除还是添加
	isAdd, err := strconv.Atoi(c.GetString("isAdd"))
	if err != nil {
		c.ErrorResponse(400, "请求失败，请稍后再试")
		return
	}
	isAddBool := isAdd == 1

	log.Println("userId:", userId, "attractionId:", attractionId, "isAddBool:", isAddBool)

	// 校验景点id是否为空
	if attractionId == "" {
		c.ErrorResponse(400, "景点id不能为空")
		return
	}

	routeAdd := &routeplan.RouteAddModel{
		UserId:       userId,
		AttractionId: attractionId,
	}

	// 添加景点到用户的路线中
	if !routeAdd.AddRoute(isAddBool) {
		c.ErrorResponse(400, "添加失败，请稍后再试")
		return
	}

	c.SuccessResponse("success", true)
}

// 提交
func (c *PFRouteController) PostRoutePlan() {
	network := &network.Network{}
	// 获取请求头
	if !network.GetHeader(c.Ctx.Request.Header, &c.MainController) {
		return
	}

	attractionIds := c.GetString("attractionIds")
	routePlan, err := RoutePlanning(attractionIds)
	if err != nil {
		c.ErrorResponse(400, err.Error())
		return
	}

	c.SuccessResponse("success", routePlan)
}

// 获取
func (c *PFRouteController) PostRouteList() {
	network := &network.Network{}
	// 获取请求头
	if !network.GetHeader(c.Ctx.Request.Header, &c.MainController) {
		return
	}

	userId := network.UserId
	model := routeplan.RoutePlanModel{}
	routePlan, err := model.GetRoutePlan(userId)
	if err != nil {
		c.ErrorResponse(400, err.Error())
		return
	}

	c.SuccessResponse("success", routePlan)
}
