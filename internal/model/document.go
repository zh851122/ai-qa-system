package model

import (
	"time"
)

type Document struct {
	ID          uint      `gorm:"primary_key" json:"id"`
	Title       string    `gorm:"size:255;not null" json:"title"`
	Content     string    `gorm:"type:text;not null" json:"content"`
	ContentType string    `gorm:"size:50;not null" json:"content_type"` // text, pdf, doc, etc.
	VectorID    string    `gorm:"size:100" json:"vector_id"`            // 向量数据库中的ID
	Status      string    `gorm:"size:20;default:'pending'" json:"status"` // pending, processing, completed, failed
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type QuestionAnswer struct {
	ID         uint      `gorm:"primary_key" json:"id"`
	Question   string    `gorm:"type:text;not null" json:"question"`
	Answer     string    `gorm:"type:text;not null" json:"answer"`
	DocumentID uint      `json:"document_id"`
	SessionID  string    `gorm:"size:100" json:"session_id"`
	CreatedAt  time.Time `json:"created_at"`
}

type DocumentChunk struct {
	ID         uint      `gorm:"primary_key" json:"id"`
	DocumentID uint      `json:"document_id"`
	Content    string    `gorm:"type:text;not null" json:"content"`
	ChunkIndex int       `json:"chunk_index"`
	Vector     []float32 `gorm:"-" json:"-"` // 向量数据，不存储到MySQL
	CreatedAt  time.Time `json:"created_at"`
}