package model

type Product struct {
	ProductCode string `gorm:"column:product_code;primaryKey" json:"product_code"`
	Product     string `gorm:"column:product" json:"product"`
}

func (Product) TableName() string { return "tbl_product" }