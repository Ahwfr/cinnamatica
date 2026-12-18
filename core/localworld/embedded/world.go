// Package embedded hosts an experimental Dragonfly world in this process.
// It never starts a child process and accepts no address from callers.
package embedded

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/df-mc/dragonfly/server"
	"github.com/df-mc/dragonfly/server/session"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/hashimthearab/rust-mcbe/core/internal/bridgecontract"
	"github.com/hashimthearab/rust-mcbe/core/localworld"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol/login"
)

// Config selects the initial settings for a new or previously embedded save.
type Config struct {
	Dir         string
	Name        string
	GameMode    string
	Difficulty  string
	Multiplayer bool
}

var active struct {
	sync.Mutex
	instance *Instance
}

// Instance owns a loopback-only server and its save. It remains active until
// all players have disconnected and the backend has closed.
type Instance struct {
	server        *server.Server
	address       *net.UDPAddr
	done          chan struct{}
	stop          sync.Once
	saveFailed    *atomic.Bool
	checkpointing atomic.Bool
	unregister    func()
}

type listener struct {
	*minecraft.Listener
	admission func() *localworld.EmbeddedAdmission
}

func (l listener) Accept() (session.Conn, error) {
	conn, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	player := conn.(*minecraft.Conn)
	if l.admission().IsHost(player.IdentityData().Identity, player.ClientData().Nonce) {
		l.admission().HostAccepted()
	}
	return player, nil
}
func (l listener) Disconnect(conn session.Conn, reason string) error {
	return l.Listener.Disconnect(conn.(*minecraft.Conn), reason)
}

// Start creates a local-only listener for the host and optionally the Xbox friend relay. The listener is bound before
// opening the database, avoiding a free-port reservation race.
func Start(settings Config) (*Instance, error) {
	if !filepath.IsAbs(settings.Dir) || settings.Name == "" {
		return nil, errors.New("embedded world needs an absolute save directory and a name")
	}
	mode, err := gameMode(settings.GameMode)
	if err != nil {
		return nil, err
	}
	difficulty, err := worldDifficulty(settings.Difficulty)
	if err != nil {
		return nil, err
	}
	active.Lock()
	defer active.Unlock()
	if active.instance != nil {
		return nil, errors.New("an embedded world is already running or saving")
	}

	maxPlayers := 1
	if settings.Multiplayer {
		maxPlayers = bridgecontract.HostedWorldMaxPlayers
	}
	// Listen starts its accept loop before the assigned port is available. Fail
	// closed until the loopback gate is registered below.
	var admission atomic.Pointer[localworld.EmbeddedAdmission]
	network := minecraft.ListenConfig{
		AuthenticationDisabled: true,
		MaximumPlayers:         maxPlayers,
		LoginTimeout:           10 * time.Second,
		DisableEducationPacks:  true,
		Allow: func(_ net.Addr, id login.IdentityData, client login.ClientData) (string, bool) {
			gate := admission.Load()
			if gate == nil || !gate.Allows(id.Identity, client.Nonce) {
				return "This world only accepts the local host and admitted friends.", false
			}
			return "", true
		},
	}
	l, err := network.Listen("raknet", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("open embedded loopback listener: %w", err)
	}
	address, ok := l.Addr().(*net.UDPAddr)
	if !ok || !address.IP.Equal(net.IPv4(127, 0, 0, 1)) || address.Port == 0 {
		_ = l.Close()
		return nil, errors.New("embedded world did not bind to IPv4 loopback")
	}
	gate, unregister, err := localworld.RegisterEmbeddedAdmission(address.String(), settings.Multiplayer)
	if err != nil {
		_ = l.Close()
		return nil, fmt.Errorf("create embedded world admission: %w", err)
	}
	admission.Store(gate)
	uc := server.DefaultConfig()
	uc.Server.Name = settings.Name
	uc.Server.AuthEnabled = false
	uc.Server.DisableJoinQuitMessages = true
	uc.World.SaveData = true
	uc.World.Folder = filepath.Join(settings.Dir, "terrain")
	uc.Players.SaveData = true
	uc.Players.Folder = filepath.Join(settings.Dir, "players")
	uc.Players.MaxCount = maxPlayers
	uc.Players.MaximumChunkRadius = 8
	uc.Resources.Folder = filepath.Join(settings.Dir, "resources")
	saveFailed := &atomic.Bool{}
	log := slog.New(saveLog{slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError}), saveFailed})
	conf, err := uc.Config(log)
	if err != nil {
		unregister()
		_ = l.Close()
		return nil, fmt.Errorf("open embedded world databases: %w", err)
	}
	conf.Listeners = []func(server.Config) (server.Listener, error){
		func(server.Config) (server.Listener, error) { return listener{l, admission.Load}, nil },
	}
	conf.SaveInterval = 30 * time.Second
	conf.DisableResourceBuilding = true
	srv := conf.New()
	for _, dimension := range []*world.World{srv.World(), srv.Nether(), srv.End()} {
		dimension.SetDefaultGameMode(mode)
		dimension.SetDifficulty(difficulty)
	}
	inst := &Instance{server: srv, address: address, done: make(chan struct{}), saveFailed: saveFailed, unregister: unregister}
	active.instance = inst
	srv.Listen()
	go func() {
		for range srv.Accept() {
			// The standard player/session lifecycle owns play and player saves.
		}
		close(inst.done)
	}()
	return inst, nil
}

