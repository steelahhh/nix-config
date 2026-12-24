{ pkgs, config, inputs, ... }:
{
  imports = [
    ../common.nix
    ./theme.nix
    ./niri
  ];

  home.packages = [
    pkgs.age
    inputs.agenix.packages.${pkgs.stdenv.hostPlatform.system}.default
    pkgs.herdr-core
    pkgs.herdr-desktop
    pkgs.obsidian
  ];

  age.identityPaths = [ "${config.home.homeDirectory}/.config/age/keys-pq.txt" ];
  age.secrets.listenbrainz-token.file = ../../secrets/listenbrainz-token.age;

  # initContent (.zshrc), not sessionVariables: HM guards those with an
  # exported __HM_ZSH_SESS_VARS_SOURCED, so shells spawned from a pre-rebuild
  # parent (long-running zellij server, old panes) silently skip new vars.
  programs.zsh.initContent = ''
    export TIDE_SOURCE="homeserver:/srv/music"
    export LISTENBRAINZ_TOKEN_FILE="${config.age.secrets.listenbrainz-token.path}"
  '';

  programs.rofi = {
    enable = true;
  };

  home.file.".config/beets/config.yaml".source = "${../common/beets.yaml}";
}
