package service

import (
	"errors"

	"mini-app/internal/model"
	"mini-app/internal/repository"
)

type FriendService struct {
	repo       *repository.FriendRepository
	memberRepo *repository.MemberRepository
}

func NewFriendService() *FriendService {
	return &FriendService{
		repo:       repository.NewFriendRepository(),
		memberRepo: repository.NewMemberRepository(),
	}
}

func (s *FriendService) SendLike(fromID, toID uint) error {
	if fromID == toID {
		return errors.New("cannot like yourself")
	}

	// Check if target member exists
	_, err := s.memberRepo.FindByID(toID)
	if err != nil {
		return errors.New("member not found")
	}

	// Check if already sent
	existing, _ := s.repo.FindExistingRequest(fromID, toID, "like")
	if existing != nil {
		return errors.New("already liked this member")
	}

	// Check if the other person already liked us (mutual like)
	reverse, _ := s.repo.FindExistingRequest(toID, fromID, "like")
	if reverse != nil && reverse.Status == "pending" {
		// Create mutual like friendship
		reverse.Status = "accepted"
		s.repo.UpdateRequest(reverse)

		// Create bidirectional friendship
		s.repo.CreateFriendship(&model.Friendship{
			MemberID: fromID,
			FriendID: toID,
			Type:     "mutual_like",
		})
		s.repo.CreateFriendship(&model.Friendship{
			MemberID: toID,
			FriendID: fromID,
			Type:     "mutual_like",
		})

		return nil
	}

	// Create like request
	request := &model.FriendRequest{
		FromMemberID: fromID,
		ToMemberID:   toID,
		Type:         "like",
		Status:       "pending",
	}

	return s.repo.CreateRequest(request)
}

func (s *FriendService) SendFriendRequest(fromID, toID uint, message string) error {
	if fromID == toID {
		return errors.New("cannot add yourself as friend")
	}

	// Check if target member exists
	_, err := s.memberRepo.FindByID(toID)
	if err != nil {
		return errors.New("member not found")
	}

	// Check if already friends
	if s.repo.AreFriends(fromID, toID) {
		return errors.New("already friends")
	}

	// Check if already sent
	existing, _ := s.repo.FindExistingRequest(fromID, toID, "friend")
	if existing != nil && existing.Status == "pending" {
		return errors.New("friend request already sent")
	}

	request := &model.FriendRequest{
		FromMemberID: fromID,
		ToMemberID:   toID,
		Type:         "friend",
		Message:      message,
		Status:       "pending",
	}

	return s.repo.CreateRequest(request)
}

func (s *FriendService) HandleRequest(memberID, requestID uint, action string) error {
	request, err := s.repo.FindRequestByID(requestID)
	if err != nil {
		return errors.New("request not found")
	}

	if request.ToMemberID != memberID {
		return errors.New("not authorized to handle this request")
	}

	if request.Status != "pending" {
		return errors.New("request already handled")
	}

	if action == "accept" {
		request.Status = "accepted"

		friendshipType := "friend"
		if request.Type == "like" {
			friendshipType = "mutual_like"
		}

		// Create bidirectional friendship
		s.repo.CreateFriendship(&model.Friendship{
			MemberID: request.FromMemberID,
			FriendID: request.ToMemberID,
			Type:     friendshipType,
		})
		s.repo.CreateFriendship(&model.Friendship{
			MemberID: request.ToMemberID,
			FriendID: request.FromMemberID,
			Type:     friendshipType,
		})
	} else {
		request.Status = "rejected"
	}

	return s.repo.UpdateRequest(request)
}

func (s *FriendService) GetReceivedRequests(memberID uint) ([]model.FriendRequest, error) {
	return s.repo.ListReceivedRequests(memberID, "pending")
}

func (s *FriendService) GetFriends(memberID uint) ([]model.Member, error) {
	return s.repo.GetFriends(memberID)
}

func (s *FriendService) RemoveFriend(memberID, friendID uint) error {
	if !s.repo.AreFriends(memberID, friendID) {
		return errors.New("not friends")
	}

	return s.repo.DeleteFriendship(memberID, friendID)
}

func (s *FriendService) ListRequests(req *model.FriendRequestListRequest) (*model.FriendRequestListResponse, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	requests, total, err := s.repo.ListRequests(req)
	if err != nil {
		return nil, err
	}

	return &model.FriendRequestListResponse{
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
		Requests: requests,
	}, nil
}

func (s *FriendService) ListFriendships(req *model.FriendshipListRequest) (*model.FriendshipListResponse, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	friendships, total, err := s.repo.ListFriendships(req)
	if err != nil {
		return nil, err
	}

	return &model.FriendshipListResponse{
		Total:       total,
		Page:        req.Page,
		PageSize:    req.PageSize,
		Friendships: friendships,
	}, nil
}

func (s *FriendService) GetMemberFriends(memberID uint) (*model.MemberFriendListResponse, error) {
	friends, err := s.repo.GetFriends(memberID)
	if err != nil {
		return nil, err
	}

	return &model.MemberFriendListResponse{
		Total:   int64(len(friends)),
		Friends: friends,
	}, nil
}
