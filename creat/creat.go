package creat

import (
	"demo05/models"
	"demo05/models/citys"
	"demo05/models/dateils"
	routeplan "demo05/models/route_plan"
	"demo05/models/user"
	"log"

	"github.com/beego/beego/v2/client/orm"
	_ "github.com/go-sql-driver/mysql"
)

// SetModel 使用beego ORM创建数据表
func SetModel() {
	// 获取数据库配置
	dbType := models.DBType
	dbUser := models.DBUser
	dbPass := models.DBPass
	dbHost := models.DBHost
	dbPort := models.DBPort
	dbName := models.DBName
	dbCharset := models.DBCharset

	// 构建beego ORM的数据库连接字符串
	ormDSN := dbUser + ":" + dbPass + "@tcp(" + dbHost + ":" + dbPort + ")/" + dbName + "?charset=" + dbCharset + "&loc=Local"

	// 注册数据库驱动
	orm.RegisterDriver(dbType, orm.DRMySQL)

	// 注册数据库连接
	err := orm.RegisterDataBase("default", dbType, ormDSN)
	if err != nil {
		log.Fatalf("ORM注册数据库连接失败: %v", err)
	}

	// 注册模型
	orm.RegisterModel(new(user.UserModel))
	orm.RegisterModel(new(citys.CityModel))
	orm.RegisterModel(new(citys.CityLifeModel))
	orm.RegisterModel(new(citys.ActivityModel))
	orm.RegisterModel(new(citys.AttractionModel))
	orm.RegisterModel(new(citys.AttractionImagesModel))
	orm.RegisterModel(new(citys.AttractionVideosModel))
	orm.RegisterModel(new(dateils.AttractionDateilsModel))
	orm.RegisterModel(new(routeplan.RoutePlanModel))
	orm.RegisterModel(new(routeplan.RouteAddModel))

	// 自动创建表
	// 参数1: 是否强制重新创建表(删除并重新创建)
	// 参数2: 是否创建关联表(外键)
	// 参数3: 是否显示SQL语句
	err = orm.RunSyncdb("default", false, true)
	if err != nil {
		log.Fatalf("创建数据表失败: %v", err)
	}

	userInfoSet()
	cityLifeSet()
	attractionSet()

	log.Println("使用ORM成功创建数据表")
}

func userInfoSet() {
	// 创建一个ORM实例
	o := orm.NewOrm()

	// 设置user_model表的id自增起始值为10000
	_, err := o.Raw("ALTER TABLE user_model AUTO_INCREMENT = 10000").Exec()
	if err != nil {
		log.Printf("设置自增起始值失败: %v", err)
	} else {
		log.Println("成功设置user_model表id自增起始值为10000")
	}

	// 为新增的字段设置默认值和约束
	// 设置gender字段默认值为0
	_, err = o.Raw("ALTER TABLE user_model MODIFY COLUMN gender INT NOT NULL DEFAULT 0").Exec()
	if err != nil {
		log.Printf("设置gender字段默认值失败: %v", err)
	} else {
		log.Println("成功设置gender字段默认值为0")
	}

	// 设置status字段默认值为1
	_, err = o.Raw("ALTER TABLE user_model MODIFY COLUMN status INT NOT NULL DEFAULT 1").Exec()
	if err != nil {
		log.Printf("设置status字段默认值失败: %v", err)
	} else {
		log.Println("成功设置status字段默认值为1")
	}

	// 设置is_verified字段默认值为0
	_, err = o.Raw("ALTER TABLE user_model MODIFY COLUMN is_verified TINYINT(1) NOT NULL DEFAULT 0").Exec()
	if err != nil {
		log.Printf("设置is_verified字段默认值失败: %v", err)
	} else {
		log.Println("成功设置is_verified字段默认值为0")
	}
}

func cityLifeSet() {
	// 创建一个ORM实例
	o := orm.NewOrm()

	// 设置city_life_model表的id自增起始值为10000
	_, err := o.Raw("ALTER TABLE city_life_model AUTO_INCREMENT = 10000").Exec()
	if err != nil {
		log.Printf("设置自增起始值失败: %v", err)
	} else {
		log.Println("成功设置city_life_model表id自增起始值为10000")
	}
}

func attractionSet() {
	// 创建一个ORM实例
	o := orm.NewOrm()

	// 设置attraction_model表的id自增起始值为10000
	_, err := o.Raw("ALTER TABLE attraction_model AUTO_INCREMENT = 10000").Exec()
	if err != nil {
		log.Printf("设置自增起始值失败: %v", err)
	} else {
		log.Println("成功设置attraction_model表id自增起始值为10000")
	}
}
