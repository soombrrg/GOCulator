package calculationService

import (
	"fmt"

	"github.com/Knetic/govaluate"
	"github.com/google/uuid"
)

type CalculationService interface {
	Create(expression string) (Calculation, error)
	GetAll() ([]Calculation, error)
	GetByID(id string) (Calculation, error)
	Update(id, expression string) (Calculation, error)
	Delete(id string) error
}

type calcService struct {
	repo CalculationRepository
}

func NewCalculationService(r CalculationRepository) CalculationService {
	return &calcService{r}
}

func (s *calcService) Create(expression string) (Calculation, error) {
	res, err := s.calculateExpression(expression)
	if err != nil {
		return Calculation{}, err
	}

	calc := Calculation{
		ID:         uuid.NewString(),
		Expression: expression,
		Result:     res,
	}

	if err := s.repo.Create(calc); err != nil {
		return Calculation{}, err
	}

	return calc, nil
}

func (s *calcService) GetAll() ([]Calculation, error) {
	calculations, err := s.repo.GetAll()
	if err != nil {
		return []Calculation{}, err
	}
	return calculations, nil
}

func (s *calcService) GetByID(id string) (Calculation, error) {
	calculation, err := s.repo.GetByID(id)
	if err != nil {
		return Calculation{}, err
	}
	return calculation, nil
}

func (s *calcService) Update(id, expression string) (Calculation, error) {
	calc, err := s.repo.GetByID(id)
	if err != nil {
		return Calculation{}, err
	}

	res, err := s.calculateExpression(expression)
	if err != nil {
		return Calculation{}, err
	}

	calc.Expression = expression
	calc.Result = res

	if err := s.repo.Update(calc); err != nil {
		return Calculation{}, err
	}

	return calc, nil
}

func (s *calcService) Delete(id string) error {
	if err := s.repo.Delete(id); err != nil {
		return err
	}
	return nil
}

func (s *calcService) calculateExpression(expression string) (string, error) {
	expr, err := govaluate.NewEvaluableExpression(expression) // creating expression for lib
	if err != nil {
		return "", err
	}

	result, err := expr.Evaluate(nil)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%v", result), nil
}
