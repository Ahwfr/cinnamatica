# Cinnamatica for iOS (experimental)

Cinnamatica for iOS is published: `Cinnamatica-4.0.0-unsigned.ipa` is attached to the
[4.0.0 release](https://github.com/Ahwfr/cinnamatica/releases/tag/cinnamatica-v4.0.0). Its checksum is in `SHA256SUMS.txt` there.

## Installing

The public IPA excludes Minecraft assets. [Add your own matching prepared assets](../../docs/ios.md#add-your-assets) before signing.

- The IPA is **unsigned**. Install it by **sideloading**: a sideloading tool signs it with your own Apple ID and puts it on your device.
- It also works on a **jailbroken** device in principle, but that has **not been tested**.

## Known limits

- Cinnamatica can create experimental flat worlds. They default to private offline play; enable Multiplayer game and sign into Xbox to host for friends. See [iOS world testing](OFFLINE-WORLDS.md). BDS, world imports, vanilla terrain, and direct-IP LAN discovery remain unsupported on iOS.
- Sometimes you cannot join worlds or servers.

The [platform packaging and launcher files](../../packaging/ios) come from Cinnabar. See the [platform notes](../../docs/PORTING.md) for verification status.
