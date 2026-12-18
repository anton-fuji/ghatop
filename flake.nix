{
  description = "ghatop — GitHub Actions and pull requests in your terminal";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  outputs = { self, nixpkgs }:
    let
      eachSystem = nixpkgs.lib.genAttrs [
        "aarch64-darwin" "x86_64-darwin" "aarch64-linux" "x86_64-linux"
      ];
    in {
      packages = eachSystem (system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
          inherit (pkgs) lib;
          # The pinned nixpkgs still ships Go 1.27.4. Drop the override
          # once its default toolchain meets the go.mod minimum.
          go = if lib.versionAtLeast pkgs.go.version "1.27.5" then pkgs.go
            else pkgs.go.overrideAttrs {
              version = "1.27.5";
              src = pkgs.fetchurl {
                url = "https://go.dev/dl/go1.27.5.src.tar.gz";
                sha256 = "72b8bac669666b1a72706f0703babf8936f316183afd4cdc479adb2a59b34779";
              };
            };
          buildGoModule = pkgs.buildGoModule.override { inherit go; };
        in {
          default = buildGoModule {
            pname = "ghatop";
            version = "unstable-${self.shortRev or "local"}";
            src = lib.fileset.toSource {
              root = ./.;
              fileset = lib.fileset.unions [
                ./go.mod ./go.sum ./cmd ./internal ./review ./reviewui ./screen ./schemas ./examples/themes
              ];
            };
            vendorHash = "sha256-QE/EwVzMqUO24ZAl0WBibGx6x0kNo1AUTZtfnQvX50k=";
            subPackages = [ "cmd/ghatop" ];
            ldflags = [ "-s" "-w" "-X=main.releaseVersion=dev-${self.shortRev or "local"}" ];
            meta = {
              description = "Monitor GitHub Actions and inspect CI failures in the terminal";
              homepage = "https://github.com/anton-fuji/ghatop";
              license = lib.licenses.mit;
              mainProgram = "ghatop";
            };
          };
        });
    };
}
