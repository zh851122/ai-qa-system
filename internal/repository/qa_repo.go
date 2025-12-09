package repository

import (
	"ai-qa-system/internal/model"
	"ai-qa-system/internal/utils"
)

type QARepository struct{}

func NewQARepository() *QARepository {
	return &QARepository{}
}

func (r *QARepository) Create(qa *model.QuestionAnswer) error {
	db := utils.GetDB()
	return db.Create(qa).Error
}

func (r *QARepository) GetBySessionID(sessionID string) ([]model.QuestionAnswer, error) {
	db := utils.GetDB()
	var qas []model.QuestionAnswer
	err := db.Where("session_id = ?", sessionID).Order("created_at ASC").Find(&qas).Error
	return qas, err
}

func (r *QARepository) GetByDocumentID(documentID uint) ([]model.QuestionAnswer, error) {
	db := utils.GetDB()
	var qas []model.QuestionAnswer
	err := db.Where("document_id = ?", documentID).Order("created_at DESC").Find(&qas).Error
	return qas, err
}

func (r *QARepository) GetAll() ([]model.QuestionAnswer, error) {
	db := utils.GetDB()
	var qas []model.QuestionAnswer
	err := db.Order("created_at DESC").Find(&qas).Error
	return qas, err
}

func (r *QARepository) DeleteBySessionID(sessionID string) error {
	db := utils.GetDB()
	return db.Where("session_id = ?", sessionID).Delete(&model.QuestionAnswer{}).Error
}