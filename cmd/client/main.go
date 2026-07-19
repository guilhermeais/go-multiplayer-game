package main

import (
	"log"
	"log/slog"
	"net/url"
	"os"

	"github.com/gorilla/websocket"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type ClientGame struct {
	logger slog.Logger
	conn   *websocket.Conn
}

func (g *ClientGame) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		if g.conn != nil {
			message := []byte("space")
			err := g.conn.WriteMessage(websocket.TextMessage, message)
			if err != nil {
				g.logger.Error("error sendin message", "message", message)
			}
		}
	}
	return nil
}

func (g *ClientGame) Draw(screen *ebiten.Image) {
	ebitenutil.DebugPrint(screen, "Cliente Conectado! Aguardando servidor...")
}

func (g *ClientGame) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 640, 480
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug, // Set the minimum log level
	}))
	u := url.URL{Scheme: "ws", Host: "localhost:8080", Path: "/ws"}
	logger.Debug("connecting...", "url", u.String())
	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		log.Fatal("error connecting to server", err)
	}
	defer conn.Close()
	game := &ClientGame{
		logger: *logger,
		conn:   conn,
	}
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Nosso Jogo Multiplayer - Go")

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
