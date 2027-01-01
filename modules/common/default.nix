{ pkgs, inputs, ... }:
{
  nix.settings.experimental-features = [
    "nix-command"
    "flakes"
  ];
  nixpkgs.config.allowUnfree = true;

  environment.variables = {
    EDITOR = "emacs";
    VISUAL = "emacs";
  };

  environment.systemPackages = [
    pkgs.jq
    pkgs.emacs-nox
    pkgs.hyfetch
    pkgs.nixd
    pkgs.nixfmt
    pkgs.home-manager
    pkgs.git-machete
    pkgs.zulu21
    pkgs.go
    pkgs.beamPackages.erlang
    pkgs.beamPackages.elixir
    pkgs.gleam
    pkgs.beamPackages.rebar3
    pkgs.tokei
    pkgs.gh
    pkgs.ruby
    pkgs.nh
    pkgs.nodejs
    pkgs.eza
    pkgs.bat
    pkgs.zoxide
    pkgs.ripgrep
    pkgs.yazi
    pkgs.delta
    pkgs.glow
    pkgs.uv
    pkgs.opencode
    pkgs.pi-coding-agent
    inputs.llm-agents.packages.${pkgs.stdenv.hostPlatform.system}.omp
    inputs.llm-agents.packages.${pkgs.stdenv.hostPlatform.system}.qmd
  ];

  fonts.packages = [
    pkgs.monaspace
    pkgs.nerd-fonts.monaspice
    pkgs.ioskeley-mono.standard
  ];

}
