package repository

import (
	"mini-app/internal/model"
	"mini-app/pkg/database"

	"gorm.io/gorm"
)

type AnnouncementRepository struct {
	db *gorm.DB
}

func NewAnnouncementRepository() *AnnouncementRepository {
	return &AnnouncementRepository{db: database.GetDB()}
}

func (r *AnnouncementRepository) Create(announcement *model.Announcement) error {
	return r.db.Create(announcement).Error
}

func (r *AnnouncementRepository) FindByID(id uint) (*model.Announcement, error) {
	var announcement model.Announcement
	err := r.db.Preload("Creator").First(&announcement, id).Error
	if err != nil {
		return nil, err
	}
	return &announcement, nil
}

func (r *AnnouncementRepository) Update(announcement *model.Announcement) error {
	return r.db.Save(announcement).Error
}

func (r *AnnouncementRepository) Delete(id uint) error {
	return r.db.Delete(&model.Announcement{}, id).Error
}

func (r *AnnouncementRepository) List(req *model.AnnouncementListRequest) ([]model.Announcement, int64, error) {
	var announcements []model.Announcement
	var total int64

	query := r.db.Model(&model.Announcement{})

	if req.Type != "" {
		query = query.Where("type = ?", req.Type)
	}

	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (req.Page - 1) * req.PageSize
	err = query.Preload("Creator").Order("created_at DESC").Offset(offset).Limit(req.PageSize).Find(&announcements).Error
	if err != nil {
		return nil, 0, err
	}

	return announcements, total, nil
}

func (r *AnnouncementRepository) GetPublished() ([]model.Announcement, error) {
	var announcements []model.Announcement
	err := r.db.Where("status = ?", "published").
		Where("publish_time IS NULL OR publish_time <= NOW()").
		Where("expire_time IS NULL OR expire_time > NOW()").
		Order("publish_time DESC").
		Find(&announcements).Error
	return announcements, err
}
