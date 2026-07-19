package game

import (
	"log/slog"
	"os"
	"time"
)

const ServerTickRate = 30
const TickDuration = time.Second / ServerTickRate

type ServerGame struct {
	Running bool
	Tick    uint64
	Logger  slog.Logger
}

func NewServerGameDefaultLogger() *ServerGame {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug, // Set the minimum log level
	}))
	return NewServerGame(*logger)
}

func NewServerGame(
	logger slog.Logger,
) *ServerGame {
	return &ServerGame{
		Running: false,
		Tick:    0,
		Logger:  logger,
	}
}

func (g *ServerGame) Start() {
	g.Running = true
	g.Logger.Info("server starting", "tps", ServerTickRate, "tick", TickDuration)
	ticker := time.NewTicker(TickDuration)
	defer ticker.Stop()

	for g.Running {
		select {
		case <-ticker.C:
			g.Update()
		}
	}
}

func (g *ServerGame) Update() {
	g.Tick++

	if g.Tick%30 == 0 {
		g.Logger.Info("tick", "tick_num", g.Tick)
	}
}
