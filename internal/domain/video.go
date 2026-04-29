package domain

import (
	"time"

	"github.com/google/uuid"
)

type Video struct {
	Id          uuid.UUID `gorm:"type:uuid;primaryKey"json:"id"`
	Tittle      string    `gorm:"type:varchar(255);notnull"json:"title"`
	Description string    `gorm:"type:text"json:"description"`
	URL         string    `gorm:"type:varchar(255)"json:"url"`

	Thumbnail string `gorm:"type:varchar(255)"json:"thumbnail"`
	Duration  int    `gorm:"type:int"json:"duration"`

	Status string `gorm:"type:varchar(50);notnull"json:"status"`

	Likes int `gorm:"type:int"json:"likes"`
	Views int `gorm:"type:int"json:"views"`

	CreatedAt time.Time `gorm:"autoCreateTime"json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"json:"updated_at"`
	DeletedAt time.Time `gorm:"type:datetime"json:"deleted_at"`
}
