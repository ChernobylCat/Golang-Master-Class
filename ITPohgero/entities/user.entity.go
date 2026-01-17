package entities

type User struct {
	TableCore
	Name     string `gorm:"type:varchar(100)"`
	Uniq     string `gorm:"type:varchar(100)"`
	Email    string `gorm:"type:varchar(100);unique"`
	Phone    string `gorm:"type:varchar(100);unique"`
	Password []byte ``
	Role     string `gorm:"default:'member'"`
}
