package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"ai-qa-system/internal/service"
)

type Handler struct {
	qaService *service.QAService
}

func NewHandler(qaService *service.QAService) *Handler {
	return &Handler{
		qaService: qaService,
	}
}

// QuestionRequest 问答请求结构体
type QuestionRequest struct {
	Question string `json:"question" binding:"required"`
	SessionID string `json:"session_id,omitempty"`
}

// QuestionResponse 问答响应结构体
type QuestionResponse struct {
	Answer   string `json:"answer"`
	SessionID string `json:"session_id,omitempty"`
}

// DocumentRequest 文档上传请求结构体
type DocumentRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
	ContentType string `json:"content_type" binding:"required"`
}

// DocumentResponse 文档上传响应结构体
type DocumentResponse struct {
	ID      uint   `json:"id"`
	Message string `json:"message"`
}

// AskQuestion 处理问答请求
func (h *Handler) AskQuestion(c *gin.Context) {
	var req QuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	answer, sessionID, err := h.qaService.AnswerQuestion(req.Question, req.SessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, QuestionResponse{
		Answer:    answer,
		SessionID: sessionID,
	})
}

// UploadDocument 处理文档上传
func (h *Handler) UploadDocument(c *gin.Context) {
	var req DocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	docID, err := h.qaService.ProcessDocument(req.Title, req.Content, req.ContentType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, DocumentResponse{
		ID:      docID,
		Message: "Document uploaded successfully",
	})
}

// GetDocuments 获取文档列表
func (h *Handler) GetDocuments(c *gin.Context) {
	documents, err := h.qaService.GetDocuments()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, documents)
}

// HealthCheck 健康检查接口
func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"version": "1.0.0",
	})
}