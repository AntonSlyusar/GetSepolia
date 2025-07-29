package logger

import (
	"context"
	"log/slog"
	"os"
	"strings"
)

type MultiHandlerLogger struct {
	mainHandler slog.Handler
	rewardHandler slog.Handler
}

func (h *MultiHandlerLogger) Enabled(ctx context.Context, level slog.Level) bool {
	return h.mainHandler.Enabled(ctx, level)
}

func (h *MultiHandlerLogger) Handle(ctx context.Context, r slog.Record) error {
	err := h.mainHandler.Handle(ctx, r)

	if strings.Contains(r.Message, "Адрес гаманця:") {
		_ = h.rewardHandler.Handle(ctx, r)
	}
	return err
}

func (h *MultiHandlerLogger) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &MultiHandlerLogger{
		mainHandler:   h.mainHandler.WithAttrs(attrs),
		rewardHandler: h.rewardHandler.WithAttrs(attrs),
	}
}

func (h *MultiHandlerLogger) WithGroup(name string) slog.Handler {
	return &MultiHandlerLogger{
		mainHandler:   h.mainHandler.WithGroup(name),
		rewardHandler: h.rewardHandler.WithGroup(name),
	}
}

func InitLogger() {
	allFile, err := os.OpenFile("allLogs.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		panic(err)
	}

	rewardFile, err := os.OpenFile("rewardResults.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		panic(err)
	}

	allHandler := slog.NewTextHandler(allFile, &slog.HandlerOptions{Level: slog.LevelInfo})
	rewardHandler := slog.NewTextHandler(rewardFile, &slog.HandlerOptions{Level: slog.LevelInfo})

	slog.SetDefault(slog.New(&MultiHandlerLogger{
		mainHandler:   allHandler,
		rewardHandler: rewardHandler,
	}))
}
