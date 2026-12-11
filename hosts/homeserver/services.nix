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
    3001
  ];

  services.homepage-dashboard =
    let
      app = name: port: icon: description: {
        ${name} = {
          href = "http://homeserver:${toString port}";
          inherit icon description;
        };
      };
      glances = name: metric: {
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
      };
    in
    {
      enable = true;
      openFirewall = true;
      allowedHosts = "homeserver,homeserver:8082,localhost:8082";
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
          Admin.columns = 1;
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
            (app "Navidrome" 4533 "navidrome.svg" "Music")
            (app "AudioMuse" 8000 "mdi-waveform" "Sonic similarity")
            (app "BookOrbit" 3030 "bookorbit.png" "Books")
            (app "AIOStreams" 8585 "jellyfin.svg" "Movies & shows")
            (app "Remux" 8096 "jellyfin.svg" "Movies & shows")
            (app "YT Zero" 3002 "youtube.svg" "YouTube subscriptions")
          ];
        }
        {
          Downloads = [
            (app "Lidarr" 8686 "lidarr.svg" "Music automation")
            (app "Prowlarr" 9696 "prowlarr.svg" "Torrent/Usenet indexers (VPN)")
            (app "SABnzbd" 8080 "sabnzbd.svg" "Usenet downloads")
            (app "Decypharr" 8282 "mdi-cloud-download" "Debrid / Usenet gateway")
            (app "slskd" 5030 "slskd.svg" "Soulseek (VPN, download-only)")
            (app "Soularr" 8265 "soulseek.png" "Soulseek automation")
            (app "digarr" 5000 "mdi-compass-outline" "Music discovery")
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
            (app "Gatus" 3001 "gatus.svg" "Service monitoring")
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
    virtualHosts."http://books.local".extraConfig = "reverse_proxy localhost:3030";
    virtualHosts."http://jellyfin.local".extraConfig = "reverse_proxy localhost:8585";
    virtualHosts."http://music.local".extraConfig = "reverse_proxy localhost:4533";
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
