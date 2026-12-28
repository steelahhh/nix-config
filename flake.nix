{
  description = "Lazy way to do dotfiles";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

    helium-flake = {
      url = "github:oxcl/nix-flake-helium-browser";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    nix-darwin = {
      url = "github:LnL7/nix-darwin/master";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    home-manager = {
      url = "github:nix-community/home-manager";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    agenix = {
      url = "github:ryantm/agenix";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    mac-app-util = {
      url = "github:hraban/mac-app-util";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    nixos-hardware.url = "github:NixOS/nixos-hardware/master";
    catppuccin.url = "github:catppuccin/nix";
    nix-flatpak.url = "github:in-a-dil-emma/declarative-flatpak/latest";
    # no nixpkgs follows, so numtide's binary cache matches
    llm-agents.url = "github:numtide/llm-agents.nix";

    tide = {
      url = "github:steelahhh/tide";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    vpn-confinement.url = "github:Maroka-chan/VPN-Confinement";

    disko = {
      url = "github:nix-community/disko";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs =
    {
      agenix,
      catppuccin,
      helium-flake,
      home-manager,
      mac-app-util,
      nix-flatpak,
      nixos-hardware,
      nixpkgs,
      ...
    }@inputs:
    {
      darwinConfigurations."ignis" = inputs.nix-darwin.lib.darwinSystem {
        specialArgs = {
          self = inputs.self;
          inherit inputs;
        };
        modules = [
          mac-app-util.darwinModules.default
          home-manager.darwinModules.home-manager
          {
            home-manager.useGlobalPkgs = true;
            home-manager.useUserPackages = true;
            home-manager.backupFileExtension = "bkp";
            home-manager.extraSpecialArgs = { inherit inputs; };
            home-manager.sharedModules = [
              mac-app-util.homeManagerModules.default
              agenix.homeManagerModules.default
            ];
          }
          ./modules/darwin
          ./hosts/darwin
        ];
      };

      nixosConfigurations."nixie" = nixpkgs.lib.nixosSystem {
        system = "x86_64-linux";
        specialArgs = {
          self = inputs.self;
          inherit inputs;
          username = "sasha";
        };
        modules = [
          {
            nixpkgs.overlays = [
              helium-flake.overlays.default
              (final: prev: {
                localsend = prev.symlinkJoin {
                  name = "localsend-${prev.localsend.version}-zlib-fix";
                  paths = [ prev.localsend ];
                  nativeBuildInputs = [ prev.makeWrapper ];
                  postBuild = ''
                    wrapProgram $out/bin/localsend_app \
                      --prefix LD_LIBRARY_PATH : ${prev.lib.makeLibraryPath [ prev.zlib ]}
                  '';
                };
              })
              # spdx/language-docker bounds predate GHC 9.12's Cabal-syntax 3.14/time 1.14; drop until nixpkgs catches up.
              (final: prev: {
                haskellPackages = prev.haskellPackages.override {
                  overrides = hfinal: hprev: {
                    spdx = final.haskell.lib.compose.doJailbreak hprev.spdx;
                    language-docker = final.haskell.lib.compose.doJailbreak hprev.language-docker;
                  };
                };
                atomic-engine = final.callPackage ./pkgs/atomic-engine { };
                # pythonMetadataCheckPhase finds no package metadata; drop until nixpkgs fixes the package.
                lenovo-legion = prev.lenovo-legion.overrideAttrs (old: { dontCheckPythonMetadata = true; });
              })
            ];
          }
          nix-flatpak.nixosModules.default
          home-manager.nixosModules.default
          {
            home-manager.useGlobalPkgs = true;
            home-manager.useUserPackages = true;
            home-manager.backupFileExtension = "bkp";
            home-manager.extraSpecialArgs = { inherit inputs; };
            home-manager.sharedModules = [
              agenix.homeManagerModules.default
              catppuccin.homeModules.catppuccin
            ];
          }
          nixos-hardware.nixosModules.lenovo-legion-16ach6h-nvidia
          ./hosts/nixos
          ./modules/nixos
        ];
      };

      nixosConfigurations."homeserver" = nixpkgs.lib.nixosSystem {
        system = "x86_64-linux";
        specialArgs = {
          username = "sasha";
        };
        modules = [
          agenix.nixosModules.default
          inputs.disko.nixosModules.disko
          inputs.vpn-confinement.nixosModules.default
          ./hosts/homeserver
        ];
      };

      packages.x86_64-linux.wall = nixpkgs.legacyPackages.x86_64-linux.callPackage ./pkgs/wall { };
      packages.x86_64-linux.soularr-go = nixpkgs.legacyPackages.x86_64-linux.callPackage ./pkgs/soularr-go { };
      packages.x86_64-linux.novarr = nixpkgs.legacyPackages.x86_64-linux.callPackage ./pkgs/novarr { };
      packages.x86_64-linux.atomic-engine =
        let
          cudaPkgs = import nixpkgs {
            system = "x86_64-linux";
            config.allowUnfree = true;
          };
        in
        cudaPkgs.callPackage ./pkgs/atomic-engine { };
      packages.x86_64-linux.atomic-engine-src =
        let
          cudaPkgs = import nixpkgs {
            system = "x86_64-linux";
            config.allowUnfree = true;
          };
          source = cudaPkgs.callPackage ./pkgs/atomic-engine/source.nix { };
        in
        cudaPkgs.runCommandLocal "atomic-engine-src" { } ''
          mkdir -p $out
          cp -r ${source}/. $out
          chmod -R u+w $out
        '';
      packages.aarch64-darwin.wall = nixpkgs.legacyPackages.aarch64-darwin.callPackage ./pkgs/wall { };

      checks =
        let
          rules = import ./secrets/secrets.nix;
          secretFiles = builtins.readDir ./secrets;
          ageFiles = builtins.sort builtins.lessThan (
            builtins.attrNames (
              nixpkgs.lib.filterAttrs (
                name: type: type == "regular" && nixpkgs.lib.hasSuffix ".age" name
              ) secretFiles
            )
          );
          ruleNames = builtins.sort builtins.lessThan (builtins.attrNames rules);
          recipients = builtins.concatLists (
            nixpkgs.lib.mapAttrsToList (_: rule: rule.publicKeys) rules
          );
        in
        assert nixpkgs.lib.assertMsg (ageFiles == ruleNames) "secrets/*.age must match secrets.nix rule keys one-to-one";
        assert nixpkgs.lib.assertMsg (builtins.all (key: nixpkgs.lib.hasPrefix "age1pq1" key) recipients) "all age recipients must be post-quantum age1pq1 keys";
        nixpkgs.lib.genAttrs [
          "x86_64-linux"
          "aarch64-darwin"
        ] (
          system:
          let
            pkgs = nixpkgs.legacyPackages.${system};
          in
          (
            {
              secrets-pq = pkgs.runCommand "secrets-pq" { nativeBuildInputs = [ pkgs.age pkgs.jq ]; } ''
              ${
                nixpkgs.lib.concatStringsSep "\n" (
                  nixpkgs.lib.mapAttrsToList (
                    name: rule:
                    let
                      secretPath = ./secrets + "/${name}";
                      expectedArmor = if (rule.armor or false) then "true" else "false";
                      expectedRecipients = toString (builtins.length rule.publicKeys);
                    in
                    ''
                      age-inspect --json ${secretPath} | jq -e '
                        [.stanza_types[] | select(endswith("-grease") | not)] as $stanzaTypes
                        | .postquantum == "yes"
                          and .armor == ${expectedArmor}
                          and ($stanzaTypes | length) == ${expectedRecipients}
                          and all($stanzaTypes[]; . == "mlkem768x25519")
                      '
                    ''
                  ) rules
                )
              }
              touch "$out"
            '';
            }
            // (nixpkgs.lib.optionalAttrs (system == "x86_64-linux") {
              soularr-go = pkgs.callPackage ./pkgs/soularr-go { };
              novarr = pkgs.callPackage ./pkgs/novarr { };
            })
          )
        );
    };
}
