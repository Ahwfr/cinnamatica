package localworld

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/google/uuid"
)

// EmbeddedAdmission issues loopback login capabilities inside the app. They
// never travel over Xbox signaling, launcher reports, or the public listener.
type EmbeddedAdmission struct {
	secret       [32]byte
	multiplayer  bool
	hostAccepted atomic.Bool
	closed       atomic.Bool
}

var embeddedAdmissions sync.Map // bound loopback address -> *EmbeddedAdmission

func RegisterEmbeddedAdmission(address string, multiplayer bool) (*EmbeddedAdmission, func(), error) {
	gate := &EmbeddedAdmission{multiplayer: multiplayer}
	if _, err := rand.Read(gate.secret[:]); err != nil {
		return nil, nil, err
	}
	if _, already := embeddedAdmissions.LoadOrStore(address, gate); already {
		return nil, nil, errors.New("embedded endpoint is already registered")
	}
	return gate, func() {
		gate.closed.Store(true)
		embeddedAdmissions.CompareAndDelete(address, gate)
	}, nil
}

func EmbeddedDialCredentials(address, identity, guestXUID string) (id, nonce string, ok bool) {
	value, ok := embeddedAdmissions.Load(address)
	if !ok {
		return "", "", false
	}
	gate := value.(*EmbeddedAdmission)
	if gate.closed.Load() {
		return "", "", false
	}
	role := "host"
	if guestXUID != "" {
		number, err := strconv.ParseUint(guestXUID, 10, 64)
		if !gate.multiplayer || err != nil || number == 0 {
			return "", "", false
		}
		role = "guest"
		// Bind saves to the verified Xbox account, not a changeable gamer tag or
		// a UUID from a guest-controlled login field. Canonicalize decimal XUID.
		identity = uuid.NewSHA1(uuid.NameSpaceOID, []byte("cinnamatica/xbox-guest/"+strconv.FormatUint(number, 10))).String()
	}
	parsed, err := uuid.Parse(identity)
	if err != nil || parsed == uuid.Nil {
		return "", "", false
	}
	id = parsed.String()
	return id, gate.nonce(role, id), true
}

func (g *EmbeddedAdmission) nonce(role, id string) string {
	mac := hmac.New(sha256.New, g.secret[:])
	mac.Write([]byte(role + "/" + id))
	return hex.EncodeToString(mac.Sum(nil))
}

func (g *EmbeddedAdmission) IsHost(id, nonce string) bool {
	return hmac.Equal([]byte(nonce), []byte(g.nonce("host", id)))
}

func (g *EmbeddedAdmission) HostAccepted() { g.hostAccepted.Store(true) }

func (g *EmbeddedAdmission) Allows(id, nonce string) bool {
	if g.closed.Load() {
		return false
	}
	if g.IsHost(id, nonce) {
		return true
	}
	return g.multiplayer && g.hostAccepted.Load() &&
		hmac.Equal([]byte(nonce), []byte(g.nonce("guest", id)))
}
