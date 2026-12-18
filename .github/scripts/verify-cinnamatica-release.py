"""Check matching release packages before they can reach the public release."""
import plistlib
import re
import shutil
import struct
import subprocess
import sys
import zipfile
from pathlib import Path


def require(condition, note):
    if not condition:
        raise RuntimeError(note)


def read_prefix(path, size):
    with path.open("rb") as file:
        return file.read(size)


def safe_archive(archive, label):
    names = archive.namelist()
    require(len(names) == len(set(names)), f"{label}: duplicate ZIP member")
    for name in names:
        path = name.replace("\\", "/")
        require(not path.startswith("/") and ".." not in path.split("/"), f"{label}: unsafe ZIP path")
        normalized = path.lower().strip("/")
        require(not re.search(r"(?:^|/)(?:assets/compiled|assets/bedrock-samples|\.local|\.git|\.env)(?:/|$)", normalized),
                f"{label}: private assets/settings in package: {name}")
        require(not normalized.endswith((".keystore", ".jks", ".pfx", ".p12")),
                f"{label}: private key material in package: {name}")
    require(archive.testzip() is None, f"{label}: damaged archive")
    return names


def main():
    root, out = map(Path, sys.argv[1:3])
    version = sys.argv[3]
    allow_unsigned = sys.argv[4:] == ["--allow-unsigned-android"]
    require(not sys.argv[4:] or allow_unsigned, "Unknown release validation option")
    require(re.fullmatch(r"\d+\.\d+\.\d+", version), "Not a numeric release version")
    packages = [
        ("cinnamatica-android-arm64", f"Cinnamatica-{version}-arm64-v8a.apk"),
        ("cinnamatica-windows-x64", f"Cinnamatica-v{version}-windows-x64-setup.exe"),
        ("cinnamatica-windows-x64", f"Cinnamatica-v{version}-windows-x64.zip"),
        ("cinnamatica-linux-x86_64", f"Cinnamatica-{version}-x86_64.AppImage"),
        ("cinnamatica-linux-x86_64", f"cinnamatica_{version}_amd64.deb"),
        ("cinnamatica-ios-unsigned", f"Cinnamatica-{version}-unsigned.ipa"),
    ]
    android, installer, windows, image, deb, ios = [root / subdir / name for subdir, name in packages]
    signed_android_name = android.name
    if allow_unsigned:
        android = root / "cinnamatica-android-signing-required/aligned.apk"
    for path in [android, installer, windows, image, deb, ios]:
        require(path.is_file() and path.stat().st_size > 1024, f"Missing or empty {path}")
    with zipfile.ZipFile(android) as apk:
        names = safe_archive(apk, android.name)
        require("AndroidManifest.xml" in names and "classes.dex" in names, "APK missing manifest or dex")
        require(any(n.startswith("lib/arm64-v8a/") and n.endswith(".so") for n in names), "APK lacks arm64 libs")
    require(read_prefix(installer, 2) == b"MZ", "Windows installer is not a PE executable")
    with zipfile.ZipFile(windows) as portable:
        names = safe_archive(portable, windows.name)
        require("Cinnamatica.exe" in names, "Windows portable ZIP lacks the launcher")
        stamp = next(n for n in names if n.replace("\\", "/").endswith("App/builder-version.txt"))
        require(portable.read(stamp).decode().strip() == version, "Windows packaged version mismatch")
    image_header = read_prefix(image, 20)
    require(image_header.startswith(b"\x7fELF") and image_header[8:11] == b"AI\x02"
            and struct.unpack_from("<H", image_header, 18)[0] == 62, "Linux AppImage is not x86_64 type 2")
    for field, expected in [("Package", "cinnamatica"), ("Version", version), ("Architecture", "amd64")]:
        got = subprocess.check_output(["dpkg-deb", "-f", deb, field], text=True).strip()
        require(got == expected, f"Linux package {field}: {got} != {expected}")
    with zipfile.ZipFile(ios) as ipa:
        names = safe_archive(ipa, ios.name)
        path = "Payload/Cinnamatica.app/"
        info = plistlib.loads(ipa.read(path + "Info.plist"))
        require(info["CFBundleIdentifier"] == "app.cinnamatica.client", "Unexpected iOS bundle identity")
        require(info["CFBundleShortVersionString"] == version and info["CFBundleVersion"] == version, "iOS version mismatch")
        with ipa.open(path + info["CFBundleExecutable"]) as exe:
            require(struct.unpack("<II", exe.read(8)) == (0xFEEDFACF, 0x0100000C), "iOS executable is not arm64")
        require(path + "local/builder/schematica-guest-template.bin" in names, "iOS lacks schematic support")
    out.mkdir(exist_ok=False)
    for path in [installer, windows, image, deb, ios]:
        shutil.copyfile(path, out / path.name)
    android_name = signed_android_name.removesuffix(".apk") + "-unsigned.apk" if allow_unsigned else signed_android_name
    shutil.copyfile(android, out / android_name)
    if not allow_unsigned:
        certificate = android.parent / "android-certificate-sha256.txt"
        require(certificate.is_file(), "Android signing fingerprint is missing")
        fingerprint = certificate.read_text().strip()
        require(fingerprint in {
            "82010735612cdc7c024a9e303459e741d6ffc8588a28f63360db1e8b33a7166b",
            "8357f2ef543498f660e4a8df53490fe1b195a040fe960219ddb27d79e41259bb",
        }, "Android signing fingerprint is unrecognized")
        shutil.copyfile(certificate, out / certificate.name)
    notice = ios.parent / "ASSETS-REQUIRED.txt"
    require(notice.is_file(), "Public IPA is missing its asset preparation notice")
    shutil.copyfile(notice, out / "iOS-ASSETS-REQUIRED.txt")


if __name__ == "__main__":
    main()
