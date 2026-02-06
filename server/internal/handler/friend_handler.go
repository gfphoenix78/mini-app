package handler

import (
	"strconv"

	"mini-app/internal/model"
	"mini-app/internal/service"
	"mini-app/pkg/utils"

	"github.com/gin-gonic/gin"
)

type FriendHandler struct {
	service *service.FriendService
}

func NewFriendHandler() *FriendHandler {
	return &FriendHandler{
		service: service.NewFriendService(),
	}
}

// Admin endpoints
func (h *FriendHandler) ListRequests(c *gin.Context) {
	var req model.FriendRequestListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		utils.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	resp, err := h.service.ListRequests(&req)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, resp)
}

func (h *FriendHandler) ListFriendships(c *gin.Context) {
	var req model.FriendshipListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		utils.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	resp, err := h.service.ListFriendships(&req)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, resp)
}

func (h *FriendHandler) GetMemberFriends(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "invalid member id")
		return
	}

	resp, err := h.service.GetMemberFriends(uint(id))
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, resp)
}

// Member endpoints
func (h *FriendHandler) SendLike(c *gin.Context) {
	memberID := c.GetUint("member_id")
	toID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "invalid member id")
		return
	}

	if err := h.service.SendLike(memberID, uint(toID)); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "liked successfully", nil)
}

func (h *FriendHandler) SendFriendRequest(c *gin.Context) {
	memberID := c.GetUint("member_id")
	toID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "invalid member id")
		return
	}

	var req model.SendFriendRequestRequest
	c.ShouldBindJSON(&req)

	if err := h.service.SendFriendRequest(memberID, uint(toID), req.Message); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "friend request sent", nil)
}

func (h *FriendHandler) GetReceivedRequests(c *gin.Context) {
	memberID := c.GetUint("member_id")

	requests, err := h.service.GetReceivedRequests(memberID)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, requests)
}

func (h *FriendHandler) HandleRequest(c *gin.Context) {
	memberID := c.GetUint("member_id")
	requestID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "invalid request id")
		return
	}

	var req model.HandleFriendRequestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	if err := h.service.HandleRequest(memberID, uint(requestID), req.Action); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "request "+req.Action+"ed", nil)
}

func (h *FriendHandler) GetFriends(c *gin.Context) {
	memberID := c.GetUint("member_id")

	friends, err := h.service.GetFriends(memberID)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, friends)
}

func (h *FriendHandler) RemoveFriend(c *gin.Context) {
	memberID := c.GetUint("member_id")
	friendID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "invalid friend id")
		return
	}

	if err := h.service.RemoveFriend(memberID, uint(friendID)); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "friend removed", nil)
}
