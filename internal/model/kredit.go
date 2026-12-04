package model

type Kredit struct {
	CIF           string `gorm:"column:cif" json:"cif"`
	NoKontrak     string `gorm:"column:no_kontrak;primaryKey" json:"no_kontrak"`
	ProductCode   string `gorm:"column:product_code" json:"product_code"`
	TglKredit     string `gorm:"column:tgl_kredit" json:"tgl_kredit"`
	SubBranchCode string `gorm:"column:sub_branch_code" json:"sub_branch_code"`
	Amount        string `gorm:"column:amount" json:"amount"`
	StatusRek     string `gorm:"column:status_rek" json:"status_rek"`
}

func (Kredit) TableName() string { return "tbl_kredit" }