{
  description = "Flower Power auction clock POC";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = {
    self,
    nixpkgs,
    flake-utils,
  }:
    flake-utils.lib.eachDefaultSystem (system: let
      pkgs = import nixpkgs {inherit system;};
    in {
      devShells.default = pkgs.mkShell {
        packages = with pkgs; [
          nodejs_22
          gnumake
          direnv
          nodePackages.typescript
          nodePackages.typescript-language-server
          nodePackages.prettier
          plantuml
          plantuml-c4

        ];

        shellHook = ''
          echo "Flower Power dev shell loaded. Run: npm install && npm run dev"
        '';
      };
    });
}
