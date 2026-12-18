# Experimental offline worlds for iOS

Use Play → Worlds → Create New World. The prototype hosts a single flat
Dragonfly world in the existing linked Go archive and dials a private IPv4
loopback RakNet listener. No JIT, Bedrock Dedicated Server download, LAN,
friend advertising, Realm creation, or imports. Saves are isolated under
`experimental-offline-worlds` in the app's existing data root.

This is not vanilla terrain or Android/BDS parity. Periodic chunk saves and
a best-effort background checkpoint complement **Save & Quit**. Force-quitting
before Save & Quit completes can still lose the latest changes.

## Build a test IPA

The **Cinnamatica iOS** Actions workflow uses the GitHub-hosted `xcode-27`
image, verifies the SDK pinned in `packaging/ios/runtime.json`, and builds
an unsigned arm64 IPA without game assets. For local packaging on a Mac with
that SDK and the dependencies in `packaging/ios/build-ipa.sh`, run
`bash packaging/ios/build-ipa.sh` from the project root. After packaging,
add matching assets you prepared through the existing iOS asset workflow
before signing and sideloading. Keep this off the release page until tested.

## Device acceptance

- Launch in airplane mode without JIT; create a new flat Creative world.
- Place a glass block and keep a distinctive item stack. Save & Quit, close
  and relaunch Cinnamatica, reopen the world, and check both.
- Switch to a different save; confirm the first save is unchanged. Verify
  local play never appears as a friend, Realm, or LAN destination.
- Test background/resume and a normal Save & Quit after backgrounding.
  Record the iOS version, device, build revision, and app log on failure.
