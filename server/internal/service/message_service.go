package service

import (
	"errors"

	"mini-app/internal/model"
	"mini-app/internal/repository"
)

type MessageService struct {
	repo       *repository.MessageRepository
	friendRepo *repository.FriendRepository
}

func NewMessageService() *MessageService {
	return &MessageService{
		repo:       repository.NewMessageRepository(),
		friendRepo: repository.NewFriendRepository(),
	}
}

func (s *MessageService) SendMessage(fromID, toID uint, content, msgType string) (*model.Message, error) {
	// Check if they are friends
	if !s.friendRepo.AreFriends(fromID, toID) {
		return nil, errors.New("can only send messages to friends")
	}

	if msgType == "" {
		msgType = "text"
	}

	message := &model.Message{
		FromMemberID: fromID,
		ToMemberID:   toID,
		Content:      content,
		Type:         msgType,
		IsRead:       false,
	}

	if err := s.repo.Create(message); err != nil {
		return nil, err
	}

	return message, nil
}

func (s *MessageService) GetConversation(memberID, friendID uint, page, pageSize int) ([]model.Message, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize
	return s.repo.GetConversation(memberID, friendID, pageSize, offset)
}

func (s *MessageService) GetConversations(memberID uint) (*model.ConversationListResponse, error) {
	conversations, err := s.repo.GetConversations(memberID)
	if err != nil {
		return nil, err
	}

	return &model.ConversationListResponse{
		Conversations: conversations,
	}, nil
}

func (s *MessageService) MarkAsRead(memberID, friendID uint) error {
	return s.repo.MarkAsRead(memberID, friendID)
}

func (s *MessageService) List(req *model.MessageListRequest) (*model.MessageListResponse, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	messages, total, err := s.repo.List(req)
	if err != nil {
		return nil, err
	}

	return &model.MessageListResponse{
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
		Messages: messages,
	}, nil
}

func (s *MessageService) GetStats() (*model.MessageStats, error) {
	return s.repo.GetStats()
}
