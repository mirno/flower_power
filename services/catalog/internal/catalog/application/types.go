package application

import "time"

type RegisterFlowerTypeCommand struct {
	Code  string
	Name  string
	Color string
	Team  string
}

type FlowerTypeView struct {
	ID        string    `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Color     string    `json:"color"`
	Team      string    `json:"team"`
	CreatedAt time.Time `json:"createdAt"`
}

type InsertLotCommand struct {
	ProviderID       string
	ActorProviderID  string
	FlowerTypeID     string
	Amount           int
	StemLengthCmMin  int
	Ripeness         string
	LightingStrategy string
	Country          string
	Location         string
	IdempotencyKey   string
}

type LotView struct {
	ID               string    `json:"id"`
	ProviderID       string    `json:"providerId"`
	FlowerTypeID     string    `json:"flowerTypeId"`
	Amount           int       `json:"amount"`
	StemLengthCmMin  int       `json:"stemLengthCmMin"`
	Ripeness         string    `json:"ripeness"`
	LightingStrategy string    `json:"lightingStrategy"`
	Country          string    `json:"country"`
	Location         string    `json:"location"`
	CreatedAt        time.Time `json:"createdAt"`
	IdempotentReplay bool      `json:"idempotentReplay,omitempty"`
}
