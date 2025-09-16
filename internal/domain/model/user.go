package model

import (
	"time"
)

type User struct {
	ID        uint          `gorm:"primaryKey"`
	Name      string        `gorm:"size:255;not null"`
	Email     string        `gorm:"size:255;not null;unique"`
	Password  string        `gorm:"size:255;not null"`
	Sessions  []UserSession `gorm:"foreignKey:UserID"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type UserSession struct {
	ID           uint `gorm:"primaryKey"`
	UserID       uint
	DeviceID     string `gorm:"size:255;not null"`
	IPAddress    string `gorm:"size:255;not null"`
	UserAgent    string `gorm:"size:255"`
	RefreshToken string `gorm:"size:255;not null"`
	IsRevoked    bool   `gorm:"default:false"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	ExpiredAt    time.Time
}
