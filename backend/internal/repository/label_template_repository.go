package repository

import (
	"context"
	"wms/internal/model"
	"wms/internal/pkg/database"
)

type LabelTemplateRepository struct{}

func NewLabelTemplateRepository() *LabelTemplateRepository {
	return &LabelTemplateRepository{}
}

func (r *LabelTemplateRepository) List(ctx context.Context) ([]model.LabelTemplate, error) {
	var templates []model.LabelTemplate
	err := database.DB.WithContext(ctx).
		Where("deleted_at IS NULL").
		Order("is_default DESC, created_at DESC").
		Find(&templates).Error
	return templates, err
}

func (r *LabelTemplateRepository) GetByID(ctx context.Context, id uint64) (*model.LabelTemplate, error) {
	var template model.LabelTemplate
	err := database.DB.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&template).Error
	return &template, err
}

func (r *LabelTemplateRepository) GetByCode(ctx context.Context, code string) (*model.LabelTemplate, error) {
	var template model.LabelTemplate
	err := database.DB.WithContext(ctx).
		Where("code = ? AND deleted_at IS NULL", code).
		First(&template).Error
	return &template, err
}

func (r *LabelTemplateRepository) GetDefault(ctx context.Context) (*model.LabelTemplate, error) {
	var template model.LabelTemplate
	err := database.DB.WithContext(ctx).
		Where("is_default = 1 AND status = 1 AND deleted_at IS NULL").
		First(&template).Error
	return &template, err
}

func (r *LabelTemplateRepository) Create(ctx context.Context, template *model.LabelTemplate) error {
	return database.DB.WithContext(ctx).Create(template).Error
}

func (r *LabelTemplateRepository) Update(ctx context.Context, template *model.LabelTemplate) error {
	return database.DB.WithContext(ctx).Save(template).Error
}

func (r *LabelTemplateRepository) Delete(ctx context.Context, id uint64) error {
	return database.DB.WithContext(ctx).
		Model(&model.LabelTemplate{}).
		Where("id = ?", id).
		Update("deleted_at", database.DB.NowFunc()).Error
}

func (r *LabelTemplateRepository) ExistsByCode(ctx context.Context, code string, excludeID uint64) (bool, error) {
	var count int64
	query := database.DB.WithContext(ctx).
		Model(&model.LabelTemplate{}).
		Where("code = ? AND deleted_at IS NULL", code)
	if excludeID > 0 {
		query = query.Where("id != ?", excludeID)
	}
	err := query.Count(&count).Error
	return count > 0, err
}
