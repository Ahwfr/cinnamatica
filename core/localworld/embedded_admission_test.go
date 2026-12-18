package localworld

import "testing"

func TestEmbeddedAdmissionScopesCapabilitiesToWorldAndIdentity(t *testing.T) {
	const address = "127.0.0.1:12345"
	const host = "123e4567-e89b-12d3-a456-426614174000"
	g, revoke, err := RegisterEmbeddedAdmission(address, true)
	if err != nil {
		t.Fatal(err)
	}
	defer revoke()
	hostID, hostToken, ok := EmbeddedDialCredentials(address, host, "")
	if !ok || !g.Allows(hostID, hostToken) {
		t.Fatal("host token rejected")
	}
	guest, guestToken, ok := EmbeddedDialCredentials(address, host, "12345")
	if !ok || guest == host || g.Allows(guest, guestToken) {
		t.Fatal("guest could enter before host")
	}
	for _, bad := range []string{"0", "bogus", "-1"} {
		if _, _, ok := EmbeddedDialCredentials(address, host, bad); ok {
			t.Fatalf("invalid XUID accepted: %s", bad)
		}
	}
	g.HostAccepted()
	if !g.Allows(guest, guestToken) || g.Allows(hostID, guestToken) || g.Allows(guest, hostToken) {
		t.Fatal("credentials do not isolate the guest from the host")
	}
	revoke()
	if g.Allows(guest, guestToken) {
		t.Fatal("revoked instance still admits the guest")
	}
	next, release, err := RegisterEmbeddedAdmission(address, false)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if next.Allows(hostID, hostToken) || next.Allows(guest, guestToken) {
		t.Fatal("credentials survived reopening")
	}
	if _, _, ok := EmbeddedDialCredentials(address, host, "12345"); ok {
		t.Fatal("single-player world issues guest credentials")
	}
}
