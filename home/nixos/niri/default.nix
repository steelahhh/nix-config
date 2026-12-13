{ pkgs, config, lib, ... }:
let
  wall = pkgs.callPackage ../../../pkgs/wall { };
  lockWallpaper = pkgs.runCommand "wall1-lock.png" { nativeBuildInputs = [ pkgs.imagemagick ]; } ''
    magick ${../../../wallpapers/wall1.jpg} -blur 0x12 -fill black -colorize 25% $out
  '';
in
{
  imports = [ ./waybar.nix ];

  home.packages = with pkgs; [
    awww
    blueman
    brightnessctl
    cliphist
    imv
    libnotify
    playerctl
    polkit_gnome
    swayidle
    swayosd
    wall
    wl-clipboard
  ];

  systemd.user.services.swaync.Install.WantedBy = lib.mkForce [ ];

  catppuccin = {
    fuzzel.enable = true;
    swaylock.enable = true;
    waybar.enable = true;
    swaync = {
      enable = true;
      font = "MonaspiceKr Nerd Font Mono";
    };
    wlogout.enable = true;
  };

  programs.fuzzel = {
    enable = true;
    settings = {
      main = {
        font = "MonaspiceKr Nerd Font Mono:size=12";
        prompt = ">  ";
        width = 42;
        lines = 12;
        horizontal-pad = 18;
        vertical-pad = 14;
        inner-pad = 8;
        border-width = 2;
        border-radius = 10;
      };
    };
  };

  programs.wlogout.enable = true;

  programs.swaylock = {
    enable = true;
    package = pkgs.swaylock-effects;
    settings = {
      image = lockWallpaper;
      scaling = "fill";
      clock = true;
      datestr = "Locked · %a %d";
      timestr = "%H:%M";
      font = "MonaspiceKr Nerd Font Mono";
      indicator = true;
      indicator-radius = 140;
      indicator-thickness = 4;
      ring-color = lib.mkForce "cba6f7";
      inside-color = lib.mkForce "1e1e2ecc";
      show-failed-attempts = true;
    };
  };

  services.swaync.enable = true;
  services.swaync.settings = {
    positionX = "right";
    positionY = "top";
    layer = "overlay";
    control-center-layer = "top";
    control-center-width = 380;
    control-center-margin-top = 8;
    control-center-margin-bottom = 8;
    control-center-margin-right = 8;
    notification-window-width = 360;
    notification-icon-size = 48;
    notification-body-image-height = 120;
    notification-body-image-width = 240;
    timeout = 6;
    timeout-low = 4;
    timeout-critical = 0;
    fit-to-screen = true;
    keyboard-shortcuts = true;
    image-visibility = "when-available";
    transition-time = 200;
    hide-on-clear = true;
    hide-on-action = true;
  };

  home.file.".local/bin/polkit-agent" = {
    text = ''
      #!/bin/sh
      exec ${pkgs.polkit_gnome}/libexec/polkit-gnome-authentication-agent-1
    '';
    executable = true;
  };

  home.file.".local/bin/keep-awake" = {
    text = ''
      #!/bin/sh
      set -eu

      runtime="''${XDG_RUNTIME_DIR:-/run/user/$(id -u)}"
      pidfile="$runtime/keep-awake.pid"

      is_on() {
        [ -f "$pidfile" ] && kill -0 "$(cat "$pidfile")" 2>/dev/null
      }

      start_idle() {
        pkill -x swayidle 2>/dev/null || true
        setsid -f swayidle -w \
          timeout 3600 'swaylock -f' \
          timeout 7200 'systemctl suspend' \
          before-sleep 'swaylock -f' >/dev/null 2>&1
      }

      case "''${1:-status}" in
        status)
          if is_on; then
            printf '{"text":"󰅶","alt":"on","class":"on","tooltip":"Keep awake: on"}'
          else
            rm -f "$pidfile"
            printf '{"text":"󰾪","alt":"off","class":"off","tooltip":"Keep awake: off"}'
          fi
          ;;
        toggle)
          if is_on; then
            kill "$(cat "$pidfile")" 2>/dev/null || true
            rm -f "$pidfile"
            start_idle
          else
            systemd-inhibit --what=idle:sleep:handle-lid-switch \
              --who=keep-awake --why="Keep awake enabled" --mode=block \
              sleep infinity >/dev/null 2>&1 &
            echo $! > "$pidfile"
            pkill -x swayidle 2>/dev/null || true
          fi
          ;;
      esac
    '';
    executable = true;
  };

  xdg.mimeApps = {
    enable = true;
    defaultApplications = {
      "x-scheme-handler/http" = [ "app.zen_browser.zen.desktop" ];
      "x-scheme-handler/https" = [ "app.zen_browser.zen.desktop" ];
      "x-scheme-handler/chrome" = [ "app.zen_browser.zen.desktop" ];
      "text/html" = [ "app.zen_browser.zen.desktop" ];
      "application/x-terminal-emulator" = [ "com.mitchellh.ghostty.desktop" ];
      "x-scheme-handler/terminal" = [ "com.mitchellh.ghostty.desktop" ];
      "text/plain" = [ "dev.zed.Zed.desktop" ];
      "application/x-zerosize" = [ "dev.zed.Zed.desktop" ];
      "inode/directory" = [ "org.kde.dolphin.desktop" ];
      "image/png" = [ "imv.desktop" ];
      "image/jpeg" = [ "imv.desktop" ];
      "image/webp" = [ "imv.desktop" ];
      "image/gif" = [ "imv.desktop" ];
    };
  };

  home.file."Pictures/Wallpapers/wall1.jpg".source = ../../../wallpapers/wall1.jpg;
  home.file."Pictures/Screenshots/.keep".text = "";

  xdg.configFile."niri/config.kdl".source = ./config.kdl;
  xdg.configFile."swayosd/style.css".text = ''
    window {
      background-color: rgba(30, 30, 46, 0.92);
      border-radius: 12px;
      border: 1px solid rgba(203, 166, 247, 0.35);
    }

    #container {
      padding: 10px;
      color: #cdd6f4;
    }

    progressbar {
      min-width: 180px;
    }
  '';
}
