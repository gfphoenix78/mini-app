package handler

import (
	"strconv"

	"mini-app/internal/model"
	"mini-app/internal/service"
	"mini-app/pkg/utils"

	"github.com/gin-gonic/gin"
)

type MessageHandler struct {
	service *service.MessageService
}

func NewMessageHandler() *MessageHandler {
	return &MessageHandler{
		service: service.NewMessageService(),
	}
}

// Admin endpoints
func (h *MessageHandler) List(c *gin.Context) {
	var req model.MessageListRequest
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

func (h *MessageHandler) GetStats(c *gin.Context) {
	stats, err := h.service.GetStats()
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, stats)
}

// Member endpoints
func (h *MessageHandler) GetConversations(c *gin.Context) {
	memberID := c.GetUint("member_id")

	resp, err := h.service.GetConversations(memberID)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, resp)
}

func (h *MessageHandler) GetMessages(c *gin.Context) {
	memberID := c.GetUint("member_id")
	friendID, err := strconv.ParseUint(c.Param("friend_id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "invalid friend id")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	messages, err := h.service.GetConversation(memberID, uint(friendID), page, pageSize)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, messages)
}

func (h *MessageHandler) SendMessage(c *gin.Context) {
	memberID := c.GetUint("member_id")
	friendID, err := strconv.ParseUint(c.Param("friend_id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "invalid friend id")
		return
	}

	var req model.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	message, err := h.service.SendMessage(memberID, uint(friendID), req.Content, req.Type)
	if err != nil {
		utils.Error(c, 400, err.Error())
		return
	}

	utils.Success(c, message)
}

func (h *MessageHandler) MarkAsRead(c *gin.Context) {
	memberID := c.GetUint("member_id")
	friendID, err := strconv.ParseUint(c.Param("friend_id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "invalid friend id")
		return
	}

	if err := h.service.MarkAsRead(memberID, uint(friendID)); err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, nil)
}
