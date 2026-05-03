package model

type Pagination struct {
	Page  int `form:"page" binding:"numeric,gt=0" json:"page"`
	Limit int `form:"limit" binding:"numeric,gt=0,lte=100" json:"limit"`
}
