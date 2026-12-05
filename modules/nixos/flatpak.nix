{ pkgs, ... }:
let
  # Single-file Flatpak bundle from the desktop app's GitHub release — not on
  # Flathub, so nix-flatpak can't manage it; installed by the activation script.
  # Bump deliberately with the desktop releases (tags desktop-v*).
  aiostreamsDesktop = pkgs.fetchurl {
    url = "https://github.com/Viren070/AIOStreams/releases/download/desktop-v0.25.0/aiostreams-desktop-linux-x64.flatpak";
    hash = "sha256-qafCziTquHgbSDOrNwEMv19dy5t0Exzw1Id+84Fv/2o=";
  };
in
{
  services.flatpak = {
    enable = true;
    runWithoutGui = true;
    remotes = {
      "flathub" = "https://dl.flathub.org/repo/flathub.flatpakrepo";
    };
    packages = [
      "flathub:app/app.zen_browser.zen//stable"
    ];
  };

  # Idempotent: skips when the app is already installed (any origin).
  system.activationScripts.aiostreams-desktop = ''
    if ! ${pkgs.flatpak}/bin/flatpak info io.github.viren070.aiostreams >/dev/null 2>&1; then
      ${pkgs.flatpak}/bin/flatpak install --noninteractive --bundle ${aiostreamsDesktop}
    fi
  '';
}
