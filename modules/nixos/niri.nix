{ pkgs, ... }:
let
  catppuccinSddm = pkgs.catppuccin-sddm.override {
    flavor = "mocha";
    accent = "mauve";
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

  environment.etc."nvidia/nvidia-application-profiles-rc.d/50-limit-free-buffer-pool-in-wayland-compositors.json".text =
    builtins.toJSON {
      rules = [
        {
          pattern = {
            feature = "procname";
            matches = "niri";
          };
          profile = "Limit Free Buffer Pool On Wayland Compositors";
        }
      ];
      profiles = [
        {
          name = "Limit Free Buffer Pool On Wayland Compositors";
          settings = [
            {
              key = "GLVidHeapReuseRatio";
              value = 0;
            }
          ];
        }
      ];
    };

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
