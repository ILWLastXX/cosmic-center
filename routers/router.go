package routers

import (
	"demo05/controllers"
	"demo05/controllers/city"
	"demo05/controllers/home"
	"demo05/controllers/login"
	routeplan "demo05/controllers/route_plan"
	"demo05/controllers/user"

	beego "github.com/beego/beego/v2/server/web"
)

func init() {
	beego.Router("/", &controllers.MainController{})
	beego.Router("/login/captcha", &login.LoginController{}, "post:PostCaptcha")
	beego.Router("/login", &login.LoginController{}, "post:PostLogin")
	beego.Router("/user/info", &user.UserController{}, "get:GetUserInfo")
	beego.Router("/user/update", &user.UserController{}, "post:UpdateUserInfo")
	beego.Router("/home/list", &home.HomeController{}, "get:GetHomeList")
	beego.Router("/city/attraction/dateils", &city.CityController{}, "post:PostCityDetails")
	beego.Router("/route/plan/add", &routeplan.PFRouteController{}, "post:AddAttraction")
	beego.Router("/route/plan/submit", &routeplan.PFRouteController{}, "post:PostRoutePlan")
	beego.Router("/route/plan/list", &routeplan.PFRouteController{}, "post:PostRouteList")
}
