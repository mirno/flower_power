package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"flower_power/services/catalog/internal/catalog/application"
)

type Handler struct {
	mux      *http.ServeMux
	commands application.CommandService
	queries  application.QueryService
}

func NewHandler(commands application.CommandService, queries application.QueryService) *Handler {
	h := &Handler{
		mux:      http.NewServeMux(),
		commands: commands,
		queries:  queries,
	}
	h.routes()
	return h
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}

func (h *Handler) routes() {
	h.mux.HandleFunc("POST /v1/flower-types", h.handleRegisterFlowerType)
	h.mux.HandleFunc("POST /v1/lots", h.handleInsertLot)
	h.mux.HandleFunc("GET /v1/lots/{id}", h.handleGetLot)
}

type registerFlowerTypeRequest struct {
	Code  string `json:"code"`
	Name  string `json:"name"`
	Color string `json:"color"`
	Team  string `json:"team"`
}

func (h *Handler) handleRegisterFlowerType(w http.ResponseWriter, r *http.Request) {
	var req registerFlowerTypeRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	result, err := h.commands.RegisterFlowerType(r.Context(), application.RegisterFlowerTypeCommand{
		Code:  req.Code,
		Name:  req.Name,
		Color: req.Color,
		Team:  req.Team,
	})
	if err != nil {
		writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

type insertLotRequest struct {
	ProviderID       string `json:"providerId"`
	FlowerTypeID     string `json:"flowerTypeId"`
	Amount           int    `json:"amount"`
	StemLengthCmMin  int    `json:"stemLengthCmMin"`
	Ripeness         string `json:"ripeness"`
	LightingStrategy string `json:"lightingStrategy"`
	Country          string `json:"country"`
	Location         string `json:"location"`
	IdempotencyKey   string `json:"idempotencyKey"`
}

func (h *Handler) handleInsertLot(w http.ResponseWriter, r *http.Request) {
	var req insertLotRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	actorProviderID := strings.TrimSpace(r.Header.Get("X-Provider-ID"))
	result, err := h.commands.InsertLot(r.Context(), application.InsertLotCommand{
		ProviderID:       req.ProviderID,
		ActorProviderID:  actorProviderID,
		FlowerTypeID:     req.FlowerTypeID,
		Amount:           req.Amount,
		StemLengthCmMin:  req.StemLengthCmMin,
		Ripeness:         req.Ripeness,
		LightingStrategy: req.LightingStrategy,
		Country:          req.Country,
		Location:         req.Location,
		IdempotencyKey:   req.IdempotencyKey,
	})
	if err != nil {
		writeAppError(w, err)
		return
	}
	status := http.StatusCreated
	if result.IdempotentReplay {
		status = http.StatusOK
	}
	writeJSON(w, status, result)
}

func (h *Handler) handleGetLot(w http.ResponseWriter, r *http.Request) {
	lotID := strings.TrimSpace(r.PathValue("id"))
	result, err := h.queries.GetLot(r.Context(), lotID)
	if err != nil {
		if errors.Is(err, application.ErrLotNotFound) {
			writeError(w, http.StatusNotFound, err)
			return
		}
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func decodeJSON(r *http.Request, out any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(out)
}

func writeAppError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, application.ErrDuplicateFlowerType):
		writeError(w, http.StatusConflict, err)
	case errors.Is(err, application.ErrProviderMismatch):
		writeError(w, http.StatusForbidden, err)
	case errors.Is(err, application.ErrFlowerTypeNotFound):
		writeError(w, http.StatusUnprocessableEntity, err)
	case errors.Is(err, application.ErrIdempotencyConflict):
		writeError(w, http.StatusConflict, err)
	default:
		// Domain validation and unknown application errors are surfaced as bad requests for now.
		writeError(w, http.StatusBadRequest, err)
	}
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]any{
		"error": err.Error(),
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
