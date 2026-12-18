package proxy

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/hashimthearab/rust-mcbe/core/localworld"
	"github.com/hashimthearab/rust-mcbe/core/localworld/embedded"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol/login"
)

func TestAuthenticatedFriendPreparationReachesEmbeddedWorld(t *testing.T) {
	world, err := embedded.Start(embedded.Config{Dir: t.TempDir(), Name: "Shared Fixture", GameMode: "creative", Difficulty: "peaceful", Multiplayer: true})
	if err != nil {
		t.Fatal(err)
	}
	defer world.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	resolve := withLocalTarget(func(context.Context) (localworld.ConnectionTarget, bool, error) {
		return localworld.ConnectionTarget{Address: world.Addr(), Transport: localworld.TransportRakNet}, true, nil
	}, nil)
	host := newPreparedConnections("", nil, slog.New(slog.DiscardHandler))
	host.resolveTarget = resolve
	hostID := uuid.NewString()
	h, err := host.connect(ctx, dialerTestDownstream{identity: login.IdentityData{Identity: hostID, DisplayName: "HostFixture"}, protocol: minecraft.DefaultProtocol})
	if err != nil {
		t.Fatalf("host start game: %v", err)
	}
	defer h.close()
	_, ok := h.upstream.(*minecraft.Conn)
	if !ok {
		t.Fatal("not a real host connection")
	}

	relay := newPreparedConnections("", nil, slog.New(slog.DiscardHandler))
	relay.resolveTarget = resolve
	relay.embeddedGuest = true
	guest := dialerTestDownstream{identity: login.IdentityData{Identity: hostID, DisplayName: "FixtureGuest"}, protocol: minecraft.DefaultProtocol}
	if admitted, err := relay.connect(ctx, guest); !errors.Is(err, errNoHostedWorld) {
		if admitted != nil {
			_ = admitted.close()
		}
		t.Fatalf("missing authenticated identity: %v", err)
	}
	guest.identity.XUID = "12345"
	prepared, err := relay.connect(ctx, guest)
	if err != nil {
		t.Fatalf("friend start game: %v", err)
	}
	defer prepared.close()
	friendConn, ok := prepared.upstream.(*minecraft.Conn)
	if !ok {
		t.Fatal("not a real friend connection")
	}

	if friendConn.IdentityData().Identity == hostID {
		t.Fatal("friend's supplied UUID reached host save")
	}
}
