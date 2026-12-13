{ pkgs, ... }:
let
  catppuccinSddm = pkgs.catppuccin-sddm.override {
    flavor = "mocha";
    accent = "mauve";
    background = "${../../wallpapers/wall1.jpg}";
    font = "MonaspiceKr Nerd Font Mono";
  };
in
{
  programs.niri = {
    enable = true;
    useNautilus = false;
  };

  services.displayManager.sddm = {
    enable = true;
    wayland.enable = true;
    package = pkgs.kdePackages.sddm;
    theme = "${catppuccinSddm}/share/sddm/themes/catppuccin-mocha-mauve";
  };

  environment.systemPackages = [
    pkgs.xwayland-satellite
    pkgs.networkmanagerapplet
    pkgs.xdg-user-dirs
  ];

  services.libinput.enable = true;
  services.upower.enable = true;
  services.accounts-daemon.enable = true;
  services.system76-scheduler.enable = true;
  hardware.bluetooth.enable = true;

  xdg.portal.xdgOpenUsePortal = true;

  qt = {
    enable = true;
    platformTheme = "qt5ct";
  };
}
