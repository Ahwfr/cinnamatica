# Cinnamatica for iOS (experimental)

Cinnamatica for iOS is published: `Cinnamatica-0.3.69-ios-unsigned.ipa` is attached to the
[0.3.69 release](https://github.com/Ahwfr/cinnamatica/releases/tag/cinnamatica-v0.3.69). Its checksum is in `SHA256SUMS.txt` there.

## Installing

Cloud verification builds exclude game assets. Add your own matching prepared assets with `packaging/ios/add-assets.py` before signing a verification build.

- The IPA is **unsigned**. Install it by **sideloading**: a sideloading tool signs it with your own Apple ID and puts it on your device.
- It also works on a **jailbroken** device in principle, but that has **not been tested**.
- It cannot be on the App Store or TestFlight, because that needs a paid Apple Developer account at $100 a year.

## Known limits

These come from Cinnabar, the client Cinnamatica is built on:

- Experimental builds on the offline-world branch can create flat, single-player saves. See [Offline world testing](OFFLINE-WORLDS.md). BDS and importing existing worlds remain unsupported on iOS.
- Sometimes you cannot join worlds or servers.

The [platform packaging and launcher files](../../packaging/ios) come from Cinnabar. See the [platform notes](../../docs/PORTING.md) for verification status.
