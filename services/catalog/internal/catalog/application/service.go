package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"flower_power/services/catalog/internal/catalog/domain"
)

type CommandService interface {
	RegisterFlowerType(ctx context.Context, cmd RegisterFlowerTypeCommand) (FlowerTypeView, error)
	InsertLot(ctx context.Context, cmd InsertLotCommand) (LotView, error)
}

type commandService struct {
	flowerTypes FlowerTypeRepository
	lots        LotRepository
	idempotency IdempotencyRepository
	publisher   EventPublisher
	now         func() time.Time
	idGenerator IDGenerator
}

func NewCommandService(
	flowerTypes FlowerTypeRepository,
	lots LotRepository,
	idempotency IdempotencyRepository,
	publisher EventPublisher,
	opts ...Option,
) (CommandService, error) {
	if flowerTypes == nil || lots == nil || idempotency == nil || publisher == nil {
		return nil, fmt.Errorf("all dependencies are required")
	}
	cfg := defaultOptions()
	for _, opt := range opts {
		if err := opt(&cfg); err != nil {
			return nil, err
		}
	}
	return &commandService{
		flowerTypes: flowerTypes,
		lots:        lots,
		idempotency: idempotency,
		publisher:   publisher,
		now:         cfg.now,
		idGenerator: cfg.idGenerator,
	}, nil
}

func (s *commandService) RegisterFlowerType(ctx context.Context, cmd RegisterFlowerTypeCommand) (FlowerTypeView, error) {
	if existing, found, err := s.flowerTypes.FindByCode(ctx, cmd.Code); err != nil {
		return FlowerTypeView{}, err
	} else if found {
		_ = existing
		return FlowerTypeView{}, ErrDuplicateFlowerType
	}

	flowerType, err := domain.NewFlowerType(domain.NewFlowerTypeInput{
		ID:        s.idGenerator("ft"),
		Code:      cmd.Code,
		Name:      cmd.Name,
		Color:     cmd.Color,
		Team:      cmd.Team,
		CreatedAt: s.now(),
	})
	if err != nil {
		return FlowerTypeView{}, err
	}
	if err := s.flowerTypes.Save(ctx, flowerType); err != nil {
		return FlowerTypeView{}, err
	}
	if err := s.publisher.Publish(ctx, domain.NewEvent("flower-type.registered", map[string]any{
		"flowerTypeId": flowerType.ID,
		"code":         flowerType.Code,
		"team":         flowerType.Team,
	}, s.now())); err != nil {
		return FlowerTypeView{}, err
	}

	return FlowerTypeView{
		ID:        flowerType.ID,
		Code:      flowerType.Code,
		Name:      flowerType.Name,
		Color:     flowerType.Color,
		Team:      flowerType.Team,
		CreatedAt: flowerType.CreatedAt,
	}, nil
}

func (s *commandService) InsertLot(ctx context.Context, cmd InsertLotCommand) (LotView, error) {
	if strings.TrimSpace(cmd.IdempotencyKey) == "" {
		return LotView{}, fmt.Errorf("idempotency key is required")
	}
	if strings.TrimSpace(cmd.ProviderID) != strings.TrimSpace(cmd.ActorProviderID) {
		return LotView{}, ErrProviderMismatch
	}
	if _, found, err := s.flowerTypes.FindByID(ctx, cmd.FlowerTypeID); err != nil {
		return LotView{}, err
	} else if !found {
		return LotView{}, ErrFlowerTypeNotFound
	}

	commandKey := hashInsertLotCommand(cmd)
	if record, found, err := s.idempotency.FindByKey(ctx, cmd.IdempotencyKey); err != nil {
		return LotView{}, err
	} else if found {
		if record.CommandKey != commandKey {
			return LotView{}, ErrIdempotencyConflict
		}
		lot, foundLot, err := s.lots.FindByID(ctx, record.ResultLotID)
		if err != nil {
			return LotView{}, err
		}
		if !foundLot {
			return LotView{}, fmt.Errorf("stored idempotency result lot not found")
		}
		view := toLotView(lot)
		view.IdempotentReplay = true
		return view, nil
	}

	lot, err := domain.NewLot(domain.NewLotInput{
		ID:               s.idGenerator("lot"),
		ProviderID:       cmd.ProviderID,
		FlowerTypeID:     cmd.FlowerTypeID,
		Amount:           cmd.Amount,
		StemLengthCmMin:  cmd.StemLengthCmMin,
		Ripeness:         cmd.Ripeness,
		LightingStrategy: cmd.LightingStrategy,
		Country:          cmd.Country,
		Location:         cmd.Location,
		CreatedAt:        s.now(),
	})
	if err != nil {
		return LotView{}, err
	}

	if err := s.lots.Save(ctx, lot); err != nil {
		return LotView{}, err
	}
	if err := s.idempotency.Save(ctx, IdempotencyRecord{
		Key:         cmd.IdempotencyKey,
		CommandKey:  commandKey,
		ResultLotID: lot.ID,
	}); err != nil {
		return LotView{}, err
	}

	if err := s.publisher.Publish(ctx, domain.NewEvent("lot.inserted", map[string]any{
		"lotId":        lot.ID,
		"providerId":   lot.ProviderID,
		"flowerTypeId": lot.FlowerTypeID,
		"amount":       lot.Amount,
	}, s.now())); err != nil {
		return LotView{}, err
	}

	return toLotView(lot), nil
}

func toLotView(lot domain.Lot) LotView {
	return LotView{
		ID:               lot.ID,
		ProviderID:       lot.ProviderID,
		FlowerTypeID:     lot.FlowerTypeID,
		Amount:           lot.Amount,
		StemLengthCmMin:  lot.StemLengthCmMin,
		Ripeness:         lot.Ripeness,
		LightingStrategy: lot.LightingStrategy,
		Country:          lot.Country,
		Location:         lot.Location,
		CreatedAt:        lot.CreatedAt,
	}
}

func hashInsertLotCommand(cmd InsertLotCommand) string {
	raw := strings.Join([]string{
		strings.TrimSpace(cmd.ProviderID),
		strings.TrimSpace(cmd.FlowerTypeID),
		fmt.Sprintf("%d", cmd.Amount),
		fmt.Sprintf("%d", cmd.StemLengthCmMin),
		strings.TrimSpace(cmd.Ripeness),
		strings.TrimSpace(cmd.LightingStrategy),
		strings.TrimSpace(cmd.Country),
		strings.TrimSpace(cmd.Location),
	}, "|")
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
