package model

import (
	"time"
)

type Announcement struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	Title       string     `gorm:"size:200;not null" json:"title"`
	Content     string     `gorm:"type:text;not null" json:"content"`
	Type        string     `gorm:"size:20;default:notice" json:"type"`
	Status      string     `gorm:"size:20;default:draft" json:"status"`
	PublishTime *time.Time `json:"publish_time"`
	ExpireTime  *time.Time `json:"expire_time"`
	CreatedBy   uint       `json:"created_by"`
	Creator     *Admin     `gorm:"foreignKey:CreatedBy" json:"creator,omitempty"`
	CreatedAt   time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}

func (Announcement) TableName() string {
	return "announcements"
}

type AnnouncementListRequest struct {
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=10"`
	Type     string `form:"type"`
	Status   string `form:"status"`
}

type AnnouncementListResponse struct {
	Total         int64          `json:"total"`
	Page          int            `json:"page"`
	PageSize      int            `json:"page_size"`
	Announcements []Announcement `json:"announcements"`
}

type CreateAnnouncementRequest struct {
	Title       string     `json:"title" binding:"required"`
	Content     string     `json:"content" binding:"required"`
	Type        string     `json:"type"`
	PublishTime *time.Time `json:"publish_time"`
	ExpireTime  *time.Time `json:"expire_time"`
}

type UpdateAnnouncementRequest struct {
	Title       string     `json:"title"`
	Content     string     `json:"content"`
	Type        string     `json:"type"`
	Status      string     `json:"status"`
	PublishTime *time.Time `json:"publish_time"`
	ExpireTime  *time.Time `json:"expire_time"`
}
