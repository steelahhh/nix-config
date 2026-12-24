{ config, username, pkgs, ... }:
let
  slskdEnv = config.age.secrets.slskd-env.path;
  # slskd 0.26.2's Soulseek reconnect loop never recovers from Disconnecting.
  slskdWatchdog = pkgs.writeShellScript "slskd-watchdog" ''
    export PATH=${pkgs.coreutils}/bin:${pkgs.gnugrep}/bin:${pkgs.curl}/bin:${pkgs.systemd}/bin:$PATH
    KEY=$(grep -E '^SLSKD_API_KEY=' ${slskdEnv} | head -1 | cut -d= -f2- | tr -d '"')
    [ -n "$KEY" ] || exit 0
    STATE_FILE="$STATE_DIRECTORY/disconnecting_since"
    STATE=$(curl -s --max-time 10 -H "X-API-Key: $KEY" http://localhost:5030/api/v0/server | grep -o '"state":"[^"]*"' || true)
    case "$STATE" in
      *Disconnecting*)
        if [ ! -f "$STATE_FILE" ]; then
          date +%s > "$STATE_FILE"
        elif [ $(( $(date +%s) - $(cat "$STATE_FILE") )) -ge 300 ]; then
          systemctl restart slskd
          rm -f "$STATE_FILE"
        fi
        ;;
      *)
        rm -f "$STATE_FILE"
        ;;
    esac
  '';
in
{
  age.secrets.slskd-env.file = ../../secrets/slskd-env.age;

  services.slskd = {
    enable = true;
    user = username;
    group = "users";
    domain = null;
    environmentFile = slskdEnv;
    settings = {
      directories = {
        downloads = "/srv/downloads/slskd";
        incomplete = "/srv/downloads/slskd-incomplete";
      };
      shares.directories = [ "/srv/slskd-share" ];
      soulseek = {
        # AirVPN's fixed port forward (arr.nix opens it on the tunnel).
        listen_port = 4702;
      };
      web.port = 5030;
    };
  };
  systemd.services.slskd.vpnConfinement = {
    enable = true;
    vpnNamespace = "airvpn";
  };
  systemd.services.slskd.unitConfig.RequiresMountsFor = [ "/srv/slskd-share" ];

  systemd.services.slskd-watchdog = {
    description = "Restart slskd when its Soulseek connection hangs in Disconnecting";
    serviceConfig = {
      Type = "oneshot";
      ExecStart = slskdWatchdog;
      StateDirectory = "slskd-watchdog";
    };
    after = [ "slskd.service" ];
  };
  systemd.timers.slskd-watchdog = {
    description = "Poll slskd Soulseek connection state";
    wantedBy = [ "timers.target" ];
    timerConfig = {
      OnCalendar = "*:0/1";
      Persistent = true;
    };
  };

  systemd.tmpfiles.rules = [
    "d /var/lib/soularr 0750 ${username} users -"
    "d /srv/downloads/slskd 0775 ${username} users -"
    "d /srv/downloads/slskd-incomplete 0775 ${username} users -"
  ];

  virtualisation.oci-containers.containers.soularr = {
    image = "docker.io/mrusse08/soularr:v1.2.3";
    ports = [ "8265:8265" ];
    environment = {
      SCRIPT_INTERVAL = "300";
      TZ = config.time.timeZone;
    };
    volumes = [
      "/var/lib/soularr:/data"
      "/srv/downloads/slskd:/srv/downloads/slskd"
    ];
    extraOptions = [
      "--add-host=homeserver:host-gateway"
      # Upstream uses --user, not PUID/PGID; sasha:users owns the dirs.
      "--user=1000:100"
    ];
  };

  networking.firewall.allowedTCPPorts = [
    8265
  ];
}