func (i *Instance) Port() int    { return i.address.Port }
func (i *Instance) Addr() string { return i.address.String() }

// Close waits until the server stops and closes the databases before allowing
// another world to open. Concurrent callers join the same stop operation.
func (i *Instance) Close() bool {
	i.stop.Do(func() {
		i.unregister()
		_ = i.server.Close()
		<-i.done
		active.Lock()
		if active.instance == i {
			active.instance = nil
		}
		active.Unlock()
	})
	return !i.saveFailed.Load()
}

// Checkpoint requests a best-effort snapshot of chunks as iOS backgrounds.
func Checkpoint() {
	active.Lock()
	i := active.instance
	active.Unlock()
	if i == nil || !i.checkpointing.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer i.checkpointing.Store(false)
		for _, w := range []*world.World{i.server.World(), i.server.Nether(), i.server.End()} {
			w.Save()
		}
	}()
}

// Dragonfly logs provider failures without returning them from Server.Close.
// Treat those errors conservatively as a failed save rather than confirming success.
type saveLog struct {
	slog.Handler
	failed *atomic.Bool
}

func (l saveLog) Handle(ctx context.Context, entry slog.Record) error {
	if entry.Level >= slog.LevelError {
		l.failed.Store(true)
	}
	return l.Handler.Handle(ctx, entry)
}

func (l saveLog) WithAttrs(attrs []slog.Attr) slog.Handler {
	return saveLog{l.Handler.WithAttrs(attrs), l.failed}
}

func (l saveLog) WithGroup(name string) slog.Handler {
	return saveLog{l.Handler.WithGroup(name), l.failed}
}

// StopPort stops only the world that was started with this port.
func StopPort(port int) bool {
	active.Lock()
	i := active.instance
	active.Unlock()
	if i == nil || i.Port() != port {
		return false
	}
	return i.Close()
}

func gameMode(mode string) (world.GameMode, error) {
	switch mode {
	case "survival":
		return world.GameModeSurvival, nil
	case "creative":
		return world.GameModeCreative, nil
	case "adventure":
		return world.GameModeAdventure, nil
	default:
		return nil, fmt.Errorf("unsupported embedded game mode %q", mode)
	}
}

func worldDifficulty(difficulty string) (world.Difficulty, error) {
	switch difficulty {
	case "peaceful":
		return world.DifficultyPeaceful, nil
	case "easy":
		return world.DifficultyEasy, nil
	case "normal":
		return world.DifficultyNormal, nil
	case "hard":
		return world.DifficultyHard, nil
	default:
		return nil, fmt.Errorf("unsupported embedded difficulty %q", difficulty)
	}
}
