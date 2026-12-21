package models

type User struct {
	ID       uint   `json:"id" gorm:"primaryKey"`
	Nama     string `json:"nama" gorm:"type:varchar(100);not null"`
	Email    string `json:"email" gorm:"type:varchar(150);uniqueIndex;not null"`
	Password string `json:"-" gorm:"type:varchar(255);not null"`
}