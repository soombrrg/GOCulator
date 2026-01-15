package calculationService

type Calculation struct {
	ID         string `gorm:"primaryKey" json:"id"`
	Expression string `json:"expression" validate:"required, min=1, max=100"`
	Result     string `json:"result" validate:"required, min=1"`
}

type CalculationRequest struct {
	Expression string `json:"expression" validate:"required,min=1, max=100"`
}
