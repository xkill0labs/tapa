{
  description = "it turns typing into pretty bars. that's it :)";
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";
  };

  outputs = { self, nixpkgs }:
    let
      systems = [ "x86_64-linux" "aarch64-linux" ];
      forAllSystems = nixpkgs.lib.genAttrs systems;
    in
    {
      packages = forAllSystems (system: let
        tapa = nixpkgs.legacyPackages.${system}.callPackage
          ./package/nix/package.nix { };
      in {
        inherit tapa;
        default = tapa;
      });

      apps = forAllSystems (system: {
        default = {
          type = "app";
          program = "${self.packages.${system}.tapa}/bin/tapa";
        };
      });
    };
}
