package models

import "time"

type BaseModel struct {
	Id         int64     `json:"id"`
	CreateTime time.Time `orm:"auto_now_add;type(datetime)"`
	UpdateTime time.Time `orm:"auto_now_add;type(datetime)"`
}
