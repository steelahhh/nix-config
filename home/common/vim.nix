{ pkgs, lib, ... }:
{
  home.file.".ideavimrc".source = ./idea.vimrc;

  # LazyVim: lazy.nvim fetches plugins at runtime; lazy-lock.json stays writable in ~/.config/nvim
  xdg.configFile."nvim/lua".source = ./nvim/lua;

  programs.neovim = {
    enable = true;
    defaultEditor = true;
    viAlias = true;
    vimAlias = true;
    withRuby = false;
    withPython3 = false;
    initLua = ''require("config.lazy")'';
    extraPackages = [
      pkgs.beamPackages.expert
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
  };
}
