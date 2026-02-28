package main

import (
	"log/slog"
	"net/http"
	"os"

	"flower_power/services/catalog/internal/catalog/application"
	"flower_power/services/catalog/internal/catalog/infrastructure/events"
	"flower_power/services/catalog/internal/catalog/infrastructure/httpapi"
	"flower_power/services/catalog/internal/catalog/infrastructure/memory"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	repos := memory.NewRepositoryFactory()
	publisher := events.NewInMemoryPublisher()

	commandSvc, err := application.NewCommandService(
		repos.FlowerTypes(),
		repos.Lots(),
		repos.Idempotency(),
		publisher,
	)
	if err != nil {
		logger.Error("failed to construct command service", "error", err)
		os.Exit(1)
	}
	commandSvc = application.NewLoggingCommandServiceDecorator(commandSvc, logger)

	querySvc := application.NewQueryService(repos.Lots(), repos.FlowerTypes())
	handler := httpapi.NewHandler(commandSvc, querySvc)

	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}

	logger.Info("catalog service listening", "addr", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
}
