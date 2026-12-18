package embedded

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/google/uuid"
	"github.com/hashimthearab/rust-mcbe/core/localworld"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol/login"
)

func TestCreateJoinSaveReopen(t *testing.T) {
	cfg := Config{Dir: t.TempDir(), Name: "Offline Fixture", GameMode: "creative", Difficulty: "peaceful"}
	start := func() *Instance {
		t.Helper()
		i, err := Start(cfg)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { i.Close() })
		host, _, err := net.SplitHostPort(i.Addr())
		if err != nil || host != "127.0.0.1" {
			t.Fatalf("not loopback: %s (%v)", i.Addr(), err)
		}
		return i
	}
	first := start()
	if other, err := Start(cfg); err == nil {
		other.Close()
		t.Fatal("allowed two live worlds")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	d := minecraft.Dialer{IdentityData: login.IdentityData{
		Identity: "123e4567-e89b-12d3-a456-426614174000", DisplayName: "OfflineFixture",
	}}
	conn, err := dialEmbedded(ctx, d, first.Addr(), "")
	if err != nil {
		t.Fatalf("local Bedrock login: %v", err)
	}
	defer conn.Close()
	if err := conn.DoSpawnContext(ctx); err != nil {
		t.Fatalf("local spawn: %v", err)
	}
	if got := conn.GameData().PlayerGameMode; got != 1 {
		t.Fatalf("creative game mode: got %d", got)
	}
	other := minecraft.Dialer{IdentityData: login.IdentityData{
		Identity: "123e4567-e89b-12d3-a456-426614174001", DisplayName: "SecondPlayer",
	}}
	if admitted, err := dialEmbedded(ctx, other, first.Addr(), "123"); err == nil {
		_ = admitted.Close()
		t.Fatal("a second player was admitted to an offline world")
	}
	handle := requirePlayer(t, ctx, first, conn.IdentityData().Identity)

	if _, err := world.CallEntity(ctx, handle, func(_ *world.Tx, e world.Entity) (bool, error) {
		return true, e.(*player.Player).Inventory().SetItem(0, item.NewStack(block.Glass{}, 7))
	}); err != nil {
		t.Fatal(err)
	}

	pos := cube.Pos{3, 64, -2}
	if _, err := world.Call(ctx, first.server.World(), func(tx *world.Tx) (bool, error) {
		tx.SetBlock(pos, block.Glass{}, nil)
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	if !first.Close() {
		t.Fatal("first world did not save cleanly")
	}
	second := start()
	found, err := world.Call(ctx, second.server.World(), func(tx *world.Tx) (bool, error) {
		_, found := tx.Block(pos).(block.Glass)
		return found, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !found {
		t.Fatal("placed block was not restored from the saved world")
	}
	rejoined, err := dialEmbedded(ctx, d, second.Addr(), "")
	if err != nil {
		t.Fatal(err)
	}
	defer rejoined.Close()
	if err := rejoined.DoSpawnContext(ctx); err != nil {
		t.Fatal(err)
	}
	handle = requirePlayer(t, ctx, second, rejoined.IdentityData().Identity)

	persisted, err := world.CallEntity(ctx, handle, func(_ *world.Tx, e world.Entity) (bool, error) {
		stack, err := e.(*player.Player).Inventory().Item(0)
		if err != nil {
			return false, err
		}
		_, glass := stack.Item().(block.Glass)
		return glass && stack.Count() == 7, nil
	})
	if err != nil || !persisted {
		t.Fatalf("offline player's inventory was not restored: %v", err)
	}

}

func TestRejectInvalidConfiguration(t *testing.T) {
	for _, cfg := range []Config{
		{Dir: "relative", Name: "Test", GameMode: "survival", Difficulty: "normal"},
		{Dir: t.TempDir(), Name: "Test", GameMode: "unknown", Difficulty: "normal"},
		{Dir: t.TempDir(), Name: "Test", GameMode: "survival", Difficulty: "unknown"},
	} {
		if i, err := Start(cfg); err == nil {
			i.Close()
			t.Fatalf("accepted bad configuration: %+v", cfg)
		}
	}
}

func requirePlayer(t *testing.T, ctx context.Context, i *Instance, id string) *world.EntityHandle {
	t.Helper()
	playerID, err := uuid.Parse(id)
	if err != nil {
		t.Fatal(err)
	}
	tick := time.NewTicker(time.Millisecond * 10)
	defer tick.Stop()
	for {
		if handle, ok := i.server.Player(playerID); ok {
			return handle
		}
		select {
		case <-ctx.Done():
			t.Fatalf("session did not register: %v", ctx.Err())
		case <-tick.C:
		}
	}
}

func dialEmbedded(ctx context.Context, d minecraft.Dialer, address, xuid string) (*minecraft.Conn, error) {
	id, nonce, ok := localworld.EmbeddedDialCredentials(address, d.IdentityData.Identity, xuid)
	if !ok {
		return nil, errors.New("no embedded dial credential")
	}
	d.IdentityData.Identity = id
	d.ClientData.Nonce = nonce
	return d.DialContext(ctx, "raknet", address)
}

func TestMultiplayerLoopbackRequiresInProcessAdmissions(t *testing.T) {
	dir := t.TempDir()
	i, err := Start(Config{Dir: dir, Name: "Friends Fixture", GameMode: "creative", Difficulty: "peaceful", Multiplayer: true})
	if err != nil {
		t.Fatal(err)
	}
	defer i.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	host := minecraft.Dialer{IdentityData: login.IdentityData{Identity: "123e4567-e89b-12d3-a456-426614174000", DisplayName: "HostFixture"}}
	guest := minecraft.Dialer{IdentityData: login.IdentityData{Identity: host.IdentityData.Identity, DisplayName: "GuestFixture"}}
	reject := func(conn *minecraft.Conn, err error) {
		t.Helper()
		if err == nil {
			conn.Close()
			t.Fatal("unexpected admission")
		}
	}
	reject(host.DialContext(ctx, "raknet", i.Addr()))
	reject(dialEmbedded(ctx, guest, i.Addr(), "12345"))
	h, err := dialEmbedded(ctx, host, i.Addr(), "")
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	if err := h.DoSpawnContext(ctx); err != nil {
		t.Fatal(err)
	}
	g, err := dialEmbedded(ctx, guest, i.Addr(), "12345")
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	if err := g.DoSpawnContext(ctx); err != nil {
		t.Fatal(err)
	}
	if g.IdentityData().Identity == h.IdentityData().Identity {
		t.Fatal("guest inherited host identity")
	}
	requirePlayer(t, ctx, i, h.IdentityData().Identity)
	requirePlayer(t, ctx, i, g.IdentityData().Identity)
	guestID := g.IdentityData().Identity
	pos := cube.Pos{5, 64, 3}
	if _, err := world.Call(ctx, i.server.World(), func(tx *world.Tx) (bool, error) {
		tx.SetBlock(pos, block.Glass{}, nil)
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	handle := requirePlayer(t, ctx, i, guestID)
	if _, err := world.CallEntity(ctx, handle, func(_ *world.Tx, e world.Entity) (bool, error) {
		return true, e.(*player.Player).Inventory().SetItem(0, item.NewStack(block.Glass{}, 5))
	}); err != nil {
		t.Fatal(err)
	}
	_ = g.Close()
	_ = h.Close()
	if !i.Close() {
		t.Fatal("world save failed")
	}
	if _, _, ok := localworld.EmbeddedDialCredentials(i.Addr(), host.IdentityData.Identity, ""); ok {
		t.Fatal("closed world still issues credentials")
	}
	reopened, err := Start(Config{Dir: dir, Name: "Friends Fixture", GameMode: "creative", Difficulty: "peaceful", Multiplayer: true})
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	h, err = dialEmbedded(ctx, host, reopened.Addr(), "")
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	if err := h.DoSpawnContext(ctx); err != nil {
		t.Fatal(err)
	}
	guest.IdentityData.DisplayName = "RenamedGuest"
	g, err = dialEmbedded(ctx, guest, reopened.Addr(), "12345")
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	if err := g.DoSpawnContext(ctx); err != nil {
		t.Fatal(err)
	}
	if g.IdentityData().Identity != guestID {
		t.Fatal("guest identity changed with gamer tag")
	}
	handle = requirePlayer(t, ctx, reopened, guestID)
	if ok, err := world.CallEntity(ctx, handle, func(_ *world.Tx, e world.Entity) (bool, error) {
		stack, err := e.(*player.Player).Inventory().Item(0)
		return stack.Count() == 5, err
	}); err != nil || !ok {
		t.Fatalf("guest inventory did not persist: %v", err)
	}
	if ok, err := world.Call(ctx, reopened.server.World(), func(tx *world.Tx) (bool, error) {
		_, ok := tx.Block(pos).(block.Glass)
		return ok, nil
	}); err != nil || !ok {
		t.Fatalf("shared block did not persist: %v", err)
	}
}
