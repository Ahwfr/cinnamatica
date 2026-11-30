"""Small packaging fixtures: no game assets, native compilation or network required."""

import importlib.util
import json
from pathlib import Path
import tempfile
import unittest
import zipfile


SPEC = importlib.util.spec_from_file_location("bundle_assets", Path(__file__).with_name("bundle-assets.py"))
BUNDLE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(BUNDLE)


class BundleAssetsTests(unittest.TestCase):
    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory()
        self.addCleanup(self.temporary.cleanup)
        root = Path(self.temporary.name)
        self.local = root / "local"
        self.app = root / "Payload" / "Cinnamatica.app"
        self.manifest = root / "ASSETS-INCLUDED.json"
        self.ipa = root / "test.ipa"
        self.write("assets/compiled/prepared.json", '{"carriers":{"world":{"failed":false}}}')
        self.write("assets/compiled/fixture.mcbea", "fixture carrier")
        self.write(BUNDLE.ASSETS.installed_pack_dir("resource_pack") + "/blocks.json", "{}")
        self.write("config/accounts.json", "private fixture must not ship")

    def write(self, relative, contents):
        path = self.local / relative
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(contents)

    def zip_app(self, omit=None, corrupt=None):
        with zipfile.ZipFile(self.ipa, "w") as archive:
            for path in self.app.rglob("*"):
                if path.is_file():
                    name = path.relative_to(self.app).as_posix()
                    if name != omit:
                        archive.writestr("Payload/Cinnamatica.app/" + name,
                                         b"bad" if name == corrupt else path.read_bytes())

    def test_complete_package_verifies_without_copying_profile(self):
        BUNDLE.stage(self.local, self.app, self.manifest)
        self.zip_app()
        BUNDLE.verify(self.ipa, self.manifest)
        self.assertFalse((self.app / "local/config/accounts.json").exists())
        self.assertEqual(len(json.loads(self.manifest.read_text())["files"]), 3)

    def test_missing_pack_is_rejected(self):
        pack = self.local / BUNDLE.ASSETS.installed_pack_dir("resource_pack") / "blocks.json"
        pack.unlink()
        with self.assertRaises(BUNDLE.ASSETS.AssetError):
            BUNDLE.stage(self.local, self.app, self.manifest)

    def test_unprepared_assets_are_rejected(self):
        self.write("assets/compiled/prepared.json", '{"carriers":{}}')
        with self.assertRaises(BUNDLE.ASSETS.AssetError):
            BUNDLE.stage(self.local, self.app, self.manifest)

    def test_missing_or_corrupt_ipa_asset_is_rejected(self):
        BUNDLE.stage(self.local, self.app, self.manifest)
        name = "local/assets/compiled/fixture.mcbea"
        self.zip_app(omit=name)
        with self.assertRaises(KeyError):
            BUNDLE.verify(self.ipa, self.manifest)
        self.zip_app(corrupt=name)
        with self.assertRaises(BUNDLE.ASSETS.AssetError):
            BUNDLE.verify(self.ipa, self.manifest)


if __name__ == "__main__":
    unittest.main()
