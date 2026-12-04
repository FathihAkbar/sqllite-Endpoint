package model

type Branch struct {
	SubBranchCode string `gorm:"column:sub_branch_code;primaryKey" json:"sub_branch_code"`
	SubBranchName string `gorm:"column:sub_branch_name" json:"sub_branch_name"`
	BranchCode    string `gorm:"column:branch_code" json:"branch_code"`
	BranchName    string `gorm:"column:branch_name" json:"branch_name"`
	AreaCode      string `gorm:"column:area_code" json:"area_code"`
	AreaName      string `gorm:"column:area_name" json:"area_name"`
	RegionCode    string `gorm:"column:region_code" json:"region_code"`
	RegionName    string `gorm:"column:region_name" json:"region_name"`
	Flag          string `gorm:"column:flag" json:"flag"`
}

func (Branch) TableName() string { return "tbl_branch" }