// Package the registry CLI as a WASI guest for go:embed.
use std::{
    env, fs,
    path::PathBuf,
    process::{Command, Stdio},
};

fn run(cmd: &mut Command) {
    assert!(
        cmd.status().expect("start build tool").success(),
        "{cmd:?} failed"
    );
}

fn main() {
    for input in [
        "Cargo.lock",
        "Cargo.toml",
        "rust-toolchain.toml",
        "build.rs",
    ] {
        println!("cargo:rerun-if-changed={input}");
    }
    let target = "wasm32-wasip1";
    let out = PathBuf::from(env::var_os("OUT_DIR").unwrap());
    // A separate target directory avoids locking the host Cargo invocation.
    let cargo = env::var_os("CARGO").unwrap();
    run(Command::new(cargo)
        .args([
            "build",
            "--locked",
            "--release",
            "--target",
            target,
            "-p",
            "wasm-tools",
        ])
        .env("CARGO_ENCODED_RUSTFLAGS", "")
        .env("CARGO_TARGET_DIR", out.join("guest")));
    let product = out
        .join("guest")
        .join(target)
        .join("release/wasm-tools.wasm");
    run(Command::new("gzip")
        .args(["-n", "-c"])
        .arg(product)
        .stdout(Stdio::from(
            fs::File::create(out.join("wasm-tools.wasm.gz")).unwrap(),
        )));
}
