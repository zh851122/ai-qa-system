package repository

import (
	"ai-qa-system/internal/model"
	"ai-qa-system/internal/utils"
)

type DocumentRepository struct{}

func NewDocumentRepository() *DocumentRepository {
	return &DocumentRepository{}
}

func (r *DocumentRepository) Create(doc *model.Document) error {
	db := utils.GetDB()
	return db.Create(doc).Error
}

func (r *DocumentRepository) GetByID(id uint) (*model.Document, error) {
	db := utils.GetDB()
	var doc model.Document
	err := db.First(&doc, id).Error
	return &doc, err
}

func (r *DocumentRepository) GetAll() ([]model.Document, error) {
	db := utils.GetDB()
	var docs []model.Document
	err := db.Order("created_at DESC").Find(&docs).Error
	return docs, err
}

func (r *DocumentRepository) Update(doc *model.Document) error {
	db := utils.GetDB()
	return db.Save(doc).Error
}

func (r *DocumentRepository) Delete(id uint) error {
	db := utils.GetDB()
	return db.Delete(&model.Document{}, id).Error
}