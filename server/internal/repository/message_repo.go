package repository

import (
	"time"

	"mini-app/internal/model"
	"mini-app/pkg/database"

	"gorm.io/gorm"
)

type MessageRepository struct {
	db *gorm.DB
}

func NewMessageRepository() *MessageRepository {
	return &MessageRepository{db: database.GetDB()}
}

func (r *MessageRepository) Create(message *model.Message) error {
	return r.db.Create(message).Error
}

func (r *MessageRepository) FindByID(id uint) (*model.Message, error) {
	var message model.Message
	err := r.db.Preload("FromMember").Preload("ToMember").First(&message, id).Error
	if err != nil {
		return nil, err
	}
	return &message, nil
}

func (r *MessageRepository) List(req *model.MessageListRequest) ([]model.Message, int64, error) {
	var messages []model.Message
	var total int64

	query := r.db.Model(&model.Message{})

	if req.MemberID != 0 {
		query = query.Where("from_member_id = ? OR to_member_id = ?", req.MemberID, req.MemberID)
	} else {
		if req.FromMemberID != 0 {
			query = query.Where("from_member_id = ?", req.FromMemberID)
		}
		if req.ToMemberID != 0 {
			query = query.Where("to_member_id = ?", req.ToMemberID)
		}
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (req.Page - 1) * req.PageSize
	err = query.Preload("FromMember").Preload("ToMember").
		Order("created_at DESC").
		Offset(offset).Limit(req.PageSize).
		Find(&messages).Error
	if err != nil {
		return nil, 0, err
	}

	return messages, total, nil
}

func (r *MessageRepository) GetConversation(memberID, friendID uint, limit, offset int) ([]model.Message, error) {
	var messages []model.Message
	err := r.db.Where(
		"(from_member_id = ? AND to_member_id = ?) OR (from_member_id = ? AND to_member_id = ?)",
		memberID, friendID, friendID, memberID,
	).Order("created_at DESC").Limit(limit).Offset(offset).Find(&messages).Error
	return messages, err
}

func (r *MessageRepository) GetConversations(memberID uint) ([]model.Conversation, error) {
	var conversations []model.Conversation

	rows, err := r.db.Raw(`
		WITH latest_messages AS (
			SELECT DISTINCT ON (LEAST(from_member_id, to_member_id), GREATEST(from_member_id, to_member_id))
				id, from_member_id, to_member_id, content, created_at
			FROM messages
			WHERE from_member_id = ? OR to_member_id = ?
			ORDER BY LEAST(from_member_id, to_member_id), GREATEST(from_member_id, to_member_id), created_at DESC
		)
		SELECT
			CASE WHEN from_member_id = ? THEN to_member_id ELSE from_member_id END as friend_id,
			content as last_message,
			created_at as last_time
		FROM latest_messages
		ORDER BY created_at DESC
	`, memberID, memberID, memberID).Rows()

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var conv model.Conversation
		if err := rows.Scan(&conv.FriendID, &conv.LastMessage, &conv.LastTime); err != nil {
			return nil, err
		}

		// Get unread count
		r.db.Model(&model.Message{}).
			Where("from_member_id = ? AND to_member_id = ? AND is_read = ?", conv.FriendID, memberID, false).
			Count(&conv.UnreadCount)

		// Get friend info
		var friend model.Member
		r.db.First(&friend, conv.FriendID)
		conv.Friend = &friend

		conversations = append(conversations, conv)
	}

	return conversations, nil
}

func (r *MessageRepository) MarkAsRead(memberID, friendID uint) error {
	return r.db.Model(&model.Message{}).
		Where("from_member_id = ? AND to_member_id = ? AND is_read = ?", friendID, memberID, false).
		Update("is_read", true).Error
}

func (r *MessageRepository) GetStats() (*model.MessageStats, error) {
	var stats model.MessageStats

	r.db.Model(&model.Message{}).Count(&stats.TotalMessages)

	today := time.Now().Truncate(24 * time.Hour)
	r.db.Model(&model.Message{}).Where("created_at >= ?", today).Count(&stats.TodayMessages)

	r.db.Model(&model.Message{}).Where("is_read = ?", false).Count(&stats.UnreadMessages)

	return &stats, nil
}
