{ ... }:
{
  programs.waybar = {
    enable = true;
    systemd.enable = false;

    settings.mainBar = {
      layer = "top";
      position = "top";
      height = 34;
      spacing = 0;
      margin-top = 8;
      margin-left = 12;
      margin-right = 12;
      reload_style_on_change = true;

      modules-left = [
        "niri/workspaces"
        "niri/window"
      ];
      modules-center = [ "clock" ];
      modules-right = [
        "mpris"
        "tray"
        "pulseaudio"
        "network"
        "bluetooth"
        "battery"
        "custom/keep-awake"
        "custom/swaync"
        "custom/power"
      ];

      "niri/workspaces" = {
        format = "{index}";
        on-click = "activate";
      };

      "niri/window" = {
        format = "{title}";
        icon = true;
        icon-size = 15;
        max-length = 48;
        separate-outputs = true;
        rewrite = {
          "(.*) — Zen Browser" = "$1";
          "(.*) - Zen Browser" = "$1";
          "(.*) — Mozilla Firefox" = "$1";
          "(.*) - Helium" = "$1";
          "(.*) - Visual Studio Code" = "$1";
        };
      };

      clock = {
        format = "{:%a %d %b  <span foreground='#cba6f7'>·</span>  <span foreground='#cdd6f4'><b>%H:%M</b></span>}";
        format-alt = "{:%A, %d %B %Y  <span foreground='#cba6f7'>·</span>  <span foreground='#cdd6f4'><b>%H:%M:%S</b></span>}";
        tooltip-format = "<span font_family='MonaspiceKr Nerd Font Mono' size='small'>{calendar}</span>";
        calendar = {
          mode = "month";
          weeks-pos = "left";
          on-scroll = 1;
          format = {
            months = "<span color='#cdd6f4'><b>{}</b></span>";
            days = "<span color='#bac2de'>{}</span>";
            weeks = "<span color='#6c7086'>W{}</span>";
            weekdays = "<span color='#cba6f7'><b>{}</b></span>";
            today = "<span color='#cba6f7'><b><u>{}</u></b></span>";
          };
        };
      };

      mpris = {
        format = "<span font_family='Symbols Nerd Font'>{status_icon}</span>  {dynamic}";
        format-paused = "<span font_family='Symbols Nerd Font'>{status_icon}</span>  {dynamic}";
        dynamic-order = [
          "artist"
          "title"
        ];
        dynamic-len = 34;
        dynamic-separator = " · ";
        status-icons = {
          playing = "󰎈";
          paused = "󰏤";
          stopped = "󰓛";
        };
        tooltip-format = "{player} ({status})\n{title}\n{artist} · {album}";
        on-scroll-up = "playerctl next";
        on-scroll-down = "playerctl previous";
      };

      pulseaudio = {
        format = "<span font_family='Symbols Nerd Font'>{icon}</span> {volume}%";
        format-bluetooth = "<span font_family='Symbols Nerd Font'>󰂰</span> {volume}%";
        format-muted = "<span font_family='Symbols Nerd Font'>󰖁</span>";
        format-icons = {
          headphone = "󰋋";
          headset = "󰋎";
          default = [
            "󰕿"
            "󰖀"
            "󰕾"
          ];
        };
        scroll-step = 2;
        tooltip-format = "{desc}\nVolume: {volume}%";
        on-click = "pavucontrol";
        on-click-right = "swayosd-client --output-volume mute-toggle";
      };

      network = {
        format-wifi = "{icon}";
        format-ethernet = "󰈀";
        format-disconnected = "󰤭";
        format-linked = "󰤩";
        format-icons = [
          "󰤯"
          "󰤟"
          "󰤢"
          "󰤥"
          "󰤨"
        ];
        tooltip-format-wifi = "{essid}\n{signalStrength}% · {ipaddr}";
        tooltip-format-ethernet = "{ifname} · {ipaddr}";
        tooltip-format-disconnected = "Disconnected";
        on-click = "nm-connection-editor";
        on-click-right = "ghostty -e nmtui";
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
        format = "<span font_family='Symbols Nerd Font'>{icon}</span> {capacity}%";
        format-charging = "<span font_family='Symbols Nerd Font'>󰂄</span> {capacity}%";
        format-plugged = "<span font_family='Symbols Nerd Font'>󰚥</span> {capacity}%";
        format-icons = [
          "󰁺"
          "󰁻"
          "󰁼"
          "󰁽"
          "󰁾"
          "󰁿"
          "󰂀"
          "󰂁"
          "󰂂"
          "󰁹"
        ];
        tooltip-format = "{timeTo} · {power}W";
      };

      "custom/swaync" = {
        exec = "swaync-client -swb";
        return-type = "json";
        format = "{icon}";
        format-icons = {
          notification = "󰂚";
          none = "󰂜";
          dnd-notification = "󰂛";
          dnd-none = "󰂛";
          inhibited-notification = "󰂛";
          inhibited-none = "󰂛";
        };
        tooltip = true;
        on-click = "swaync-client -t -sw";
        on-click-right = "swaync-client -d -sw";
      };

      tray = {
        icon-size = 15;
        spacing = 8;
      };

      "custom/keep-awake" = {
        exec = "$HOME/.local/bin/keep-awake status";
        return-type = "json";
        interval = 5;
        signal = 8;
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
        font-family: "Inter", "Noto Sans", sans-serif;
        font-size: 13px;
        font-weight: 500;
        border: none;
        border-radius: 0;
        min-height: 0;
        padding: 0;
        margin: 0;
      }

      window#waybar {
        background: alpha(@mantle, 0.80);
        border: 1px solid alpha(@surface1, 0.55);
        border-radius: 10px;
        color: @text;
      }

      window#waybar > box {
        padding: 0 8px;
      }

      #workspaces {
        margin: 0;
        padding: 0;
      }

      #workspaces button {
        min-width: 0;
        min-height: 0;
        margin: 4px 2px;
        padding: 0 9px;
        border: none;
        border-radius: 6px;
        box-shadow: none;
        outline: none;
        background: transparent;
        color: @subtext0;
        transition: background-color 150ms ease, color 150ms ease;
      }

      #workspaces button:hover,
      #workspaces button:focus,
      #workspaces button:active {
        box-shadow: none;
        outline: none;
        background-image: none;
        animation: none;
      }

      #workspaces button label {
        min-width: 0;
        min-height: 0;
        margin: 0;
        padding: 0;
        font-family: "Inter", "Noto Sans", sans-serif;
        font-size: 13px;
        font-weight: 600;
        color: inherit;
      }

      #workspaces button.empty {
        color: @surface2;
      }

      #workspaces button:hover {
        color: @text;
        background: alpha(@surface1, 0.50);
      }

      #workspaces button.active {
        color: @text;
        background: alpha(@surface1, 0.45);
      }

      #workspaces button.focused,
      #workspaces button.focused:hover {
        color: @mauve;
        background: alpha(@mauve, 0.20);
      }

      #workspaces button.urgent {
        color: @red;
        background: alpha(@red, 0.20);
      }

      #window {
        color: @subtext0;
        margin-left: 8px;
        padding: 0 6px;
      }

      #window image {
        margin-right: 6px;
      }

      window#waybar.empty #window,
      window#waybar.empty #window image {
        margin: 0;
        padding: 0;
        opacity: 0;
      }

      #clock {
        color: @subtext0;
        padding: 0 10px;
        margin: 4px 0;
        border-radius: 6px;
        transition: background-color 150ms ease;
      }

      #clock:hover {
        background: alpha(@surface1, 0.45);
      }

      #mpris {
        padding: 0 10px;
        margin: 4px 6px 4px 0;
        border-radius: 6px;
        color: @subtext0;
        transition: background-color 150ms ease, color 150ms ease;
      }

      #mpris.playing {
        color: @mauve;
      }

      #mpris.paused {
        color: @overlay1;
      }

      #mpris:hover {
        color: @text;
        background: alpha(@surface1, 0.45);
      }

      #tray {
        padding: 0 8px;
        margin: 4px 4px 4px 0;
      }

      #tray > .passive {
        -gtk-icon-effect: dim;
      }

      #tray > .needs-attention {
        -gtk-icon-effect: highlight;
      }

      #tray menu {
        background: alpha(@mantle, 0.92);
        color: @text;
        border: 1px solid alpha(@surface1, 0.70);
        border-radius: 10px;
        padding: 4px;
      }

      #tray menu menuitem {
        padding: 5px 10px;
        border-radius: 6px;
      }

      #tray menu menuitem:hover {
        background: alpha(@mauve, 0.20);
        color: @text;
      }

      #pulseaudio,
      #battery {
        padding: 0 8px;
        margin: 4px 1px;
        border-radius: 6px;
        color: @subtext1;
        transition: background-color 150ms ease, color 150ms ease;
      }

      #network,
      #bluetooth,
      #custom-keep-awake,
      #custom-swaync,
      #custom-power {
        font-family: "Symbols Nerd Font";
        font-size: 14px;
        padding: 0 8px;
        margin: 4px 1px;
        border-radius: 6px;
        color: @subtext1;
        transition: background-color 150ms ease, color 150ms ease;
      }

      #custom-keep-awake {
        margin-left: 6px;
      }

      #pulseaudio:hover,
      #network:hover,
      #bluetooth:hover,
      #battery:hover,
      #custom-keep-awake:hover,
      #custom-swaync:hover {
        background: alpha(@surface1, 0.45);
        color: @text;
      }

      #network.disconnected,
      #pulseaudio.muted {
        color: @red;
      }

      #bluetooth.connected {
        color: @mauve;
      }

      #bluetooth.disabled,
      #bluetooth.off {
        color: @surface2;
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

      #custom-keep-awake.on {
        color: @peach;
      }

      #custom-keep-awake.off {
        color: @subtext0;
      }

      #custom-swaync {
        color: @subtext0;
      }

      #custom-swaync.notification {
        color: @mauve;
      }

      #custom-swaync.dnd-notification,
      #custom-swaync.dnd-none,
      #custom-swaync.inhibited-notification,
      #custom-swaync.inhibited-none {
        color: @peach;
      }

      #custom-power {
        color: @subtext0;
      }

      #custom-power:hover {
        background: alpha(@red, 0.18);
        color: @red;
      }

      tooltip {
        background: alpha(@mantle, 0.90);
        border: 1px solid alpha(@surface1, 0.70);
        border-radius: 10px;
      }

      tooltip label {
        color: @text;
        padding: 6px 8px;
      }
    '';
  };
}
