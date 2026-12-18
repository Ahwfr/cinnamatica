package embedded

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/google/uuid"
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
	conn, err := d.DialContext(ctx, "raknet", first.Addr())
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
	if admitted, err := other.DialContext(ctx, "raknet", first.Addr()); err == nil {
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
	rejoined, err := d.DialContext(ctx, "raknet", second.Addr())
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
