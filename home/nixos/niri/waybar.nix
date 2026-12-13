{ ... }:
{
  programs.waybar = {
    enable = true;
    systemd.enable = false;

    settings.mainBar = {
      layer = "top";
      position = "top";
      height = 34;
      spacing = 6;
      margin-top = 8;
      margin-left = 8;
      margin-right = 8;

      modules-left = [
        "niri/workspaces"
        "niri/window"
      ];
      modules-center = [ "clock" ];
      modules-right = [
        "custom/media"
        "pulseaudio"
        "network"
        "bluetooth"
        "battery"
        "custom/swaync"
        "custom/keep-awake"
        "tray"
        "custom/power"
      ];

      "niri/workspaces" = {
        format = "{index}";
        on-click = "activate";
      };

      "niri/window" = {
        format = "{title}";
        max-length = 60;
        separate-outputs = true;
      };

      clock = {
        format = "{:%H:%M}";
        tooltip-format = "<tt>{calendar}</tt>";
      };

      "custom/media" = {
        format = "{icon} {text}";
        format-icons = {
          default = "󰎆";
          playing = "󰏤";
          paused = "󰐊";
        };
        exec = "playerctl metadata --format '{{artist}} - {{title}}'";
        exec-if = "playerctl status";
        interval = 5;
        max-length = 45;
        on-click = "playerctl play-pause";
        on-scroll-up = "playerctl next";
        on-scroll-down = "playerctl previous";
      };

      pulseaudio = {
        format = "{icon} {volume}%";
        format-muted = "󰖁 muted";
        format-icons = {
          default = [
            "󰕿"
            "󰖀"
            "󰕾"
          ];
        };
        on-click = "pavucontrol";
      };

      network = {
        format-wifi = "󰤨 {essid}";
        format-ethernet = "󰈀 {ifname}";
        format-disconnected = "󰤭";
        tooltip-format = "{ifname}";
        on-click = "nm-connection-editor";
      };

      bluetooth = {
        format = "󰂯 {status}";
        format-disabled = "󰂲";
        format-connected = "󰂱 {num_connections}";
        tooltip-format = "{controller_alias}\t{controller_address}";
        on-click = "blueman-manager";
      };

      battery = {
        states = {
          warning = 30;
          critical = 15;
        };
        format = "{capacity}% {icon}";
        format-icons = [
          "󰁺"
          "󰁼"
          "󰁾"
          "󰂀"
          "󰂂"
          "󰁹"
        ];
        tooltip-format = "{timeTo} {power}W";
      };

      "custom/swaync" = {
        exec = "swaync-client -swb";
        return-type = "json";
        format = "{icon} {text}";
        format-icons = {
          notification = "󰂚";
          none = "󰂜";
          dnd-notification = "󰂛";
          dnd-none = "󰂜";
          inhibited-notification = "󰂛";
          inhibited-none = "󰂜";
        };
        tooltip = false;
        on-click = "swaync-client -t -sw";
        on-click-right = "swaync-client -d -sw";
      };

      tray = {
        icon-size = 16;
        spacing = 8;
      };

      "custom/keep-awake" = {
        exec = "$HOME/.local/bin/keep-awake status";
        return-type = "json";
        interval = 5;
        format = "{text}";
        on-click = "$HOME/.local/bin/keep-awake toggle";
      };

      "custom/power" = {
        format = "󰐥";
        tooltip = false;
        on-click = "wlogout";
      };
    };

    style = ''
      * {
        font-family: "MonaspiceKr Nerd Font Mono";
        font-size: 13px;
        font-weight: 600;
        border: none;
        border-radius: 0;
        min-height: 0;
        padding: 0;
        margin: 0;
      }

      window#waybar {
        background: transparent;
        color: @text;
      }

      .modules-left,
      .modules-center,
      .modules-right {
        background: alpha(@base, 0.88);
        border-radius: 10px;
        padding: 0 8px;
      }

      #workspaces {
        padding: 0 2px;
      }

      #workspaces button {
        padding: 0 7px;
        margin: 4px 2px;
        border-radius: 7px;
        color: @subtext0;
        background: transparent;
      }

      #workspaces button.focused {
        color: @base;
        background: @accent;
      }

      #workspaces button.urgent {
        color: @red;
      }

      #window {
        color: @subtext1;
        padding: 0 8px;
      }

      #clock {
        color: @text;
        padding: 0 10px;
      }

      #custom-media {
        color: @mauve;
        padding: 0 8px;
      }

      #pulseaudio,
      #network,
      #bluetooth,
      #battery,
      #custom-swaync,
      #custom-keep-awake,
      #custom-power {
        padding: 0 8px;
        color: @subtext0;
      }

      #custom-keep-awake.on {
        color: @green;
      }

      #custom-keep-awake.off {
        color: @subtext0;
      }

      #pulseaudio:hover,
      #network:hover,
      #bluetooth:hover,
      #custom-swaync:hover,
      #custom-keep-awake:hover,
      #custom-power:hover {
        color: @accent;
      }

      #battery.warning {
        color: @yellow;
      }

      #battery.critical {
        color: @red;
      }

      #custom-power {
        color: @red;
      }

      #tray {
        padding: 0 6px;
      }

      tooltip {
        background: @mantle;
        border: 1px solid @surface1;
        border-radius: 8px;
      }

      tooltip label {
        color: @text;
        padding: 2px;
      }
    '';
  };
}
