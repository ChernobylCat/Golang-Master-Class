package entities

type File struct {
	TableCore
	Title    string `gorm:"type:varchar(255)"`
	Path     string `gorm:"type:varchar(255)"`
	Category string `gorm:"type:varchar(30)"`
}
