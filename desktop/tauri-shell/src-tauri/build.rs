fn main() {
    let target = std::env::var("TARGET").expect("Cargo TARGET is required");
    let suffix = if target.contains("windows") {
        ".exe"
    } else {
        ""
    };
    let path = std::path::PathBuf::from(std::env::var_os("CARGO_MANIFEST_DIR").unwrap())
        .join("binaries")
        .join(format!("caatv-server-{target}{suffix}"));
    assert!(
        path.is_file(),
        "Missing {}. Run npm run prepare:sidecar in desktop/tauri-shell before compiling.",
        path.display()
    );
    println!("cargo:rerun-if-changed={}", path.display());
    println!("cargo:rustc-env=CAATV_SIDECAR_PATH={}", path.display());
    tauri_build::build()
}
