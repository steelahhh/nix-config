{ ... }:
{
  programs.waybar = {
    enable = true;
    systemd.enable = false;

    settings.mainBar = {
      layer = "top";
      position = "top";
      height = 36;
      spacing = 8;
      margin-top = 10;
      margin-left = 10;
      margin-right = 10;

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
        max-length = 32;
        on-click = "playerctl play-pause";
        on-scroll-up = "playerctl next";
        on-scroll-down = "playerctl previous";
      };

      pulseaudio = {
        format = "{icon} {volume}%";
        format-muted = "󰖁";
        format-icons = {
          default = [
            "󰕿"
            "󰖀"
            "󰕾"
          ];
        };
        tooltip-format = "Volume: {volume}%";
        on-click = "pavucontrol";
      };

      network = {
        format-wifi = "󰤨";
        format-ethernet = "󰈀";
        format-disconnected = "󰤭";
        format-linked = "󰤨";
        tooltip-format-wifi = "{essid}\n{signalStrength}% · {ipaddr}";
        tooltip-format-ethernet = "{ifname} · {ipaddr}";
        tooltip-format-disconnected = "Disconnected";
        on-click = "nm-connection-editor";
      };

      bluetooth = {
        format = "󰂯";
        format-disabled = "󰂲";
        format-off = "󰂲";
        format-connected = "󰂱";
        tooltip-format = "{controller_alias}\n{controller_address}";
        tooltip-format-connected = "{controller_alias}\n{device_enumerate}";
        on-click = "blueman-manager";
      };

      battery = {
        states = {
          warning = 30;
          critical = 15;
        };
        format = "{icon} {capacity}%";
        format-charging = "󰂄 {capacity}%";
        format-plugged = "󰂄 {capacity}%";
        format-icons = [
          "󰁺"
          "󰁼"
          "󰁾"
          "󰂀"
          "󰂂"
          "󰁹"
        ];
        tooltip-format = "{timeTo} · {power}W";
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
        background: alpha(@base, 0.84);
        border: 1px solid alpha(@surface1, 0.55);
        border-radius: 14px;
        padding: 0 6px;
        box-shadow: 0 4px 12px alpha(@crust, 0.35);
      }

      .modules-center {
        background: alpha(@surface0, 0.86);
        border-color: alpha(@accent, 0.45);
      }

      #workspaces {
        padding: 0 2px;
      }

      #workspaces button {
        padding: 0 8px;
        margin: 5px 2px;
        min-width: 0;
        border-radius: 8px;
        color: @overlay1;
        background: transparent;
      }

      #workspaces button:hover {
        color: @text;
        background: alpha(@surface1, 0.6);
      }

      #workspaces button.active {
        color: @subtext1;
        background: alpha(@surface1, 0.55);
      }

      #workspaces button.focused {
        color: @base;
        background: @accent;
      }

      #workspaces button.urgent {
        color: @base;
        background: @red;
      }

      #window {
        color: @subtext0;
        padding: 0 10px 0 4px;
      }

      #clock {
        color: @accent;
        font-size: 14px;
        letter-spacing: 0.5px;
        padding: 0 10px;
      }

      #custom-media {
        color: @mauve;
        padding: 0 8px;
        margin: 4px 0;
        border-radius: 8px;
      }

      #custom-media.paused {
        color: @subtext0;
      }

      #pulseaudio,
      #network,
      #bluetooth,
      #battery,
      #custom-swaync,
      #custom-keep-awake,
      #custom-power {
        padding: 0 8px;
        margin: 4px 0;
        border-radius: 8px;
        color: @subtext0;
      }

      #pulseaudio:hover,
      #network:hover,
      #bluetooth:hover,
      #battery:hover,
      #custom-media:hover,
      #custom-swaync:hover,
      #custom-keep-awake:hover,
      #custom-power:hover {
        background: alpha(@surface1, 0.6);
        color: @text;
      }

      #pulseaudio.muted {
        color: @red;
      }

      #network.disconnected {
        color: @red;
      }

      #custom-keep-awake.on {
        color: @green;
      }

      #custom-keep-awake.off {
        color: @overlay1;
      }

      #battery {
        color: @green;
      }

      #battery.charging,
      #battery.plugged {
        color: @teal;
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

      #custom-power:hover {
        background: alpha(@red, 0.22);
        color: @red;
      }

      #tray {
        padding: 0 6px;
        margin: 4px 0;
      }

      #tray > .passive {
        -gtk-icon-effect: dim;
      }

      tooltip {
        background: @mantle;
        border: 1px solid @surface1;
        border-radius: 10px;
        box-shadow: 0 4px 12px alpha(@crust, 0.45);
      }

      tooltip label {
        color: @text;
        padding: 4px 6px;
      }
    '';
  };
}
