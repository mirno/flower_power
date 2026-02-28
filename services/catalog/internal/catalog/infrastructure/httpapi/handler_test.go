package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"flower_power/services/catalog/internal/catalog/application"
	"flower_power/services/catalog/internal/catalog/infrastructure/events"
	"flower_power/services/catalog/internal/catalog/infrastructure/httpapi"
	"flower_power/services/catalog/internal/catalog/infrastructure/memory"
)

func TestHandler_InsertLotEndpoint_IsIdempotent(t *testing.T) {
	repos := memory.NewRepositoryFactory()
	publisher := events.NewInMemoryPublisher()
	commandSvc, err := application.NewCommandService(
		repos.FlowerTypes(),
		repos.Lots(),
		repos.Idempotency(),
		publisher,
		application.WithIDGenerator(memory.NewIDGenerator("http")),
	)
	if err != nil {
		t.Fatalf("new command service failed: %v", err)
	}
	querySvc := application.NewQueryService(repos.Lots(), repos.FlowerTypes())
	h := httpapi.NewHandler(commandSvc, querySvc)

	ft, err := commandSvc.RegisterFlowerType(context.Background(), application.RegisterFlowerTypeCommand{
		Code:  "GERBERA_ORANGE",
		Name:  "Orange Gerbera",
		Color: "orange",
		Team:  "team-web",
	})
	if err != nil {
		t.Fatalf("setup register flower type failed: %v", err)
	}

	body := map[string]any{
		"providerId":       "provider-web-1",
		"flowerTypeId":     ft.ID,
		"amount":           140,
		"stemLengthCmMin":  38,
		"ripeness":         "Ripe",
		"lightingStrategy": "Natural",
		"country":          "NL",
		"location":         "Aalsmeer",
		"idempotencyKey":   "idem-http-1",
	}
	payload, _ := json.Marshal(body)

	req1 := httptest.NewRequest(http.MethodPost, "/v1/lots", bytes.NewReader(payload))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set("X-Provider-ID", "provider-web-1")
	w1 := httptest.NewRecorder()
	h.ServeHTTP(w1, req1)
	if w1.Code != http.StatusCreated {
		t.Fatalf("expected first create status 201, got %d", w1.Code)
	}

	req2 := httptest.NewRequest(http.MethodPost, "/v1/lots", bytes.NewReader(payload))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("X-Provider-ID", "provider-web-1")
	w2 := httptest.NewRecorder()
	h.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected replay status 200, got %d", w2.Code)
	}
}
