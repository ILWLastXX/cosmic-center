package route_plan

import (
	"demo05/models/citys"
	"log"
	"strconv"
	"strings"

	"github.com/beego/beego/v2/client/orm"
)

func RoutePlanning(attractionIds string) (string, error) {
	if attractionIds == "" {
		log.Println("景点列表为空")
		return "", nil
	}
	var attractions []*citys.AttractionModel

	list := strings.Split(attractionIds, ",")
	var listInt64 []int64
	for _, id := range list {
		intId, _ := strconv.Atoi(id)
		listInt64 = append(listInt64, int64(intId))
	}
	log.Println("景点列表:", listInt64)
	o := orm.NewOrm()
	num, err := o.QueryTable("attraction_model").Filter("Id__in", listInt64).All(&attractions)
	if err != nil {
		log.Println("查询景点失败:", err)
		return "", err
	}
	log.Println("查询到", num, "条景点")

	var attractionNames []string
	for _, attraction := range attractions {
		log.Println(attraction.Name)
		attractionNames = append(attractionNames, attraction.Name)
	}
	attractionNamesStr := strings.Join(attractionNames, "、")
	log.Printf("帮我规划三天两晚去%s的合理旅行路线并推荐景点附近特色美食", attractionNamesStr)
	return attractionNamesStr, nil
}
