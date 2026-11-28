{ username, ... }:
{
  systemd.tmpfiles.rules = [
    "d /srv/music/playlists 0775 ${username} users -"
  ];

  services.navidrome = {
    enable = true;
    openFirewall = true;
    withPlugins = p: [ p.listenbrainz-daily-playlist ];
    settings = {
      Address = "0.0.0.0";
      Port = 4533;
      MusicFolder = "/srv/music";
      PlaylistsPath = "/srv/music/playlists";
    };
  };

  # iOS can only be woken through ntfy.sh; only a hash of the message ID passes through.
  services.ntfy-sh = {
    enable = true;
    settings = {
      listen-http = ":2586";
      base-url = "http://homeserver:2586";
      upstream-base-url = "https://ntfy.sh";
    };
  };
  networking.firewall.allowedTCPPorts = [
    80
    3001
  ];

  services.homepage-dashboard = {
    enable = true;
    openFirewall = true;
    allowedHosts = "homeserver,homeserver:8082,localhost:8082";
    widgets = [
      {
        resources = {
          cpu = true;
          memory = true;
          disk = "/";
          cputemp = true;
          uptime = true;
        };
      }
    ];
    services = [
      {
        "Media" = [
          {
            "Navidrome" = {
              href = "http://homeserver:4533";
              description = "Music";
            };
          }
          {
            "BookOrbit" = {
              href = "http://homeserver:3030";
              description = "Books";
            };
          }
          {
            "Lidarr" = {
              href = "http://homeserver:8686";
              description = "Music automation";
            };
          }
          {
            "Prowlarr" = {
              href = "http://homeserver:9696";
              description = "Torrent/Usenet indexers (VPN)";
            };
          }
          {
            "Decypharr" = {
              href = "http://homeserver:8282";
              description = "Debrid / Usenet gateway";
            };
          }
          {
            "SABnzbd" = {
              href = "http://homeserver:8080";
              description = "Usenet downloads";
            };
          }
          {
            "slskd" = {
              href = "http://homeserver:5030";
              description = "Soulseek (VPN, download-only)";
            };
          }
          {
            "Soularr" = {
              href = "http://homeserver:8265";
              description = "Soulseek automation";
            };
          }
          {
            "digarr" = {
              href = "http://homeserver:5000";
              description = "Music discovery";
            };
          }
          {
            "YT Zero" = {
              href = "http://homeserver:3002";
              description = "YouTube subscriptions";
            };
          }
        ];
      }
      {
        "System" = map ({ name, metric }: {
          ${name} = {
            href = "http://homeserver:61208";
            widget = {
              type = "glances";
              url = "http://localhost:61208";
              version = 4;
              inherit metric;
              chart = true;
            };
          };
        }) [
          { name = "CPU"; metric = "cpu"; }
          { name = "Memory"; metric = "memory"; }
          { name = "Network"; metric = "network:eno1"; }
          { name = "Disk I/O"; metric = "disk:nvme0n1"; }
          { name = "Top processes"; metric = "process"; }
        ];
      }
      {
        "Admin" = [
          {
            "Gatus" = {
              href = "http://homeserver:3001";
              description = "Service monitoring";
            };
          }
        ];
      }
    ];
  };

  services.glances = {
    enable = true;
    openFirewall = true;
  };

  # Serves Homepage at plain http://homeserver; Homepage's hardening blocks it from binding port 80 itself.
  services.caddy = {
    enable = true;
    virtualHosts."http://homeserver".extraConfig = "reverse_proxy localhost:8082";
  };

  # Password is separate from the login: sudo smbpasswd -a sasha
  services.samba = {
    enable = true;
    openFirewall = true;
    settings =
      let
        share = path: {
          inherit path;
          "valid users" = username;
          "read only" = "no";
          "create mask" = "0664";
          "directory mask" = "0775";
        };
      in
      {
        music = share "/srv/music";
        books = share "/srv/books";
      };
  };
}
