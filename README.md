# hydectl

CLI too for Hyde.

## Installation

### Using Go

To build from source, make sure Go is installed, then clone the repository and build the project:

```sh
pacman -S --needed go  # or your system's package manager
git clone https://github.com/HyDE-Project/hydectl.git
cd hydectl
make all
```

To install the binary to ~/.local/lib:

```sh
make install
```

### Direct Binary Installation

Alternatively, you can copy the pre-built binary directly:

```sh
cp /bin/hydectl ~/.local/bin/
chmod +x ~/.local/bin/hydectl
```

### Uninstallation

To uninstall the binary:

```sh
make uninstall
```

### Help

```sh
hydectl --help
hydectl [command] --help
```

## Nix

```sh
nix run github:ClementBobin/hydectl -- --help   # run it
nix build                                       # build into ./result
nix develop                                     # dev shell (or `direnv allow`)
```

The flake exposes `packages.default`, `overlays.default`, and a
`programs.hydectl.enable` option through `nixosModules.default` and
`homeModules.default`.

Dependencies are pinned in `.tack/pins.toml`, not in a `flake.lock`, so a flake
that depends on hydectl cannot override them with `follows`. To build hydectl
with your own nixpkgs, use `overlays.default`.

Each file under `nix/` is a flake-parts module. After changing `go.mod` or
`go.sum`, update `vendorHash` in `nix/_package.nix`: set it to `lib.fakeHash`,
run `nix build`, and copy the hash from the error.

## Contributing

Contributions are welcome! Please see our [CONTRIBUTING.md](./CONTRIBUTING.md) file for details on:

- Reporting bugs
- Suggesting enhancements
- Submitting code changes
- Commit message guidelines
- Pull request process
