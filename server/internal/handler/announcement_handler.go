package handler

import (
	"strconv"

	"mini-app/internal/model"
	"mini-app/internal/service"
	"mini-app/pkg/utils"

	"github.com/gin-gonic/gin"
)

type AnnouncementHandler struct {
	service *service.AnnouncementService
}

func NewAnnouncementHandler() *AnnouncementHandler {
	return &AnnouncementHandler{
		service: service.NewAnnouncementService(),
	}
}

func (h *AnnouncementHandler) List(c *gin.Context) {
	var req model.AnnouncementListRequest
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

func (h *AnnouncementHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "invalid announcement id")
		return
	}

	announcement, err := h.service.GetByID(uint(id))
	if err != nil {
		utils.NotFound(c, "announcement not found")
		return
	}

	utils.Success(c, announcement)
}

func (h *AnnouncementHandler) Create(c *gin.Context) {
	adminID := c.GetUint("admin_id")

	var req model.CreateAnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	announcement, err := h.service.Create(adminID, &req)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, announcement)
}

func (h *AnnouncementHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "invalid announcement id")
		return
	}

	var req model.UpdateAnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	announcement, err := h.service.Update(uint(id), &req)
	if err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.Success(c, announcement)
}

func (h *AnnouncementHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "invalid announcement id")
		return
	}

	if err := h.service.Delete(uint(id)); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.Success(c, nil)
}

func (h *AnnouncementHandler) Publish(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "invalid announcement id")
		return
	}

	announcement, err := h.service.Publish(uint(id))
	if err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.Success(c, announcement)
}

// Member endpoint
func (h *AnnouncementHandler) GetPublished(c *gin.Context) {
	announcements, err := h.service.GetPublished()
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, announcements)
}
