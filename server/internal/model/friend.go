package model

import (
	"time"
)

type FriendRequest struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	FromMemberID uint      `gorm:"not null" json:"from_member_id"`
	ToMemberID   uint      `gorm:"not null" json:"to_member_id"`
	Type         string    `gorm:"size:20;not null" json:"type"` // like/friend
	Message      string    `gorm:"type:text" json:"message"`
	Status       string    `gorm:"size:20;default:pending" json:"status"` // pending/accepted/rejected
	FromMember   *Member   `gorm:"foreignKey:FromMemberID" json:"from_member,omitempty"`
	ToMember     *Member   `gorm:"foreignKey:ToMemberID" json:"to_member,omitempty"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (FriendRequest) TableName() string {
	return "friend_requests"
}

type Friendship struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	MemberID  uint      `gorm:"not null" json:"member_id"`
	FriendID  uint      `gorm:"not null" json:"friend_id"`
	Type      string    `gorm:"size:20;not null" json:"type"` // mutual_like/friend
	Member    *Member   `gorm:"foreignKey:MemberID" json:"member,omitempty"`
	Friend    *Member   `gorm:"foreignKey:FriendID" json:"friend,omitempty"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (Friendship) TableName() string {
	return "friendships"
}

type FriendRequestListRequest struct {
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=10"`
	Type     string `form:"type"`
	Status   string `form:"status"`
}

type FriendRequestListResponse struct {
	Total    int64           `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
	Requests []FriendRequest `json:"requests"`
}

type FriendshipListRequest struct {
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=10"`
	Type     string `form:"type"`
	MemberID uint   `form:"member_id"`
}

type FriendshipListResponse struct {
	Total       int64        `json:"total"`
	Page        int          `json:"page"`
	PageSize    int          `json:"page_size"`
	Friendships []Friendship `json:"friendships"`
}

type SendFriendRequestRequest struct {
	Message string `json:"message"`
}

type HandleFriendRequestRequest struct {
	Action string `json:"action" binding:"required,oneof=accept reject"`
}

type MemberFriendListResponse struct {
	Total   int64    `json:"total"`
	Friends []Member `json:"friends"`
}
