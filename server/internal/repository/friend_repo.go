package repository

import (
	"mini-app/internal/model"
	"mini-app/pkg/database"

	"gorm.io/gorm"
)

type FriendRepository struct {
	db *gorm.DB
}

func NewFriendRepository() *FriendRepository {
	return &FriendRepository{db: database.GetDB()}
}

// Friend Request methods
func (r *FriendRepository) CreateRequest(request *model.FriendRequest) error {
	return r.db.Create(request).Error
}

func (r *FriendRepository) FindRequestByID(id uint) (*model.FriendRequest, error) {
	var request model.FriendRequest
	err := r.db.Preload("FromMember").Preload("ToMember").First(&request, id).Error
	if err != nil {
		return nil, err
	}
	return &request, nil
}

func (r *FriendRepository) FindExistingRequest(fromID, toID uint, reqType string) (*model.FriendRequest, error) {
	var request model.FriendRequest
	err := r.db.Where("from_member_id = ? AND to_member_id = ? AND type = ?", fromID, toID, reqType).
		First(&request).Error
	if err != nil {
		return nil, err
	}
	return &request, nil
}

func (r *FriendRepository) UpdateRequest(request *model.FriendRequest) error {
	return r.db.Save(request).Error
}

func (r *FriendRepository) ListRequests(req *model.FriendRequestListRequest) ([]model.FriendRequest, int64, error) {
	var requests []model.FriendRequest
	var total int64

	query := r.db.Model(&model.FriendRequest{})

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
	err = query.Preload("FromMember").Preload("ToMember").
		Order("created_at DESC").
		Offset(offset).Limit(req.PageSize).
		Find(&requests).Error
	if err != nil {
		return nil, 0, err
	}

	return requests, total, nil
}

func (r *FriendRepository) ListReceivedRequests(memberID uint, status string) ([]model.FriendRequest, error) {
	var requests []model.FriendRequest
	query := r.db.Where("to_member_id = ?", memberID)
	if status != "" {
		query = query.Where("status = ?", status)
	}
	err := query.Preload("FromMember").Order("created_at DESC").Find(&requests).Error
	return requests, err
}

func (r *FriendRepository) ListSentRequests(memberID uint) ([]model.FriendRequest, error) {
	var requests []model.FriendRequest
	err := r.db.Where("from_member_id = ?", memberID).
		Preload("ToMember").Order("created_at DESC").Find(&requests).Error
	return requests, err
}

// Friendship methods
func (r *FriendRepository) CreateFriendship(friendship *model.Friendship) error {
	return r.db.Create(friendship).Error
}

func (r *FriendRepository) FindFriendship(memberID, friendID uint) (*model.Friendship, error) {
	var friendship model.Friendship
	err := r.db.Where("member_id = ? AND friend_id = ?", memberID, friendID).First(&friendship).Error
	if err != nil {
		return nil, err
	}
	return &friendship, nil
}

func (r *FriendRepository) DeleteFriendship(memberID, friendID uint) error {
	return r.db.Where("(member_id = ? AND friend_id = ?) OR (member_id = ? AND friend_id = ?)",
		memberID, friendID, friendID, memberID).Delete(&model.Friendship{}).Error
}

func (r *FriendRepository) ListFriendships(req *model.FriendshipListRequest) ([]model.Friendship, int64, error) {
	var friendships []model.Friendship
	var total int64

	query := r.db.Model(&model.Friendship{})

	if req.Type != "" {
		query = query.Where("type = ?", req.Type)
	}

	if req.MemberID != 0 {
		query = query.Where("member_id = ?", req.MemberID)
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (req.Page - 1) * req.PageSize
	err = query.Preload("Member").Preload("Friend").
		Order("created_at DESC").
		Offset(offset).Limit(req.PageSize).
		Find(&friendships).Error
	if err != nil {
		return nil, 0, err
	}

	return friendships, total, nil
}

func (r *FriendRepository) GetFriends(memberID uint) ([]model.Member, error) {
	var members []model.Member
	err := r.db.Table("members").
		Joins("JOIN friendships ON friendships.friend_id = members.id").
		Where("friendships.member_id = ?", memberID).
		Find(&members).Error
	return members, err
}

func (r *FriendRepository) GetFriendIDs(memberID uint) ([]uint, error) {
	var ids []uint
	err := r.db.Model(&model.Friendship{}).
		Where("member_id = ?", memberID).
		Pluck("friend_id", &ids).Error
	return ids, err
}

func (r *FriendRepository) GetSentRequestTargetIDs(memberID uint) ([]uint, error) {
	var ids []uint
	err := r.db.Model(&model.FriendRequest{}).
		Where("from_member_id = ? AND status = ?", memberID, "pending").
		Pluck("to_member_id", &ids).Error
	return ids, err
}

func (r *FriendRepository) AreFriends(memberID, friendID uint) bool {
	var count int64
	r.db.Model(&model.Friendship{}).
		Where("member_id = ? AND friend_id = ?", memberID, friendID).
		Count(&count)
	return count > 0
}
