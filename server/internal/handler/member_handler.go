package handler

import (
	"strconv"

	"mini-app/internal/model"
	"mini-app/internal/service"
	"mini-app/pkg/utils"

	"github.com/gin-gonic/gin"
)

type MemberHandler struct {
	service *service.MemberService
}

func NewMemberHandler() *MemberHandler {
	return &MemberHandler{
		service: service.NewMemberService(),
	}
}

// Admin endpoints
func (h *MemberHandler) List(c *gin.Context) {
	var req model.MemberListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		utils.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	resp, err := h.service.List(&req)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, resp)
}

func (h *MemberHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "invalid member id")
		return
	}

	member, err := h.service.GetByID(uint(id))
	if err != nil {
		utils.NotFound(c, "member not found")
		return
	}

	utils.Success(c, member)
}

func (h *MemberHandler) Create(c *gin.Context) {
	var req model.CreateMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	member, err := h.service.Create(&req)
	if err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.Success(c, member)
}

func (h *MemberHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "invalid member id")
		return
	}

	var req model.UpdateMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	member, err := h.service.Update(uint(id), &req)
	if err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.Success(c, member)
}

func (h *MemberHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "invalid member id")
		return
	}

	if err := h.service.Delete(uint(id)); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.Success(c, nil)
}

func (h *MemberHandler) GetStats(c *gin.Context) {
	stats, err := h.service.GetStats()
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, stats)
}

// Member endpoints
func (h *MemberHandler) Login(c *gin.Context) {
	var req model.MemberLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	// Simple verification: in production, implement SMS verification
	if req.Code != "123456" {
		utils.Unauthorized(c, "invalid verification code")
		return
	}

	resp, err := h.service.Login(req.Phone)
	if err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.Success(c, resp)
}

func (h *MemberHandler) GetProfile(c *gin.Context) {
	memberID := c.GetUint("member_id")

	member, err := h.service.GetByID(memberID)
	if err != nil {
		utils.NotFound(c, "member not found")
		return
	}

	utils.Success(c, member)
}

func (h *MemberHandler) UpdateProfile(c *gin.Context) {
	memberID := c.GetUint("member_id")

	var req model.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	member, err := h.service.UpdateProfile(memberID, &req)
	if err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.Success(c, member)
}

func (h *MemberHandler) GetRecommendations(c *gin.Context) {
	memberID := c.GetUint("member_id")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	members, err := h.service.GetRecommendations(memberID, limit)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, members)
}
