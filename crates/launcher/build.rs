use std::{env, fs, path::Path};

fn main() {
    let manifest = Path::new(&env::var("CARGO_MANIFEST_DIR").expect("launcher manifest path"))
        .join("../../builder/schematica/Cargo.toml");
    println!("cargo:rerun-if-changed={}", manifest.display());
    let contents = fs::read_to_string(manifest).expect("read Cinnamatica release manifest");
    let version = contents
        .lines()
        .map(str::trim)
        .skip_while(|line| *line != "[workspace.package]")
        .skip(1)
        .take_while(|line| !line.starts_with('['))
        .filter_map(|line| line.split_once('='))
        .find(|(key, _)| key.trim() == "version")
        .and_then(|(_, value)| value.trim().strip_prefix('"')?.strip_suffix('"'))
        .expect("Cinnamatica release manifest has workspace.package.version");
    assert!(
        version.split('.').count() == 3
            && version
                .split('.')
                .all(|part| !part.is_empty() && part.bytes().all(|byte| byte.is_ascii_digit())),
        "Cinnamatica release version must be numeric major.minor.patch"
    );
    println!("cargo:rustc-env=CINNAMATICA_PRODUCT_VERSION={version}");
}
