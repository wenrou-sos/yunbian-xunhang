package app

import (
	"log/slog"
	"yunbian-xunhang/internal/clock"
	"yunbian-xunhang/internal/gateway"
	"yunbian-xunhang/internal/store"
)

type App struct {
	Repo    store.Repository
	Clock   clock.Clock
	Gateway gateway.Gateway
	Logger  *slog.Logger
}

func New(repo store.Repository, clk clock.Clock, deviceGateway gateway.Gateway, logger *slog.Logger) *App {
	return &App{Repo: repo, Clock: clk, Gateway: deviceGateway, Logger: logger}
}

const SystemActor = "系统"
