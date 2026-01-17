package entities

import (
	"time"
)

type TableCore struct {
	ID        uint       `json:"ID" gorm:"primary_key"`
	CreatedAt time.Time  `json:"CreatedAt" gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt time.Time  `json:"-" gorm:"default:CURRENT_TIMESTAMP" json:",omitempty"`
	DeletedAt *time.Time `json:",omitempty"`
}
