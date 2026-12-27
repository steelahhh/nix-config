{
  config,
  pkgs,
  lib,
  ...
}:
let
  emacsClient = pkgs.writeShellScriptBin "ec" ''
    exec ${config.programs.emacs.finalPackage}/bin/emacsclient -t --alternate-editor="" "$@"
  '';
in
{
  programs.emacs = {
    enable = true;
    package = pkgs.emacs-nox;
    extraPackages = epkgs: [
      epkgs.treesit-grammars.with-all-grammars
    ];
  };

  services.emacs = {
    enable = true;
    client.enable = false;
  };

  launchd.agents.emacs.config.EnvironmentVariables.PATH = lib.mkIf pkgs.stdenv.hostPlatform.isDarwin (
    lib.concatStringsSep ":" [
      "${config.home.profileDirectory}/bin"
      "/run/current-system/sw/bin"
      "/nix/var/nix/profiles/default/bin"
      "/opt/homebrew/bin"
      "/usr/local/bin"
      "/usr/bin"
      "/bin"
      "/usr/sbin"
      "/sbin"
    ]
  );

  xdg.configFile = {
    "doom/init.el".source = ./doom/init.el;
    "doom/config.el".source = ./doom/config.el;
    "doom/packages.el".source = ./doom/packages.el;
  };

  home.activation.installDoomEmacs =
    lib.hm.dag.entryBetween [ "onFilesChange" ] [ "linkGeneration" ]
      ''
        if [ ! -d "${config.xdg.configHome}/emacs/.git" ] && [ ! -d "$HOME/.emacs.d/.git" ]; then
          run ${pkgs.git}/bin/git clone --depth 1 --recurse-submodules \
            https://github.com/doomemacs/doomemacs "${config.xdg.configHome}/emacs"
        fi
      '';

  programs.zsh = {
    initContent = ''
      export EDITOR="ec"
      export VISUAL="ec"
      export PATH="${config.xdg.configHome}/emacs/bin:$PATH"
      export MIX_PATH="${pkgs.beamPackages.hex}/lib/erlang/lib/hex-${pkgs.beamPackages.hex.version}/ebin"
    '';
    shellAliases = {
      e = "ec";
      emacs = "ec";
      doom = "${config.xdg.configHome}/emacs/bin/doom";
    };
  };

  home.file.".ideavimrc".source = ./idea.vimrc;

  home.packages = [
    emacsClient
    pkgs.beamPackages.expert
    pkgs.beamPackages.erlfmt
    pkgs.rubyPackages.solargraph
    pkgs.rubocop
    pkgs.gopls
    pkgs.gotools
    pkgs.gofumpt
    pkgs.gomodifytags
    pkgs.impl
    pkgs.golangci-lint
    pkgs.delve
    pkgs.rust-analyzer
    pkgs.lldb
    pkgs.nixd
    pkgs.vscode-langservers-extracted
    pkgs.yaml-language-server
    pkgs.taplo
    pkgs.marksman
    pkgs.markdownlint-cli2
    pkgs.markdown-toc
    pkgs.prettier
    pkgs.dockerfile-language-server
    pkgs.docker-compose-language-service
    # shortcut: GHC 9.12 bump left spdx/language-docker bounds too tight; drop once nixpkgs builds pkgs.hadolint again
    (pkgs.hadolint.override {
      spdx = pkgs.haskell.lib.doJailbreak pkgs.haskellPackages.spdx;
      language-docker = pkgs.haskell.lib.doJailbreak pkgs.haskellPackages.language-docker;
    })
    pkgs.fd
    pkgs.tree-sitter
  ]
  ++ lib.optional pkgs.stdenv.hostPlatform.isLinux pkgs.gcc;
}
