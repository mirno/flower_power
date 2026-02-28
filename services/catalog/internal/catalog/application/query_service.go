package application

import (
	"context"
	"errors"
)

var ErrLotNotFound = errors.New("lot not found")

type QueryService interface {
	GetLot(ctx context.Context, lotID string) (LotView, error)
}

type queryService struct {
	lots        LotRepository
	flowerTypes FlowerTypeRepository
}

func NewQueryService(lots LotRepository, flowerTypes FlowerTypeRepository) QueryService {
	return &queryService{lots: lots, flowerTypes: flowerTypes}
}

func (q *queryService) GetLot(ctx context.Context, lotID string) (LotView, error) {
	lot, found, err := q.lots.FindByID(ctx, lotID)
	if err != nil {
		return LotView{}, err
	}
	if !found {
		return LotView{}, ErrLotNotFound
	}
	return toLotView(lot), nil
}
