package models

import "time"

type User struct {
	Id        int       `orm:"auto" json:"id"`
	Username  string    `orm:"size(100);unique" json:"username"`
	Password  string    `orm:"size(255)" json:"-"`
	Role      string    `orm:"size(20)" json:"role"`
	Nama      string    `orm:"size(200)" json:"nama"`
	RefId     int       `orm:"default(0)" json:"ref_id"`
	CreatedAt time.Time `orm:"auto_now_add;type(datetime)" json:"created_at"`
	UpdatedAt time.Time `orm:"auto_now;type(datetime)" json:"updated_at"`
}

func (u *User) TableName() string {
	return "user"
}
