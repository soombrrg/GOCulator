package calculationService

import (
	"context"

	"gorm.io/gorm"
)

type CalculationRepository interface {
	Create(calc Calculation) error
	GetAll() ([]Calculation, error)
	GetByID(id string) (Calculation, error)
	Update(calc Calculation) error
	Delete(id string) error
}

type calcRepository struct {
	db *gorm.DB
}

func NewCalculationRepository(db *gorm.DB) CalculationRepository {
	return &calcRepository{db: db}
}

func (s *calcRepository) Create(calc Calculation) error {
	return gorm.G[Calculation](s.db).Create(context.Background(), &calc)
}

func (s *calcRepository) GetAll() ([]Calculation, error) {
	return gorm.G[Calculation](s.db).Find(context.Background())
}

func (s *calcRepository) GetByID(id string) (Calculation, error) {
	return gorm.G[Calculation](s.db).Where("id = ?", id).First(context.Background())
}

func (s *calcRepository) Update(calc Calculation) error {
	//s.db.Save(calc).Error
	_, err := gorm.G[Calculation](s.db).Where("id = ?", calc.ID).Updates(context.Background(), calc)

	if err != nil {
		return err
	}
	return nil
}

func (s *calcRepository) Delete(id string) error {
	//return s.db.Delete(&Calculation{}, "id = ?", id).Error
	_, err := gorm.G[Calculation](s.db).Where("id = ?", id).Delete(context.Background())

	if err != nil {
		return err
	}
	return nil
}
