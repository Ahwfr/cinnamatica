# Experimental iOS worlds and Xbox friends

Use **Play → Worlds → Create New World**. Cinnamatica hosts a flat Dragonfly
world inside the app, without JIT or a Bedrock Dedicated Server download.
Saves stay in the existing `experimental-offline-worlds` data directory.

By default the world is private and can be played offline. To let friends join,
enable **Multiplayer game** in the world's Multiplayer settings before pressing
Play, and sign into Xbox. Compatible Bedrock friends can join via the Xbox
Friends list or an invite, on the same Wi-Fi or over the internet. Keep the host
app open. Xbox signaling and NetherNet provide the network path; the embedded
game server itself still binds only to loopback. Unauthenticated LAN
discovery/direct-IP joining is not supported by this build. It does not create
Realms, import Minecraft worlds, or provide vanilla terrain/Android BDS parity.

Periodic chunk saves and a best-effort background checkpoint complement **Save
& Quit**. Force-quitting before it completes can lose the latest changes.

## Build a test IPA

The **Cinnamatica iOS** Actions workflow uses the GitHub-hosted `xcode-27` image
and verifies the SDK pinned in `packaging/ios/runtime.json`. It uploads an
unsigned arm64 IPA without Minecraft assets. For private device testing, add
your own matching compiled assets and vanilla resource pack using
`packaging/ios/add-assets.py` before signing. Do not upload the assets to GitHub.

## Device acceptance

- In airplane mode, create a private flat Creative world, place a block,
  Save & Quit, and reopen it. Check terrain and inventory persistence.
- Sign in on the host and a second compatible Bedrock device. Enable
  multiplayer, join through Friends on the same Wi-Fi, and repeat with the
  second device on cellular or a different Wi-Fi network.
- Have both players move, place blocks and chat. After Save & Quit, reopen
  and verify the friend has their own inventory under the same account.
- Confirm a private world doesn't advertise, an uninvited non-friend cannot
  join, and Save & Quit withdraws the session and disconnects the guest.
- Record iOS version, device, revision and app log on failure.
