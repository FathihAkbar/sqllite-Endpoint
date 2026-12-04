package model

type Nasabah struct {
	CIF          string `gorm:"column:cif;primaryKey" json:"cif"`
	NamaNasabah  string `gorm:"column:nama_nasabah" json:"nama_nasabah"`
	Alamat       string `gorm:"column:alamat" json:"alamat"`
	NoHP         string `gorm:"column:no_hp" json:"no_hp"`
	JenisKelamin string `gorm:"column:jenis_kelamin" json:"jenis_kelamin"`
	IsActive     string `gorm:"column:is_active" json:"is_active"`
	Email        string `gorm:"column:email" json:"email"`
}

func (Nasabah) TableName() string { return "tbl_nasabah" }