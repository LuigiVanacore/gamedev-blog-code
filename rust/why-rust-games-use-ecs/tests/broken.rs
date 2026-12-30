//! The files in broken/ must not compile, each with the error that the article shows.

use std::process::Command;

fn error_of(file: &str) -> String {
    let out = Command::new("rustc")
        .args([
            "--edition",
            "2024",
            "--emit",
            "metadata",
            "-A",
            "warnings",
            "-o",
        ])
        .arg(std::env::temp_dir().join("broken.rmeta"))
        .arg(format!("{}/broken/{file}", env!("CARGO_MANIFEST_DIR")))
        .output()
        .expect("rustc is not in the PATH");
    assert!(!out.status.success(), "{file} compiles");
    String::from_utf8_lossy(&out.stderr).into_owned()
}

#[test]
fn the_compiler_refuses_them() {
    for (file, code) in [
        ("1_enemy_sees_all.rs", "E0499"),
        ("2_kept_reference.rs", "E0502"),
        ("3_same_list.rs", "E0499"),
    ] {
        let error = error_of(file);
        assert!(error.contains(code), "{file}: {error}");
    }
}
