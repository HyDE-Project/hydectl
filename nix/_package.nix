{
  lib,
  buildGoModule,
  version ? "dev",
}:
buildGoModule {
  pname = "hydectl";
  inherit version;

  # Only what the build reads, so editing docs or Nix files does not rebuild it.
  src = lib.fileset.toSource {
    root = ../.;
    fileset = lib.fileset.unions [
      ../cmd
      ../internal
      ../main.go
      ../go.mod
      ../go.sum
    ];
  };

  vendorHash = "sha256-jKOE/7ayBc9lTPf8vxYUA+sFj8KeSrYuQVJNC633dYo=";
  proxyVendor = true;

  ldflags = [ "-X hydectl/cmd.Version=${version}" ];

  meta = {
    description = "Command line tool for HyDE";
    homepage = "https://github.com/ClementBobin/hydectl";
    license = lib.licenses.gpl3Only;
    mainProgram = "hydectl";
    platforms = lib.platforms.linux;
  };
}
