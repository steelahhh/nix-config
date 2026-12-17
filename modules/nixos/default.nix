{ pkgs, inputs, ... }:
{
  imports = [
    ../common
    ./niri.nix
    ./gaming.nix
    ./flatpak.nix
  ];

  fonts.packages = [
    pkgs.inter
    pkgs.nerd-fonts.symbols-only
    pkgs.noto-fonts
  ];

  environment.systemPackages = with pkgs; [
    git
    unzip

    helium

    ghostty
    calibre

    nicotine-plus
    beets
    rhythmbox
    picard

    nwg-look

    catppuccin-cursors.mochaDark

    proton-vpn

    kdePackages.dolphin
    kdePackages.dolphin-plugins
    pavucontrol

    openrazer-daemon
    lenovo-legion
    linuxKernel.packages.linux_zen.lenovo-legion-module

    gparted

    pi-coding-agent
    opencode

    (python3.withPackages (
      ps: with ps; [
        jinja2
        numpy
        pillow
        psutil
        pyyaml
        regex
        requests
        tqdm
      ]
    ))
    huggingface-cli
    atomic-engine
    llama-swap
    qwen-code
    inputs.llm-agents.packages.${pkgs.stdenv.hostPlatform.system}.kimi-code

    inputs.tide.packages.${pkgs.stdenv.hostPlatform.system}.default
  ];

  nix.settings = {
    extra-substituters = [ "https://cache.numtide.com" ];
    extra-trusted-public-keys = [
      "niks3.numtide.com-1:DTx8wZduET09hRmMtKdQDxNNthLQETkc/yaX7M4qK0g="
    ];
  };

  programs.zsh.enable = true;
  services.gvfs.enable = true;

  programs.localsend = {
    enable = true;
    openFirewall = true;
  };
}
