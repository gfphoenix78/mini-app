package service

import (
	"errors"

	"mini-app/internal/model"
	"mini-app/internal/repository"
	"mini-app/pkg/utils"
)

type MemberService struct {
	repo       *repository.MemberRepository
	friendRepo *repository.FriendRepository
}

func NewMemberService() *MemberService {
	return &MemberService{
		repo:       repository.NewMemberRepository(),
		friendRepo: repository.NewFriendRepository(),
	}
}

func (s *MemberService) Create(req *model.CreateMemberRequest) (*model.Member, error) {
	// Check if phone already exists
	existing, _ := s.repo.FindByPhone(req.Phone)
	if existing != nil {
		return nil, errors.New("phone number already registered")
	}

	member := &model.Member{
		MemberNo: utils.GenerateMemberNo(),
		Name:     req.Name,
		Phone:    req.Phone,
		Email:    req.Email,
		Avatar:   req.Avatar,
		Gender:   req.Gender,
		Birthday: req.Birthday,
		Bio:      req.Bio,
		Address:  req.Address,
		Status:   "active",
		Remark:   req.Remark,
	}

	if err := s.repo.Create(member); err != nil {
		return nil, err
	}

	return member, nil
}

func (s *MemberService) GetByID(id uint) (*model.Member, error) {
	return s.repo.FindByID(id)
}

func (s *MemberService) GetByPhone(phone string) (*model.Member, error) {
	return s.repo.FindByPhone(phone)
}

func (s *MemberService) Update(id uint, req *model.UpdateMemberRequest) (*model.Member, error) {
	member, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("member not found")
	}

	if req.Name != "" {
		member.Name = req.Name
	}
	if req.Phone != "" {
		// Check if new phone is already used by another member
		existing, _ := s.repo.FindByPhone(req.Phone)
		if existing != nil && existing.ID != id {
			return nil, errors.New("phone number already used by another member")
		}
		member.Phone = req.Phone
	}
	if req.Email != "" {
		member.Email = req.Email
	}
	if req.Avatar != "" {
		member.Avatar = req.Avatar
	}
	if req.Gender != "" {
		member.Gender = req.Gender
	}
	if req.Birthday != nil {
		member.Birthday = req.Birthday
	}
	if req.Bio != "" {
		member.Bio = req.Bio
	}
	if req.Address != "" {
		member.Address = req.Address
	}
	if req.Status != "" {
		member.Status = req.Status
	}
	if req.Remark != "" {
		member.Remark = req.Remark
	}

	if err := s.repo.Update(member); err != nil {
		return nil, err
	}

	return member, nil
}

func (s *MemberService) Delete(id uint) error {
	member, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("member not found")
	}

	member.Status = "cancelled"
	return s.repo.Update(member)
}

func (s *MemberService) List(req *model.MemberListRequest) (*model.MemberListResponse, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	members, total, err := s.repo.List(req)
	if err != nil {
		return nil, err
	}

	return &model.MemberListResponse{
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
		Members:  members,
	}, nil
}

func (s *MemberService) GetStats() (*model.MemberStats, error) {
	return s.repo.GetStats()
}

func (s *MemberService) Login(phone string) (*model.MemberLoginResponse, error) {
	member, err := s.repo.FindByPhone(phone)
	if err != nil {
		return nil, errors.New("member not found")
	}

	if member.Status != "active" {
		return nil, errors.New("member account is not active")
	}

	token, err := utils.GenerateToken(member.ID, member.Phone, "member")
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	s.repo.UpdateLastActive(member.ID)

	return &model.MemberLoginResponse{
		Token:  token,
		Member: *member,
	}, nil
}

func (s *MemberService) UpdateProfile(id uint, req *model.UpdateProfileRequest) (*model.Member, error) {
	member, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("member not found")
	}

	if req.Name != "" {
		member.Name = req.Name
	}
	if req.Email != "" {
		member.Email = req.Email
	}
	if req.Avatar != "" {
		member.Avatar = req.Avatar
	}
	if req.Gender != "" {
		member.Gender = req.Gender
	}
	if req.Birthday != nil {
		member.Birthday = req.Birthday
	}
	if req.Bio != "" {
		member.Bio = req.Bio
	}
	if req.Address != "" {
		member.Address = req.Address
	}

	if err := s.repo.Update(member); err != nil {
		return nil, err
	}

	return member, nil
}

func (s *MemberService) GetRecommendations(memberID uint, limit int) ([]model.Member, error) {
	if limit <= 0 {
		limit = 10
	}

	// Get friend IDs to exclude
	friendIDs, _ := s.friendRepo.GetFriendIDs(memberID)

	// Get pending request target IDs to exclude
	pendingIDs, _ := s.friendRepo.GetSentRequestTargetIDs(memberID)

	excludeIDs := append(friendIDs, pendingIDs...)

	return s.repo.GetRecommendations(memberID, excludeIDs, limit)
}

func (s *MemberService) UpdateLastActive(id uint) error {
	return s.repo.UpdateLastActive(id)
}
