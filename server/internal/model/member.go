package model

import (
	"time"
)

type Member struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	MemberNo     string     `gorm:"size:20;uniqueIndex;not null" json:"member_no"`
	Name         string     `gorm:"size:100;not null" json:"name"`
	Phone        string     `gorm:"size:20;uniqueIndex;not null" json:"phone"`
	Email        string     `gorm:"size:100" json:"email"`
	Avatar       string     `gorm:"size:500" json:"avatar"`
	Gender       string     `gorm:"size:10" json:"gender"`
	Birthday     *time.Time `json:"birthday"`
	Bio          string     `gorm:"type:text" json:"bio"`
	Address      string     `gorm:"type:text" json:"address"`
	Status       string     `gorm:"size:20;default:active" json:"status"`
	LastActiveAt *time.Time `json:"last_active_at"`
	Remark       string     `gorm:"type:text" json:"remark"`
	CreatedAt    time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}

func (Member) TableName() string {
	return "members"
}

type MemberListRequest struct {
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=10"`
	Search   string `form:"search"`
	Status   string `form:"status"`
	Gender   string `form:"gender"`
}

type MemberListResponse struct {
	Total    int64    `json:"total"`
	Page     int      `json:"page"`
	PageSize int      `json:"page_size"`
	Members  []Member `json:"members"`
}

type CreateMemberRequest struct {
	Name     string     `json:"name" binding:"required"`
	Phone    string     `json:"phone" binding:"required"`
	Email    string     `json:"email"`
	Avatar   string     `json:"avatar"`
	Gender   string     `json:"gender"`
	Birthday *time.Time `json:"birthday"`
	Bio      string     `json:"bio"`
	Address  string     `json:"address"`
	Remark   string     `json:"remark"`
}

type UpdateMemberRequest struct {
	Name     string     `json:"name"`
	Phone    string     `json:"phone"`
	Email    string     `json:"email"`
	Avatar   string     `json:"avatar"`
	Gender   string     `json:"gender"`
	Birthday *time.Time `json:"birthday"`
	Bio      string     `json:"bio"`
	Address  string     `json:"address"`
	Status   string     `json:"status"`
	Remark   string     `json:"remark"`
}

type MemberStats struct {
	Total       int64 `json:"total"`
	Active      int64 `json:"active"`
	Inactive    int64 `json:"inactive"`
	Cancelled   int64 `json:"cancelled"`
	MaleCount   int64 `json:"male_count"`
	FemaleCount int64 `json:"female_count"`
	NewToday    int64 `json:"new_today"`
	NewThisWeek int64 `json:"new_this_week"`
}

type MemberLoginRequest struct {
	Phone string `json:"phone" binding:"required"`
	Code  string `json:"code" binding:"required"`
}

type MemberLoginResponse struct {
	Token  string `json:"token"`
	Member Member `json:"member"`
}

type UpdateProfileRequest struct {
	Name     string     `json:"name"`
	Email    string     `json:"email"`
	Avatar   string     `json:"avatar"`
	Gender   string     `json:"gender"`
	Birthday *time.Time `json:"birthday"`
	Bio      string     `json:"bio"`
	Address  string     `json:"address"`
}
