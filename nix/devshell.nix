{
  perSystem =
    { pkgs, ... }:
    {
      devShells.default = pkgs.mkShell {
        packages = [
          pkgs.go
          pkgs.gopls
          pkgs.gotools
          pkgs.delve
          pkgs.golangci-lint
          pkgs.goreleaser
          pkgs.gnumake
          pkgs.nixfmt
          pkgs.tack
        ];

        # go.mod names a toolchain; use the one from Nix instead of downloading it.
        GOTOOLCHAIN = "local";
      };
    };
}
