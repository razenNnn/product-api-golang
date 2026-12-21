package models

type Produk struct {
	ID    uint   `json:"id" gorm:"primaryKey"`
	Nama  string `json:"nama"`
	Harga int    `json:"harga"`
}