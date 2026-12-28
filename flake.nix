{
  description = "A lazygit-style TUI for Toggl Track";

  inputs.nixpkgs.url = "https://channels.nixos.org/nixpkgs-unstable/nixexprs.tar.xz";

  outputs =
    { self, nixpkgs }:
    let
      inherit (nixpkgs) lib;
      # nixpkgs dropped x86_64-darwin in 26.11.
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];
    in
    {
      packages = lib.genAttrs systems (system: {
        default = nixpkgs.legacyPackages.${system}.buildGoModule {
          pname = "lazytoggl";
          version = "0-unstable-${self.shortRev or self.dirtyShortRev or "dirty"}";

          src = lib.fileset.toSource {
            root = ./.;
            fileset = lib.fileset.unions [
              ./go.mod
              ./go.sum
              ./main.go
              ./internal
            ];
          };

          # Changes with go.mod/go.sum: set to lib.fakeHash, run `nix build`,
          # and copy the hash it reports.
          vendorHash = "sha256-qvocSTJgIX13Kodk2WqnLkP+bZK8qiMVgoJ6ZNZ1ZqA=";

          # The API client tests listen on localhost.
          __darwinAllowLocalNetworking = true;

          meta = {
            description = "A lazygit-style TUI for Toggl Track";
            homepage = "https://github.com/KorboCoder/lazytoggl";
            mainProgram = "lazytoggl";
          };
        };
      });
    };
}
