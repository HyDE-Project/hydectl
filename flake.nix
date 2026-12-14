{
  description = "hydectl, a command line tool for HyDE";

  # Inputs are pinned by tack (.tack/pins.toml), so there is no flake.lock.
  # Every file under ./nix is a flake-parts module, imported by import-tree.
  # Paths containing "/_" are skipped.
  outputs =
    { self, ... }@args:
    let
      inputs = (import ./.tack) { overrides = args.tackOverrides or { }; } // {
        inherit self;
      };
    in
    inputs.flake-parts.lib.mkFlake { inherit inputs; } (inputs.import-tree ./nix);
}
