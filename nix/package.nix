{ self, ... }:
let
  version = self.shortRev or self.dirtyShortRev or "dev";
  build = pkgs: pkgs.callPackage ./_package.nix { inherit version; };
in
{
  perSystem =
    { pkgs, self', ... }:
    {
      packages = {
        hydectl = build pkgs;
        default = self'.packages.hydectl;
      };
      checks.hydectl = self'.packages.hydectl;
    };

  # For consumers that want hydectl built with their own nixpkgs.
  flake.overlays.default = final: _prev: { hydectl = build final; };
}
