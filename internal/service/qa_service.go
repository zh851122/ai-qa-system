package service

import (
	"ai-qa-system/internal/model"
	"ai-qa-system/internal/repository"
	"ai-qa-system/pkg/ai"
	"ai-qa-system/pkg/vector"
	"fmt"
	"log"
	"strings"
	"time"
)

type QAService struct {
	docRepo     *repository.DocumentRepository
	qaRepo      *repository.QARepository
	aiClient    *ai.Client
	vectorStore *vector.Store
}

func NewQAService(docRepo *repository.DocumentRepository, qaRepo *repository.QARepository, aiClient *ai.Client, vectorStore *vector.Store) *QAService {
	return &QAService{
		docRepo:     docRepo,
		qaRepo:      qaRepo,
		aiClient:    aiClient,
		vectorStore: vectorStore,
	}
}

// AnswerQuestion 处理问答请求
func (s *QAService) AnswerQuestion(question, sessionID string) (string, string, error) {
	if sessionID == "" {
		sessionID = generateSessionID()
	}

	// 1. 从向量数据库检索相关文档
	relevantDocs, err := s.vectorStore.Search(question, 5) // 检索前5个相关文档
	if err != nil {
		return "", "", fmt.Errorf("failed to search documents: %v", err)
	}

	// 2. 构建上下文
	context := buildContext(relevantDocs)

	// 3. 调用AI模型生成答案
	answer, err := s.aiClient.GenerateAnswer(question, context)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate answer: %v", err)
	}

	// 4. 保存问答记录
	qaRecord := &model.QuestionAnswer{
		Question:   question,
		Answer:     answer,
		SessionID:  sessionID,
		CreatedAt:  time.Now(),
	}
	if err := s.qaRepo.Create(qaRecord); err != nil {
		log.Printf("Failed to save QA record: %v", err)
	}

	return answer, sessionID, nil
}

// ProcessDocument 处理文档上传
func (s *QAService) ProcessDocument(title, content, contentType string) (uint, error) {
	// 1. 创建文档记录
	doc := &model.Document{
		Title:       title,
		Content:     content,
		ContentType: contentType,
		Status:      "processing",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.docRepo.Create(doc); err != nil {
		return 0, fmt.Errorf("failed to create document: %v", err)
	}

	// 2. 异步处理文档（这里简化处理，实际应该使用消息队列）
	go s.processDocumentAsync(doc)

	return doc.ID, nil
}

// processDocumentAsync 异步处理文档
func (s *QAService) processDocumentAsync(doc *model.Document) {
	// 1. 分割文档为chunk
	chunks := splitDocument(doc.Content, 1000) // 每1000字符一个chunk

	// 2. 为每个chunk生成向量并存储
	for i, chunk := range chunks {
		// 生成向量
		embedding, err := s.aiClient.GenerateEmbedding(chunk)
		if err != nil {
			log.Printf("Failed to generate embedding for chunk %d: %v", i, err)
			continue
		}

		// 存储到向量数据库
		vectorID, err := s.vectorStore.Store(doc.ID, chunk, embedding, i)
		_ = vectorID // 避免未使用变量错误
		if err != nil {
			log.Printf("Failed to store vector for chunk %d: %v", i, err)
			continue
		}

		// 保存chunk记录
		docChunk := &model.DocumentChunk{
			DocumentID: doc.ID,
			Content:    chunk,
			ChunkIndex: i,
			CreatedAt:  time.Now(),
		}
		// 这里可以保存chunk记录到数据库
		_ = docChunk
	}

	// 3. 更新文档状态
	doc.Status = "completed"
	doc.UpdatedAt = time.Now()
	if err := s.docRepo.Update(doc); err != nil {
		log.Printf("Failed to update document status: %v", err)
	}
}

// GetDocuments 获取文档列表
func (s *QAService) GetDocuments() ([]model.Document, error) {
	return s.docRepo.GetAll()
}

// buildContext 构建上下文
func buildContext(docs []string) string {
	if len(docs) == 0 {
		return ""
	}

	var contextBuilder strings.Builder
	contextBuilder.WriteString("参考文档：\n")
	for i, doc := range docs {
		contextBuilder.WriteString(fmt.Sprintf("%d. %s\n", i+1, doc))
	}
	return contextBuilder.String()
}

// splitDocument 分割文档
func splitDocument(content string, chunkSize int) []string {
	var chunks []string
	runes := []rune(content)

	for i := 0; i < len(runes); i += chunkSize {
		end := i + chunkSize
		if end > len(runes) {
			end = len(runes)
		}
		chunks = append(chunks, string(runes[i:end]))
	}

	return chunks
}

// generateSessionID 生成会话ID
func generateSessionID() string {
	return fmt.Sprintf("session_%d", time.Now().UnixNano())
}