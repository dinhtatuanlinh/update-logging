package usecase

import (
	"logging/internal/usecase/operator"
)

type UseCase struct {
	UseCaseOperator operator.OperatorRepository
}

func NewUseCase(
	useCaseOperator operator.OperatorRepository) UseCase {
	return UseCase{
		UseCaseOperator: useCaseOperator,
	}
}
