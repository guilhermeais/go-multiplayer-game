package game_test

import (
	"bytes"
	"go-multiplayer-game/internal/game"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGameStart(t *testing.T) {
	t.Run("should log starting", func(t *testing.T) {
		var customStdout bytes.Buffer
		customLogger := slog.New(slog.NewJSONHandler(&customStdout, nil))
		g := game.NewServerGame(*customLogger)
		g.Start()

		assert.Contains(t, customStdout.String(), `"msg":"server starting`)
	})
}
