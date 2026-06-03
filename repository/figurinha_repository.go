package repository

import (
	"figurinhas-api/domain"

	"gorm.io/gorm"
)

type FigurinhaRepository interface {
	Create(f *domain.Figurinha) error
	FindAll(tipo, posicao string) ([]domain.Figurinha, error)
	FindByID(id uint) (*domain.Figurinha, error)
	Update(f *domain.Figurinha) error
	Delete(id uint) error
}

type figurinhaRepositoryImpl struct {
	db *gorm.DB
}

func NewFigurinhaRepository(db *gorm.DB) FigurinhaRepository {
	return &figurinhaRepositoryImpl{db: db}
}

func (r *figurinhaRepositoryImpl) Create(f *domain.Figurinha) error {
	return r.db.Create(f).Error
}

func (r *figurinhaRepositoryImpl) FindAll(tipo, posicao string) ([]domain.Figurinha, error) {
	var figs []domain.Figurinha
	query := r.db.Model(&domain.Figurinha{})
	if tipo != "" {
		query = query.Where("tipo = ?", tipo)
	}
	if posicao != "" {
		query = query.Where("posicao = ?", posicao)
	}
	err := query.Order("created_at desc").Find(&figs).Error
	return figs, err
}

func (r *figurinhaRepositoryImpl) FindByID(id uint) (*domain.Figurinha, error) {
	var f domain.Figurinha
	if err := r.db.First(&f, id).Error; err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *figurinhaRepositoryImpl) Update(f *domain.Figurinha) error {
	return r.db.Save(f).Error
}

func (r *figurinhaRepositoryImpl) Delete(id uint) error {
	return r.db.Delete(&domain.Figurinha{}, id).Error
}
