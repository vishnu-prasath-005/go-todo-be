package model

type UpdateTask struct {
	Title       *string `json:"title" binding:"omitempty,min=3,max=20"`
	Description *string `json:"description" binding:"omitempty,min=3,max=30"`
	Status      *string `json:"status" binding:"omitempty,oneof=pending onprogress completed"`
}
