package dal

import (
	"gorm.io/gorm"
	"time"
)

type ShortenLinkEntity struct {
	gorm.Model
	Id           int           `gorm:"primary_key;auto_increment"`
	OriginalLink string        `gorm:"uniqueIndex"`
	ShortenLink  string        `gorm:"uniqueIndex"`
	Clicks       []ClickEntity `gorm:"foreignKey:short_link_id"`
}

type ClickEntity struct {
	gorm.Model
	ShortLinkId int `gorm:"not null"`
	UserAgent   string
	IpAddress   string
	Timestamp   time.Time
	ShortLink   ShortenLinkEntity `gorm:"references:id"`
}
