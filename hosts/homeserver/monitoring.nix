{ config, lib, pkgs, ... }:
let
  heartbeat = name: interval: {
    inherit name;
    group = "jobs";
    token = "\${GATUS_TOKEN}";
    heartbeat.interval = interval;
    alerts = [ { type = "ntfy"; failure-threshold = 1; success-threshold = 1; send-on-resolved = true; } ];
  };
  report = key: {
    serviceConfig.EnvironmentFile = [ config.age.secrets.gatus-env.path ];
    serviceConfig.ExecStopPost = [ (toString (pkgs.writeShellScript "gatus-report-${key}" ''
      ok=false; [ "$SERVICE_RESULT" = success ] && ok=true
      ${pkgs.curl}/bin/curl -fsS --retry 3 -o /dev/null -X POST \
        -H "Authorization: Bearer $GATUS_TOKEN" \
        "http://localhost:3001/api/v1/endpoints/${key}/external?success=$ok"
    '')) ];
  };
  http = name: url: {
    inherit name url;
    group = "services";
    interval = "5m";
    conditions = [ "[STATUS] == 200" ];
    alerts = [ { type = "ntfy"; } ];
  };
in
{
  age.secrets.gatus-env.file = ../../secrets/gatus-env.age;

  services.gatus = {
    enable = true;
    environmentFile = config.age.secrets.gatus-env.path;
    settings = {
      web.port = 3001;
      storage = {
        type = "sqlite";
        path = "/var/lib/gatus/data.db";
      };
      alerting.ntfy = {
        url = "http://localhost:2586";
        topic = "homeserver-alerts";
        default-alert = {
          failure-threshold = 3;
          success-threshold = 2;
          send-on-resolved = true;
        };
      };
      endpoints = [
        (http "ntfy" "http://localhost:2586/v1/health")
        {
          name = "HTTPS certificate";
          group = "services";
          url = "https://home.$DOMAIN";
          interval = "1h";
          conditions = [ "[STATUS] == 200" "[CERTIFICATE_EXPIRATION] > 336h" ];
          alerts = [ { type = "ntfy"; } ];
        }
        (http "Navidrome" "http://homeserver:4533")
        (http "Immich" "http://localhost:2283/api/server/ping")
        (http "AIOStreams" "http://homeserver:8585/jellyfin/System/Info/Public")
        (http "Remux" "http://localhost:8096/health")
        (http "BookOrbit" "http://homeserver:3030")
        (http "Lidarr" "http://homeserver:8686")
        (http "Prowlarr" "http://homeserver:9696")
        (http "Decypharr" "http://localhost:8282")
        (http "SABnzbd" "http://homeserver:8080")
        (http "slskd" "http://homeserver:5030")
        (http "Soularr" "http://homeserver:8265/healthz")
        (http "digarr" "http://localhost:5000")
        (http "YT Zero" "http://localhost:3002/api/health")
        (http "AudioMuse" "http://localhost:8000")
        (http "Glances" "http://localhost:61208/status")
        (http "Nextcloud" "http://localhost:9200/status.php")
        (http "Linkwarden" "http://localhost:3000/login")
        (http "Wallos" "https://wallos.$DOMAIN/login.php")
        (http "Yamtrack" "http://localhost:8084/health/")
        (http "Novarr" "http://localhost:7575/healthz")
        {
          name = "Novarr HTTPS";
          group = "services";
          url = "https://novarr.$DOMAIN/healthz";
          interval = "5m";
          conditions = [ "[STATUS] == 200" "[CERTIFICATE_EXPIRATION] > 336h" ];
          alerts = [ { type = "ntfy"; } ];
        }
        (http "deCONZ" "http://localhost:8090/")
        {
          name = "Home Assistant";
          group = "services";
          url = "https://ha.$DOMAIN/";
          interval = "5m";
          conditions = [ "[STATUS] == 200" "[CERTIFICATE_EXPIRATION] > 336h" ];
          alerts = [ { type = "ntfy"; } ];
        }
        {
          name = "Forgejo";
          group = "services";
          url = "http://localhost:3004/user/login";
          interval = "5m";
          conditions = [ "[STATUS] == 200" ];
          alerts = [ {
            type = "ntfy";
            failure-threshold = 12;
            success-threshold = 2;
            send-on-resolved = true;
          } ];
        }
        (http "Gatus" "http://localhost:3001")
        { name = "attic"; group = "services"; url = "tcp://attic:2049";
          interval = "5m"; conditions = [ "[CONNECTED] == true" ]; alerts = [ { type = "ntfy"; } ]; }
      ];
      external-endpoints = [
        (heartbeat "vpn-tunnel" "30m")
        (heartbeat "nas-mounts" "1h")
        (heartbeat "postgres-dump-bookorbit" "26h")
        (heartbeat "postgres-dump-immich" "26h")
        (heartbeat "postgres-dump-nextcloud" "26h")
        (heartbeat "postgres-dump-forgejo" "26h")
        (heartbeat "postgres-dump-linkwarden" "26h")
        (heartbeat "forgejo-backup" "26h")
        (heartbeat "restic-local" "26h")
        (heartbeat "restic-remote" "26h")
        (heartbeat "backup-drive" "1h")
      ];
    };
  };

  systemd.services = {
    gatus.serviceConfig.EnvironmentFile = lib.mkForce [
      config.age.secrets.gatus-env.path
      config.age.secrets.homeserver-domain.path
    ];
    vpn-tunnel-check = lib.recursiveUpdate (report "jobs_vpn-tunnel") {
      serviceConfig.Type = "oneshot";
      script = ''
        set -f
        ip_bin=${pkgs.iproute2}/bin/ip
        curl_bin=${pkgs.curl}/bin/curl
        wg_bin=${pkgs.wireguard-tools}/bin/wg
        date_bin=${pkgs.coreutils}/bin/date
        head_bin=${pkgs.coreutils}/bin/head

        tunnel_country="$($ip_bin netns exec airvpn $curl_bin -fsS --max-time 20 https://ifconfig.co/country-iso 2>&1)"
        tunnel_rc=$?

        hs_line="$($ip_bin netns exec airvpn $wg_bin show airvpn0 latest-handshakes 2>&1 | $head_bin -1)"
        set -- $hs_line
        hs_ts=$2
        case "$hs_ts" in
          ""|*[!0-9]*|0) hs_age=none ;;
          *) hs_age="$(( $($date_bin +%s) - hs_ts ))s" ;;
        esac

        set -- $($ip_bin netns exec airvpn $wg_bin show airvpn0 transfer 2>/dev/null)
        rx=$2
        tx=$3

        if [ "$tunnel_rc" -eq 0 ] && [ -n "$tunnel_country" ] && [ "$tunnel_country" != "NO" ]; then
          echo "OK country=$tunnel_country handshake_age=$hs_age rx=$rx tx=$tx"
          exit 0
        fi

        echo "FAILED rc=$tunnel_rc country=$tunnel_country handshake_age=$hs_age rx=$rx tx=$tx"
        echo "handshakes=$hs_line"
        echo "endpoints=$($ip_bin netns exec airvpn $wg_bin show airvpn0 endpoints 2>&1)"
        host_country="$($curl_bin -fsS --max-time 10 https://ifconfig.co/country-iso 2>&1)"
        echo "host_country=$host_country"
        exit 1
      '';
    };
    nas-mounts-check = lib.recursiveUpdate (report "jobs_nas-mounts") {
      serviceConfig.Type = "oneshot";
      script = ''
        for p in /srv/music /srv/photos /srv/nextcloud /srv/slskd-share; do
          ls "$p" > /dev/null
          ${pkgs.util-linux}/bin/mountpoint -q "$p"
        done
        [ "$(${pkgs.coreutils}/bin/df --output=pcent /srv/music | tail -1 | tr -dc 0-9)" -lt 90 ]
        ${config.systemd.package}/bin/systemctl start --no-block navidrome lidarr slskd immich-server phpfpm-nextcloud nextcloud-cron
      '';
    };
    postgresqlBackup-bookorbit = report "jobs_postgres-dump-bookorbit";
    postgresqlBackup-immich = report "jobs_postgres-dump-immich";
    postgresqlBackup-nextcloud = report "jobs_postgres-dump-nextcloud";
    postgresqlBackup-forgejo = report "jobs_postgres-dump-forgejo";
    postgresqlBackup-linkwarden = report "jobs_postgres-dump-linkwarden";
    forgejo-backup = report "jobs_forgejo-backup";
    restic-backups-local = report "jobs_restic-local";
    restic-backups-remote = report "jobs_restic-remote";
    backup-drive-check = lib.recursiveUpdate (report "jobs_backup-drive") {
      serviceConfig.Type = "oneshot";
      script = ''
        ${pkgs.util-linux}/bin/mountpoint -q /mnt/backup
        [ "$(${pkgs.coreutils}/bin/df -B1 --output=used /mnt/backup | tail -1 | tr -dc 0-9)" -lt 1800000000000 ]
      '';
    };
  };
  systemd.timers = {
    vpn-tunnel-check = {
      wantedBy = [ "timers.target" ];
      timerConfig = {
        OnBootSec = "5m";
        OnUnitActiveSec = "10m";
      };
    };
    nas-mounts-check = {
      wantedBy = [ "timers.target" ];
      timerConfig = {
        OnBootSec = "5m";
        OnUnitActiveSec = "15m";
      };
    };
    backup-drive-check = {
      wantedBy = [ "timers.target" ];
      timerConfig = {
        OnBootSec = "5m";
        OnUnitActiveSec = "15m";
      };
    };
  };
}
