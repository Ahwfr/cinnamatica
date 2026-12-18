# Cinnabar sync candidate (not a release)

- Downstream: Ahwfr/cinnamatica main `2a50e958aaf1d0b9f4f94dd3d47fb425e8ce5a9d`.
- Upstream: cinnabar-mc/cinnabar main `431227b7918021a093ed4c7d4fd2280f07af07d3`.
- This downstream has a snapshot root, not shared Git ancestry with upstream. Use `8ae394f50` as a provisional comparison baseline, selected by tree similarity. It is not a verified record of the last full sync.
- The downstream iOS touch UI and document picker were taken from `75787d0`, before the commit that made iOS CI bundle prepared game assets. The verification IPA must not contain game assets, profiles or credentials.

See [Cinnabar 0.3.5 notes](https://github.com/cinnabar-mc/cinnabar/releases/tag/v0.3.5) and [the post-release commit range](https://github.com/cinnabar-mc/cinnabar/compare/v0.3.5...431227b7918021a093ed4c7d4fd2280f07af07d3). Changes to check include the Bedrock 1.26.70 registry/protocol transition, server-enforced mod disable, touch look/controls, Wayland pointer placement, and Windows OpenGL and Android GLES/Vulkan paths. A server disabling mods must hide the panel and ghosts, release input focus, and stop mod actions; don't override that policy.

## Gates before publishing

- Make packages from the same verified commit. Keep the existing product identities, profile paths and update behavior. Do not reuse an existing release tag.
- Windows: run the manual artifact workflow; exercise both the portable ZIP and the installer, including upgrade from an existing profile.
- Linux: build the AppImage and .deb, then exercise app launch, input focus, and the native file picker on Wayland and X11.
- Android: test legitimate fresh installs and an upgrade with the existing release-signing identity, plus touch import and Vulkan/GLES startup on representative hardware. An APK signed with a temporary CI key is not an update for existing installations.
- iOS: build on macOS with the pinned Xcode/iOS SDK. Verify a signed, sideloaded install on hardware, including native picker import and app suspend/resume. An unsigned build artifact is not a device test.
- On every platform, open a known schematic; verify layers, rotations, native ghost rendering, closing without lost focus, and saved library and placement state after restart. Use a disposable local test world or a test server you control.
- Keep package checksums and review the contents before distribution. Do not publish until platform test evidence is recorded.
