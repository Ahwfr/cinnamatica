# Cinnamatica 4.0.0

- Sync the Cinnabar runtime while preserving Cinnamatica's schematic tools, holograms, and platform packaging. This version targets Minecraft Bedrock 1.26.70 (protocol 2259).
- iOS adds experimental flat worlds, offline play, and optional Xbox Friends multiplayer after sign-in, including friends on another network. The world stays private unless multiplayer is enabled.
- iOS requires an arm64 device on iOS 17 or later. The public IPA is unsigned and excludes Minecraft assets. [Prepare matching assets and sideload the IPA](https://github.com/Ahwfr/cinnamatica/blob/cinnamatica-v4.0.0/docs/ios.md#add-your-assets). No JIT is required. Direct-IP LAN joins, existing-world imports, and vanilla terrain are not supported in this preview.
- Android ships an arm64 APK. If Android reports a signing conflict with 0.3.69, back up local saves before removing the old build; a replacement signing key requires a fresh install. The Windows x64 installer and portable ZIP, and the Linux x86_64 AppImage and amd64 Debian package, are built from the same release revision.
- Use the accompanying SHA-256 checksums to verify your download.

## Previous release notes

# Cinnamatica 0.3.69

- Add optional V3 Support mode using real inventory blocks and ordinary placement packets. Prefer intended schematic supports, otherwise inexpensive available materials. Confirm each stage with server block receipts. Keep supports needed by gravity/survival blocks; clean up only unchanged, confirmed, expendable supports with normal timed mining.
- Keep V1/V2; always correct placement orientation, and keep nearby single-click assist enabled. Hold-to-place continues to follow the crosshair.
- Remove redundant assisted repeat timing and repeated waits for an already-sent orientation. Rebase walking vectors during placement-facing changes so the server receives the same world-space walking direction.
- Bound Materials counting inside each tile and palette group; add Whole build / Current layer scope. Separate Paste's Remove wrong blocks option, organize directional movement/rotation/layers, and add exact 0–100% ghost lightness (default 5%) plus native render-range controls.

- V3 Support now covers more blocks: floor, wall and hanging signs, hanging and twisting vines, wall and floor torches, buttons, banners, candles, turtle and sniffer eggs, glow lichen and sculk veins, both halves of beds, and sideways logs and pillars. Supports a block needs to stay attached are kept; heads and daylight sensors no longer get one. When no cheap material is carried it falls back to other plain building blocks, and creative players take dirt from the catalogue.
- V3 checks the soil under saplings, flowers, grass, ferns, cactus, sugar cane, nether wart, crops and nether roots and fungi. It warns in chat when the block below is wrong, and creative players get the needed soil block placed when the cell is empty.
- Add a "Highlight needed items" switch in Settings (on by default) to turn off the inventory and container item highlights.
- Windows: one stable AppUserModelID (Ahwfr.Cinnamatica) for the launcher, the game window and the installer shortcuts; the installer offers an optional Desktop shortcut.
- Normalize double slabs to full blocks throughout imports, materials and previews.
- Fix independent guide anchors and crossed eyeblossom previews; correct the pale moss test sample.
- Add categorized test exports and a paged 16-entry library without increasing its byte allocation.
- Keep normal daylight sensors yellow until manually inverted.
- Update to latest upstream Cinnabar source 8ae394f50 while preserving fork functionality. See BLOCK-COVERAGE-0.3.69.md for validation and remaining server limitations.

# Cinnamatica 0.3.68

- Fix reproduced guest fuel exhaustion when switching large schematics by retiring their state maps in bounded callbacks.
- Handle stale Windows monitor handles without panicking, retaining the pinned dependency's mobile patches and license.
- Correct catalogue glazed/head/stem states and pair straw beds. Prepare real two-use double slabs, cake-plus-candle placement, detector inversion, heart axes and straw-bed placement paths.
- Draw frames/chalkboards/statues using native models. Add native-model ghost wash and thin outlines, plus a 16–512-block render-radius slider and Render all.
- See BLOCK-COVERAGE-0.3.68.md for evidence, the in-game checklist and explicitly unfinished placement/rendering issues. This is not a claim of universal unsupported air placement.

# Cinnamatica 0.3.67

- Correct the generated test catalogue: exclude internal registry placeholders, retaining all 1,312 Minecraft block identifiers and isolated sample spacing. The earlier inclusion of cinnabar:reserved caused the full native mesh to fail and fall back to a nearby window.
- Remove the independent 64-block cutoff from native ghost entity models (beds, chests, banners and heads). Keep the existing per-frame and per-grid model limits.
- Preserve explicit preview-failure diagnostics. Verification uses the real PhysicsCollisionRegistries lookup in both sequential and hashed modes, rather than a permissive record-name fallback.

# Cinnamatica 0.3.66

- Show the full-preview failure reason and whether upload or native meshing failed, instead of silently falling back to the nearby verifier window. This is a diagnostic update; it does not yet claim to repair the reported distant disappearance.

# Cinnamatica 0.3.65

- Raise the shared importer/guest palette limit from 1,024 to 4,096 distinct states so a complete block catalogue fits in one schematic. Preserve the embedded library format, eight library slots, volume limits and total decoded-byte budget.
- Prepare large transfer palettes and retire their temporary strings across bounded callbacks; keep the retained hologram as one complete grid. This avoids a frame-fuel failure reproduced with the complete block catalogue.
- Add a boundary round-trip/rejection test. No native client changes are needed.

# Cinnamatica 0.3.64

- Resolve bed-head placement targets to their paired foot through schematic rotations and mirrors, and solve bed placement against a floor instead of an existing bed side.
- Exclude replaceable vegetation and fluids from adjacent support candidates; keep direct replacement at the requested destination.
- Broaden snow-layer support prediction to measured solid surfaces while excluding ice, frosted ice and barriers. Predict small dripleaf pairs on dry clay/moss or suitable submerged soil.
- Preserve requested hotbar selection during pending Fast Place preparation and log concrete cancellation reasons for further diagnosis.
- Preserve dye colors on newly imported Java beds and banners, render their corresponding native artwork, and select the matching inventory variant. Previously imported color data cannot be reconstructed; reimport the original schematic. Pattern artwork and block-entity color verification/pasting are not added by this change.
- Correct decorated-pot facing, floating grindstone yaw correction and dragon-head outline bounds.
- See BLOCK-BUGS-0.3.64.md for measured server constraints and the testing checklist. This does not introduce commands into Fast Place or promise every unsupported orientation is accepted by the server.

# Cinnamatica 0.3.63

- Preserve the newer public-main Debug target readout, session-derived item routes, dropper prediction and stateless-block placement fixes (through public commit 460199c6d), alongside this repair.

- Resolve registered item-form blocks even when their inventory stack advertises no block runtime ID. Add checked glow-berry, sweet-berry and pitcher-pod routes.
- Correct sixteen-step standing sign/banner rotation, bed admission, hopper outlets, hanging-sign sneak selection, and the measured facing rules for bookshelves, grindstones, bells, beehives, campfires and calibrated sensors. Preserve bone/hay axis properties.
- Allow replaceable vegetation and water destinations. Build snow/pickle/candle stacks one item at a time. In Survival, offer dirt for farmland/path guides and label that interim soil as wrong state.
- Render beds, banners, heads, pots, conduits and bell bodies using native entity models. Entity ghosts now follow grid brightness/tint; add shulker outlines. Keep independently visible door halves meshed and remove slope depth bias that can bury thin vine/lichen planes behind real supports.
- Correct the measured one-cell skull offset for V2 air clicks. Keep server-required support constraints; a packet cannot make every attachment legal in empty air.
- See `BLOCK-BUGS-0.3.63.md` for evidence, remaining limitations and the in-world checklist. Native compilation, the production-module registry/rule probe and 104 guest tests passed during development; live GPU appearance and the complete integrated placement matrix still require testing with this client.

# Cinnamatica 0.3.62

- Fix guest restarts while loading schematics with large palettes. Container-highlight identifiers and old-list cleanup are processed incrementally, with publication on a separate frame, instead of sorting hundreds of identifiers after counting the guide.
- Bound Materials name preparation and palette matching so panel serialization has enough fuel. Large lists finish preparing without restarting the mod or closing the menu.
- Keep the whole retained hologram renderer and existing imported library format unchanged.
- Verified with the reported 23101 schematic in the actual WASM host at its normal frame limit: full grid submitted, more than 800 highlight identifiers published, Materials rows populated, and over 4,000 callbacks without recovery. The probe simulates native mesh-ready feedback; live GPU appearance is not verified by it. Also covered by 97 guest unit tests, including a 1,024-material preparation regression.

# Cinnamatica 0.3.61

- Remove the independent 32 KiB decoded-palette limit. Block-state descriptions and cell data now share the existing library-entry capacity, in both the importer and guest decoder. The fixed library slot and existing imported libraries stay compatible.
- Raise the importer's input and gzip-decoded byte allowance from 8 MiB to 64 MiB. These are distinct from encoded palette size and schematic volume.
- Keep bounded library/component storage, 1,024 palette states, 128-block dimensions and 400,000 bounding-box cells. This is not unlimited Litematica-size support; Litematica's practical memory limits are not equivalent to this client's fixed embedded library.

# Cinnamatica 0.3.60

Everything from 0.3.59, plus:

- **Placed and broken blocks reach the hologram sooner.** The mod gets 1,000,000 fuel a frame, and the check that notices a block placed or broken near you used to run late in the frame, after Fast Place and the section checks had spent part of it. It was skipped whenever less than 650,000 was left, and the ghost's update at the end of the frame needed 400,000 more, so on a busy frame a change simply waited. Now:
  - The check runs **first** in the frame, so it is never starved, and Fast Place decides on what the world holds now, not on what it held a few frames ago.
  - Its comparison is far cheaper. It used to rebuild a block id for every one of the 4,096 cells it watches, then compare them one by one; it now compares whole runs of 64 cells with one test each and looks closer only at the runs that differ. The same goes for the cells that both the old and the new box hold when you walk and the box moves. A test checks it against the old cell-by-cell answer over many random changes, unloaded cells, palette changes and box moves.
  - The lookup that decides what a cell's block means no longer uses the standard hash, which cost several times more fuel than the lookup itself.
  - The ghost's edits go to the game right after the check queues them, not at the end of the frame, and the end-of-frame send needs 300,000 left instead of 400,000. The outline redraw needs 500,000 instead of 700,000.

Verified: the mod's unit tests (96), the mod's real WASM build compiles (checked with a separate Rust 1.100 toolchain, which also now catches errors that only show in the WASM build). The full client was not built here. Not tried in the game: everything above.

---

# Cinnamatica 0.3.59

Everything from 0.3.57, plus:

- **A double chest gets one outline round both halves**, not one frame per half. Two halves of the same kind facing the same way, side by side, share one box while both are still missing. If one half is already placed, the other keeps its own frame.
- **The section check cannot be starved.** 0.3.57 made it wait for 1.5 times what a check cost. A mod that is always busy might never reach that, so sections would never be re-checked. After 24 frames in a row where it was held back, it uses the old fixed limit for one check.

Verified: the mod's unit tests (93, with new ones for the double chest frame and the fallback gate). The mod's WASM file and the full client were not built here. Not tried in the game: everything above.


# Cinnamatica 0.3.69 — iOS port

- Add iOS-only Build touch menu control, touch Close, interpreter-backed personal mod execution, and the matching bundled guest.
- Share the bounded schematic converter/library writer with the native iOS Files importer, preserving existing library data and grants on app updates.
- Keep Windows/Android menu input unchanged. Use Metal and existing iOS sandbox/lifecycle support. See builder/ios/PORT-PLAN.md for device acceptance and remaining platform limitations.
- Activate iOS HUD buttons on finger-down, retain activations refused during suspended callbacks, and reuse the panel layout on later opens. Native Close/menu controls already route their touch-generated pointer press. Use procedural mod-button backgrounds instead of resource-pack jump textures. Native regression tests are added; device acceptance remains pending.
- Add the iOS Touch tab with saved switches for 15 HUD actions, reserving the existing 16 touch slots for this mod on iOS. Other platforms retain their previous limit.
- Handle iOS Close directly in native input; do not refresh a panel after a guest Close event. Import remains in Settings > Mods and is removed from the in-game iOS Library tab.
- Keep retained geometry while prioritizing repeat-enabled placement targets over background tile work. Avoid rebuilding the HUD button list every callback. Device performance and touch acceptance remain unverified for this revision.
