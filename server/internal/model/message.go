package model

import (
	"time"
)

type Message struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	FromMemberID uint      `gorm:"not null" json:"from_member_id"`
	ToMemberID   uint      `gorm:"not null" json:"to_member_id"`
	Content      string    `gorm:"type:text;not null" json:"content"`
	Type         string    `gorm:"size:20;default:text" json:"type"` // text/image/system
	IsRead       bool      `gorm:"default:false" json:"is_read"`
	FromMember   *Member   `gorm:"foreignKey:FromMemberID" json:"from_member,omitempty"`
	ToMember     *Member   `gorm:"foreignKey:ToMemberID" json:"to_member,omitempty"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (Message) TableName() string {
	return "messages"
}

type MessageListRequest struct {
	Page         int  `form:"page,default=1"`
	PageSize     int  `form:"page_size,default=20"`
	FromMemberID uint `form:"from_member_id"`
	ToMemberID   uint `form:"to_member_id"`
	MemberID     uint `form:"member_id"`
}

type MessageListResponse struct {
	Total    int64     `json:"total"`
	Page     int       `json:"page"`
	PageSize int       `json:"page_size"`
	Messages []Message `json:"messages"`
}

type SendMessageRequest struct {
	Content string `json:"content" binding:"required"`
	Type    string `json:"type"`
}

type Conversation struct {
	FriendID     uint      `json:"friend_id"`
	Friend       *Member   `json:"friend,omitempty"`
	LastMessage  string    `json:"last_message"`
	LastTime     time.Time `json:"last_time"`
	UnreadCount  int64     `json:"unread_count"`
}

type ConversationListResponse struct {
	Conversations []Conversation `json:"conversations"`
}

type MessageStats struct {
	TotalMessages  int64 `json:"total_messages"`
	TodayMessages  int64 `json:"today_messages"`
	UnreadMessages int64 `json:"unread_messages"`
}

type WSMessage struct {
	Type    string      `json:"type"` // message/notification/ping/pong
	Payload interface{} `json:"payload"`
}

type WSChatMessage struct {
	FromMemberID uint   `json:"from_member_id"`
	ToMemberID   uint   `json:"to_member_id"`
	Content      string `json:"content"`
	MsgType      string `json:"msg_type"`
}
