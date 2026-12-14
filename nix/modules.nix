{ self, ... }:
let
  # The same options work in NixOS and Home Manager; only the list differs.
  hydectlModule =
    packageList:
    { config, lib, pkgs, ... }:
    let
      cfg = config.programs.hydectl;
    in
    {
      options.programs.hydectl = {
        enable = lib.mkEnableOption "hydectl";
        package = lib.mkOption {
          type = lib.types.package;
          default = self.packages.${pkgs.stdenv.hostPlatform.system}.default;
          defaultText = lib.literalExpression "hydectl.packages.\${system}.default";
          description = "The hydectl package to install.";
        };
      };

      config = lib.mkIf cfg.enable (packageList cfg.package);
    };
in
{
  flake = {
    modules.nixos.hydectl = hydectlModule (package: {
      environment.systemPackages = [ package ];
    });
    modules.homeManager.hydectl = hydectlModule (package: {
      home.packages = [ package ];
    });

    nixosModules.default = self.modules.nixos.hydectl;
    homeModules.default = self.modules.homeManager.hydectl;
  };
}
