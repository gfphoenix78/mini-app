package service

import (
	"errors"
	"time"

	"mini-app/internal/model"
	"mini-app/internal/repository"
)

type AnnouncementService struct {
	repo *repository.AnnouncementRepository
}

func NewAnnouncementService() *AnnouncementService {
	return &AnnouncementService{
		repo: repository.NewAnnouncementRepository(),
	}
}

func (s *AnnouncementService) Create(adminID uint, req *model.CreateAnnouncementRequest) (*model.Announcement, error) {
	announcement := &model.Announcement{
		Title:       req.Title,
		Content:     req.Content,
		Type:        req.Type,
		Status:      "draft",
		PublishTime: req.PublishTime,
		ExpireTime:  req.ExpireTime,
		CreatedBy:   adminID,
	}

	if announcement.Type == "" {
		announcement.Type = "notice"
	}

	if err := s.repo.Create(announcement); err != nil {
		return nil, err
	}

	return announcement, nil
}

func (s *AnnouncementService) GetByID(id uint) (*model.Announcement, error) {
	return s.repo.FindByID(id)
}

func (s *AnnouncementService) Update(id uint, req *model.UpdateAnnouncementRequest) (*model.Announcement, error) {
	announcement, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("announcement not found")
	}

	if req.Title != "" {
		announcement.Title = req.Title
	}
	if req.Content != "" {
		announcement.Content = req.Content
	}
	if req.Type != "" {
		announcement.Type = req.Type
	}
	if req.Status != "" {
		announcement.Status = req.Status
	}
	if req.PublishTime != nil {
		announcement.PublishTime = req.PublishTime
	}
	if req.ExpireTime != nil {
		announcement.ExpireTime = req.ExpireTime
	}

	if err := s.repo.Update(announcement); err != nil {
		return nil, err
	}

	return announcement, nil
}

func (s *AnnouncementService) Delete(id uint) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("announcement not found")
	}

	return s.repo.Delete(id)
}

func (s *AnnouncementService) List(req *model.AnnouncementListRequest) (*model.AnnouncementListResponse, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	announcements, total, err := s.repo.List(req)
	if err != nil {
		return nil, err
	}

	return &model.AnnouncementListResponse{
		Total:         total,
		Page:          req.Page,
		PageSize:      req.PageSize,
		Announcements: announcements,
	}, nil
}

func (s *AnnouncementService) Publish(id uint) (*model.Announcement, error) {
	announcement, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("announcement not found")
	}

	announcement.Status = "published"
	now := time.Now()
	if announcement.PublishTime == nil {
		announcement.PublishTime = &now
	}

	if err := s.repo.Update(announcement); err != nil {
		return nil, err
	}

	return announcement, nil
}

func (s *AnnouncementService) GetPublished() ([]model.Announcement, error) {
	return s.repo.GetPublished()
}
