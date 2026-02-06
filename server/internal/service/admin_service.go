package service

import (
	"errors"

	"mini-app/internal/model"
	"mini-app/internal/repository"
	"mini-app/pkg/utils"
)

type AdminService struct {
	repo *repository.AdminRepository
}

func NewAdminService() *AdminService {
	return &AdminService{
		repo: repository.NewAdminRepository(),
	}
}

func (s *AdminService) Login(req *model.AdminLoginRequest) (*model.AdminLoginResponse, error) {
	admin, err := s.repo.FindByUsername(req.Username)
	if err != nil {
		return nil, errors.New("invalid username or password")
	}

	if !utils.CheckPassword(req.Password, admin.PasswordHash) {
		return nil, errors.New("invalid username or password")
	}

	token, err := utils.GenerateToken(admin.ID, admin.Username, "admin")
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	return &model.AdminLoginResponse{
		Token: token,
		Admin: *admin,
	}, nil
}

func (s *AdminService) GetProfile(adminID uint) (*model.Admin, error) {
	return s.repo.FindByID(adminID)
}

func (s *AdminService) CreateAdmin(username, password, name string) error {
	hash, err := utils.HashPassword(password)
	if err != nil {
		return err
	}

	admin := &model.Admin{
		Username:     username,
		PasswordHash: hash,
		Name:         name,
		Role:         "admin",
	}

	return s.repo.Create(admin)
}
