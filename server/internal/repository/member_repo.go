package repository

import (
	"time"

	"mini-app/internal/model"
	"mini-app/pkg/database"

	"gorm.io/gorm"
)

type MemberRepository struct {
	db *gorm.DB
}

func NewMemberRepository() *MemberRepository {
	return &MemberRepository{db: database.GetDB()}
}

func (r *MemberRepository) Create(member *model.Member) error {
	return r.db.Create(member).Error
}

func (r *MemberRepository) FindByID(id uint) (*model.Member, error) {
	var member model.Member
	err := r.db.First(&member, id).Error
	if err != nil {
		return nil, err
	}
	return &member, nil
}

func (r *MemberRepository) FindByPhone(phone string) (*model.Member, error) {
	var member model.Member
	err := r.db.Where("phone = ?", phone).First(&member).Error
	if err != nil {
		return nil, err
	}
	return &member, nil
}

func (r *MemberRepository) FindByMemberNo(memberNo string) (*model.Member, error) {
	var member model.Member
	err := r.db.Where("member_no = ?", memberNo).First(&member).Error
	if err != nil {
		return nil, err
	}
	return &member, nil
}

func (r *MemberRepository) Update(member *model.Member) error {
	return r.db.Save(member).Error
}

func (r *MemberRepository) Delete(id uint) error {
	return r.db.Delete(&model.Member{}, id).Error
}

func (r *MemberRepository) List(req *model.MemberListRequest) ([]model.Member, int64, error) {
	var members []model.Member
	var total int64

	query := r.db.Model(&model.Member{})

	if req.Search != "" {
		search := "%" + req.Search + "%"
		query = query.Where("name LIKE ? OR phone LIKE ? OR member_no LIKE ?", search, search, search)
	}

	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}

	if req.Gender != "" {
		query = query.Where("gender = ?", req.Gender)
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (req.Page - 1) * req.PageSize
	err = query.Order("created_at DESC").Offset(offset).Limit(req.PageSize).Find(&members).Error
	if err != nil {
		return nil, 0, err
	}

	return members, total, nil
}

func (r *MemberRepository) GetStats() (*model.MemberStats, error) {
	var stats model.MemberStats

	r.db.Model(&model.Member{}).Count(&stats.Total)
	r.db.Model(&model.Member{}).Where("status = ?", "active").Count(&stats.Active)
	r.db.Model(&model.Member{}).Where("status = ?", "inactive").Count(&stats.Inactive)
	r.db.Model(&model.Member{}).Where("status = ?", "cancelled").Count(&stats.Cancelled)
	r.db.Model(&model.Member{}).Where("gender = ?", "male").Count(&stats.MaleCount)
	r.db.Model(&model.Member{}).Where("gender = ?", "female").Count(&stats.FemaleCount)

	today := time.Now().Truncate(24 * time.Hour)
	r.db.Model(&model.Member{}).Where("created_at >= ?", today).Count(&stats.NewToday)

	weekStart := today.AddDate(0, 0, -int(today.Weekday()))
	r.db.Model(&model.Member{}).Where("created_at >= ?", weekStart).Count(&stats.NewThisWeek)

	return &stats, nil
}

func (r *MemberRepository) GetRecommendations(memberID uint, excludeIDs []uint, limit int) ([]model.Member, error) {
	var members []model.Member

	query := r.db.Model(&model.Member{}).
		Where("id != ?", memberID).
		Where("status = ?", "active")

	if len(excludeIDs) > 0 {
		query = query.Where("id NOT IN ?", excludeIDs)
	}

	err := query.Order("last_active_at DESC NULLS LAST, RANDOM()").
		Limit(limit).
		Find(&members).Error

	return members, err
}

func (r *MemberRepository) UpdateLastActive(id uint) error {
	now := time.Now()
	return r.db.Model(&model.Member{}).Where("id = ?", id).Update("last_active_at", now).Error
}
