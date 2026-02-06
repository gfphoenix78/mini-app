package handler

import (
	"mini-app/internal/model"
	"mini-app/internal/service"
	"mini-app/pkg/utils"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	service *service.AdminService
}

func NewAdminHandler() *AdminHandler {
	return &AdminHandler{
		service: service.NewAdminService(),
	}
}

func (h *AdminHandler) Login(c *gin.Context) {
	var req model.AdminLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	resp, err := h.service.Login(&req)
	if err != nil {
		utils.Unauthorized(c, err.Error())
		return
	}

	utils.Success(c, resp)
}

func (h *AdminHandler) Logout(c *gin.Context) {
	utils.Success(c, nil)
}

func (h *AdminHandler) GetProfile(c *gin.Context) {
	adminID := c.GetUint("admin_id")

	admin, err := h.service.GetProfile(adminID)
	if err != nil {
		utils.NotFound(c, "admin not found")
		return
	}

	utils.Success(c, admin)
}
