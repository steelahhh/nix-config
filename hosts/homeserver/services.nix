{
  config,
  lib,
  pkgs,
  username,
  ...
}:
let
  lanIp = (lib.head config.networking.interfaces.eno1.ipv4.addresses).address;
in
{
  systemd.services = lib.mapAttrs' (
    name: _:
    lib.nameValuePair "avahi-alias-${name}" {
      description = "mDNS alias ${name}.local";
      after = [ "avahi-daemon.service" ];
      requires = [ "avahi-daemon.service" ];
      wantedBy = [ "multi-user.target" ];
      serviceConfig = {
        ExecStart = "${pkgs.avahi}/bin/avahi-publish -a -R ${name}.local ${lanIp}";
        Restart = "always";
        RestartSec = 5;
      };
    }
  ) { books = null; jellyfin = null; music = null; }
  // {
    caddy.serviceConfig.EnvironmentFile = lib.mkForce [
      config.age.secrets.caddy-cloudflare-env.path
      config.age.secrets.homeserver-domain.path
    ];
    navidrome.unitConfig.RequiresMountsFor = [ "/srv/music" ];
  };

  services.navidrome = {
    enable = true;
    openFirewall = true;
    withPlugins = p: [ p.listenbrainz-daily-playlist p.audiomuseai ];
    settings = {
      Address = "0.0.0.0";
      Agents = "audiomuseai,listenbrainz";
      Port = 4533;
      MusicFolder = "/srv/music";
      PlaylistsPath = "/srv/music/playlists";
      # The music folder is on NFS; inotify gets no events from it.
      Scanner.WatcherWait = 0;
      Scanner.Schedule = "@every 1h";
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
  ];
  networking.firewall.interfaces.eno1 = {
    allowedTCPPorts = [ 443 ];
    allowedUDPPorts = [ 443 ];
  };

  services.homepage-dashboard =
    let
      app = name: port: icon: description: {
        ${name} = {
          href = "http://homeserver:${toString port}";
          inherit icon description;
        };
      };
      httpsApp = name: host: icon: description: {
        ${name} = {
          href = "https://${host}.{{HOMEPAGE_VAR_DOMAIN}}";
          inherit icon description;
        };
      };
      glances = name: metric: {
        ${name} = {
          href = "http://homeserver:61208";
          widget = {
            type = "glances";
            url = "http://localhost:61208";
            version = 5;
            inherit metric;
            chart = true;
          };
        };
      };
    in
    {
      enable = true;
      openFirewall = false;
      allowedHosts = "homeserver,homeserver:8082,localhost:8082,192.168.1.162:8082";
      environmentFiles = [ config.age.secrets.homeserver-domain.path ];
      settings = {
        title = "homeserver";
        theme = "dark";
        color = "slate";
        headerStyle = "clean";
        cardBlur = "md";
        hideVersion = true;
        layout = {
          Media.style = "row";
          Media.columns = 3;
          Downloads.style = "row";
          Downloads.columns = 4;
          System.style = "row";
          System.columns = 5;
          Admin.style = "row";
          Admin.columns = 2;
        };
      };
      widgets = [
        {
          resources = {
            cpu = true;
            memory = true;
            disk = [ "/" "/srv/music" "/mnt/backup" ];
            cputemp = true;
            uptime = true;
          };
        }
      ];
      services = [
        {
          Media = [
            (httpsApp "Navidrome" "music" "navidrome.svg" "Music")
            (httpsApp "Immich" "photos" "immich.svg" "Photos")
            (httpsApp "AudioMuse" "audiomuse" "mdi-waveform" "Sonic similarity")
            (httpsApp "BookOrbit" "books" "bookorbit.png" "Books")
            (httpsApp "AIOStreams" "jellyfin" "jellyfin.svg" "Movies & shows")
            (httpsApp "Remux" "remux" "jellyfin.svg" "Movies & shows")
            (httpsApp "Yamtrack" "yamtrack" "mdi-chart-timeline" "Media tracking")
            (httpsApp "YT Zero" "yt" "youtube.svg" "YouTube subscriptions")
            (httpsApp "Nextcloud" "files" "mdi-cloud" "Files")
          ];
        }
        {
          Downloads = [
            (app "Lidarr" 8686 "lidarr.svg" "Music automation")
            (app "Prowlarr" 9696 "prowlarr.svg" "Torrent/Usenet indexers (VPN)")
            (app "SABnzbd" 8080 "sabnzbd.svg" "Usenet downloads")
            (httpsApp "Decypharr" "decypharr" "mdi-cloud-download" "Debrid / Usenet gateway")
            (app "slskd" 5030 "slskd.svg" "Soulseek (VPN, download-only)")
            (app "Soularr" 8265 "soulseek.png" "Soulseek automation")
            (httpsApp "digarr" "digarr" "mdi-compass-outline" "Music discovery")
          ];
        }
        {
          System = [
            (glances "CPU" "cpu")
            (glances "Memory" "memory")
            (glances "Network" "network:eno1")
            (glances "Disk I/O" "disk:nvme0n1")
            (glances "Top processes" "process")
          ];
        }
        {
          Admin = [
            (httpsApp "Gatus" "status" "gatus.svg" "Service monitoring")
            (app "Forgejo" 3004 "mdi-git" "Git repositories")
            (httpsApp "Novarr" "novarr" "mdi-view-grid" "BEAM app launcher")
            (httpsApp "Home Assistant" "ha" "mdi-home-assistant" "Home automation")
            (httpsApp "Wallos" "wallos" "mdi-credit-card-outline" "Subscriptions")
            (httpsApp "Linkwarden" "linkwarden" "linkwarden.png" "Bookmarks")
          ];
        }
      ];
    };

  services.glances = {
    enable = true;
    openFirewall = true;
  };

  age.secrets.caddy-cloudflare-env.file = ../../secrets/caddy-cloudflare-env.age;
  age.secrets.homeserver-domain.file = ../../secrets/homeserver-domain.age;

  # Serves Homepage at plain http://homeserver; Homepage's hardening blocks it from binding port 80 itself.
  services.caddy = {
    enable = true;
    package = pkgs.caddy.withPlugins {
      plugins = [ "github.com/caddy-dns/cloudflare@v0.2.4" ];
      hash = "sha256-rpvV/CHi6aqTqJbMtoSDuOUIENkhOdXwbOiXtOkJEmw=";
    };
    virtualHosts = {
      "http://homeserver".extraConfig = "reverse_proxy localhost:8082";
      "http://books.local".extraConfig = "reverse_proxy localhost:3030";
      "http://jellyfin.local".extraConfig = "reverse_proxy localhost:8585";
      "http://music.local".extraConfig = "reverse_proxy localhost:4533";
    };
    extraConfig = ''
      *.{$DOMAIN} {
        tls {
          dns cloudflare {env.CF_API_TOKEN}
          resolvers 1.1.1.1
        }
        @home host home.{$DOMAIN}
        handle @home {
          reverse_proxy localhost:8082
        }
        @music host music.{$DOMAIN}
        handle @music {
          reverse_proxy localhost:4533
        }
        @photos host photos.{$DOMAIN}
        handle @photos {
          reverse_proxy localhost:2283
        }
        @books host books.{$DOMAIN}
        handle @books {
          reverse_proxy localhost:3030
        }
        @jellyfin host jellyfin.{$DOMAIN}
        handle @jellyfin {
          reverse_proxy localhost:8585
        }
        @remux host remux.{$DOMAIN}
        handle @remux {
          reverse_proxy localhost:8096
        }
        @decypharr host decypharr.{$DOMAIN}
        handle @decypharr {
          reverse_proxy localhost:8282
        }
        @audiomuse host audiomuse.{$DOMAIN}
        handle @audiomuse {
          reverse_proxy localhost:8000
        }
        @yt host yt.{$DOMAIN}
        handle @yt {
          reverse_proxy localhost:3002
        }
        @status host status.{$DOMAIN}
        handle @status {
          reverse_proxy localhost:3001
        }
        @digarr host digarr.{$DOMAIN}
        handle @digarr {
          reverse_proxy localhost:5000
        }
        @files host files.{$DOMAIN}
        handle @files {
          reverse_proxy 127.0.0.1:9200
        }
        @novarr host novarr.{$DOMAIN}
        handle @novarr {
          reverse_proxy 127.0.0.1:7575
        }
        @ha host ha.{$DOMAIN}
        handle @ha {
          reverse_proxy 127.0.0.1:8123
        }
        @linkwarden host linkwarden.{$DOMAIN}
        handle @linkwarden {
          reverse_proxy 127.0.0.1:3000
        }
        @wallos host wallos.{$DOMAIN}
        handle @wallos {
          reverse_proxy localhost:8083
        }
        @yamtrack host yamtrack.{$DOMAIN}
        handle @yamtrack {
          reverse_proxy 127.0.0.1:8084
        }
        handle {
          respond 404
        }
      }
    '';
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
        books = share "/srv/books";
      };
  };
}
