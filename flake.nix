{
  description = "maid - Metric Assisted AI Driven Development";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-26.05";
    # The bd CLI is kept for sync and for the Beads spike; maid itself links
    # the Beads Go library and does not need bd at run time.
    beads.url = "github:gastownhall/beads";
  };

  outputs =
    { self, nixpkgs, beads }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f system nixpkgs.legacyPackages.${system});
    in
    {
      packages = forAllSystems (
        system: pkgs: {
          default = self.packages.${system}.maid;
          maid = pkgs.buildGo127Module {
            pname = "maid";
            version = "0.1.0-dev";
            src = self;
            subPackages = [ "cmd/maid" ];
            vendorHash = "sha256-IZCuvJ8EW1tlyiNmCiAdfjtQdTBbGwFMqdMxGQjTHQ0=";
            # buildGoModule pins GOTOOLCHAIN=local, including for its module
            # download step. Beads needs Go 1.27.3, so allow the toolchain
            # there while keeping the build itself on pkgs.go_1_27.
            overrideModAttrs = _: previous: {
              env = (previous.env or { }) // { GOTOOLCHAIN = "auto"; };
            };
            env.CGO_ENABLED = "1";
            env.CGO_CFLAGS = "-I${pkgs.icu.dev}/include";
            env.CGO_CXXFLAGS = "-I${pkgs.icu.dev}/include";
            env.CGO_LDFLAGS = "-L${pkgs.icu}/lib -licuuc -licui18n -Wl,-rpath,${pkgs.icu}/lib";
            buildInputs = [ pkgs.icu ];
            # The tests need git, go and the Beads library at run time; run
            # them in the dev shell.
            doCheck = false;
            meta = {
              description = "MCP server that guides agents from design to accepted code";
              mainProgram = "maid";
              license = pkgs.lib.licenses.mit;
            };
          };
          bd = beads.packages.${system}.default;
        }
      );

      apps = forAllSystems (
        system: _: {
          default = {
            type = "app";
            program = "${self.packages.${system}.maid}/bin/maid";
          };
        }
      );

      devShells = forAllSystems (
        system: pkgs: {
          default = pkgs.mkShell {
            packages = [
              pkgs.go_1_27
              pkgs.gopls
              pkgs.gotools
              pkgs.golangci-lint
              pkgs.git
              pkgs.python3 # used by test/e2e and spikes/beads
              pkgs.icu.dev # embedded Dolt needs ICU headers at build time
              pkgs.pkg-config
              beads.packages.${system}.default # sync and spikes, not a maid dependency
            ];
            shellHook = ''
              # `go install ./cmd/maid` puts maid in .bin/, which is on PATH here.
              export GOBIN="$PWD/.bin"
              export PATH="$GOBIN:$PATH"
              export CGO_ENABLED=1
              export CGO_CFLAGS="-I${pkgs.icu.dev}/include"
              export CGO_CXXFLAGS="$CGO_CFLAGS"
              export CGO_LDFLAGS="-L${pkgs.icu}/lib -licuuc -licui18n"
              # Print to stderr so `nix develop -c maid mcp` keeps stdout clean for MCP.
              echo "maid dev shell: $(go version | cut -d' ' -f3), bd $(bd version 2>/dev/null | head -n1)" >&2
              echo "build maid with: go install ./cmd/maid" >&2
            '';
          };
        }
      );
    };
}
