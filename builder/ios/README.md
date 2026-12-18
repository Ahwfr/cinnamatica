# Cinnamatica for iPhone and iPad (experimental)

Requires an arm64 device with iOS or iPadOS 17 or newer.

## Install 4.0.0

1. Download the [unsigned IPA](https://github.com/Ahwfr/cinnamatica/releases/download/cinnamatica-v4.0.0/Cinnamatica-4.0.0-unsigned.ipa) from the [4.0.0 release](https://github.com/Ahwfr/cinnamatica/releases/tag/cinnamatica-v4.0.0). Verify it with `SHA256SUMS.txt` on the release page.
2. The public IPA does **not** include Minecraft assets. [Prepare your own matching assets and add them to the IPA](https://github.com/Ahwfr/cinnamatica/blob/cinnamatica-v4.0.0/docs/ios.md#add-your-assets) before signing.
3. [Sign and sideload the resulting IPA](https://github.com/Ahwfr/cinnamatica/blob/cinnamatica-v4.0.0/docs/ios.md). Back up your worlds before updating an existing install.

## Local worlds and Xbox Friends

4.0.0 can create and save experimental flat worlds without JIT. They start offline by default. To invite Xbox friends over the internet, sign in to Xbox and enable **Multiplayer game** on the world.

These experimental worlds do not support vanilla terrain generation, importing existing saves, or direct-IP LAN discovery. Some joins to other worlds or servers may still fail. See the [4.0.0 world testing guide](https://github.com/Ahwfr/cinnamatica/blob/cinnamatica-v4.0.0/builder/ios/OFFLINE-WORLDS.md) for details.
