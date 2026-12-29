{ config, lib, pkgs, username, ... }:
let
  netns = config.vpnNamespaces.airvpn;
  netnsPorts = lib.concatMapStringsSep "," (m: toString m.from) netns.portMappings;
  maxTunnelCheckFailures = 3;
  airvpnWatchdog = pkgs.writeShellScript "airvpn-watchdog" ''
    export PATH=${pkgs.coreutils}/bin:${pkgs.systemd}/bin:$PATH
    export LC_ALL=C
    STATE_FILE="$STATE_DIRECTORY/consecutive_failures"
    LAST_RUN=$(systemctl show -p ExecMainStartTimestamp --value vpn-tunnel-check.service)
    [ -n "$LAST_RUN" ] || exit 0
    [ $(( $(date +%s) - $(date -d "$LAST_RUN" +%s) )) -lt 900 ] || exit 0
    case "$(systemctl show -p Result --value vpn-tunnel-check.service)" in
      success)
        rm -f "$STATE_FILE"
        ;;
      exit-code)
        FAILURES=$(( $(cat "$STATE_FILE" 2>/dev/null || echo 0) + 1 ))
        echo "$FAILURES" > "$STATE_FILE"
        if [ "$FAILURES" -ge ${toString maxTunnelCheckFailures} ]; then
          systemctl restart airvpn.service
          rm -f "$STATE_FILE"
        fi
        ;;
    esac
  '';
in
{
  imports = [ ./identities.nix ];
  age.secrets.airvpn-wg.file = ../../secrets/airvpn-wg.conf.age;
  age.secrets.prowlarr-env.file = ../../secrets/prowlarr-env.age;
  age.secrets.lidarr-env.file = ../../secrets/lidarr-env.age;

  vpnNamespaces.airvpn = {
    enable = true;
    wireguardConfigFile = config.age.secrets.airvpn-wg.path;
    # LAN and Tailscale clients reach the Prowlarr/slskd UIs through the port
    # mappings; 10.88.0.0/16 is podman's subnet (soularr and digarr call the
    # slskd API through the mapped host port) — the namespace needs a route
    # back to it or replies would vanish into the tunnel.
    allowedIngress = [
      "192.168.1.0/24"
      "100.64.0.0/10"
      "10.88.0.0/16"
    ];
    allowedEgress = [ config.vpnNamespaces.airvpn.bridgeAddress ];
    portMappings = [
      9696
      5030
    ];
    vpn.allowedTCPPorts = [ config.services.slskd.settings.soulseek.listen_port ];
    vpn.allowedUDPPorts = [ config.services.slskd.settings.soulseek.listen_port ];
  };

  systemd.tmpfiles.rules = [
    "d /var/lib/decypharr 0750 decypharr decypharr -"
    "d /srv/downloads 2775 root downloads -"
  ];

  services.prowlarr = {
    enable = true;
    settings = {
      server = {
        port = 9696;
        bindaddress = "*";
        authenticationmethod = "forms";
        authenticationrequired = "enabled";
        allowedhosts = "";
      };
      log.level = "debug";
    };
    environmentFiles = [ config.age.secrets.prowlarr-env.path ];
  };
  systemd.services.prowlarr.vpnConfinement = {
    enable = true;
    vpnNamespace = "airvpn";
  };

  virtualisation.oci-containers.containers.decypharr = {
    image = "docker.io/cy01/blackhole@sha256:1fb75ea43e4f47b3f8c387178e880d79b1d73c7aab4ba6f7e1f4fa484711e450";
    ports = [ "127.0.0.1:8282:8282" ];
    environment = {
      PUID = "981";
      # su-exec drops supplementary groups; PGID must be downloads for /srv/downloads write access
      PGID = toString config.users.groups.downloads.gid;
      # umask 002: deliveries must be group-writable so lidarr can remove sources after import
      UMASK = "002";
      TZ = config.time.timeZone;
    };
    volumes = [
      "/var/lib/decypharr:/app"
      "/srv/downloads:/srv/downloads"
    ];
    extraOptions = [
      # NixOS maps the hostname to 127.0.0.2 in /etc/hosts and podman copies
      # that into the container; resolve it to the host instead (Lidarr).
      "--add-host=homeserver:host-gateway"
    ];
  };

  services.lidarr = {
    enable = true;
    user = "lidarr";
    group = "lidarr";
    openFirewall = true;
    settings = {
      server = {
        port = 8686;
        bindaddress = "*";
        authenticationmethod = "forms";
        authenticationrequired = "enabled";
      };
      log.level = "debug";
    };
    environmentFiles = [ config.age.secrets.lidarr-env.path ];
  };
  systemd.services.lidarr.unitConfig.RequiresMountsFor = [ "/srv/music" ];
  systemd.services.lidarr.serviceConfig.SupplementaryGroups = [ "downloads" ];

  # VPN-Confinement's portMappings only DNAT in PREROUTING, which host-local traffic skips.
  networking.firewall.extraCommands = ''
    iptables -t nat -N netns-local-dnat 2>/dev/null || iptables -t nat -F netns-local-dnat
    iptables -t nat -N netns-local-snat 2>/dev/null || iptables -t nat -F netns-local-snat
    iptables -t nat -A netns-local-dnat -o lo -p tcp -m multiport --dports ${netnsPorts} -j DNAT --to-destination ${netns.namespaceAddress}
    iptables -t nat -A netns-local-snat -p tcp -d ${netns.namespaceAddress} -m multiport --dports ${netnsPorts} -j SNAT --to-source ${netns.bridgeAddress}
    iptables -t nat -C OUTPUT -j netns-local-dnat 2>/dev/null || iptables -t nat -A OUTPUT -j netns-local-dnat
    iptables -t nat -C POSTROUTING -j netns-local-snat 2>/dev/null || iptables -t nat -I POSTROUTING 1 -j netns-local-snat
    # Filter-table chain: nat table inhibits DROP. Matches post-DNAT
    # destination; host-local OUTPUT traffic never traverses FORWARD.
    iptables -N arr-mapped-ports-filter 2>/dev/null || iptables -F arr-mapped-ports-filter
    iptables -A arr-mapped-ports-filter -s 192.168.1.0/24 -j RETURN
    iptables -A arr-mapped-ports-filter -s 100.64.0.0/10 -j RETURN
    iptables -A arr-mapped-ports-filter -s 10.88.0.0/16 -j RETURN
    iptables -A arr-mapped-ports-filter -j DROP
    iptables -C FORWARD -d ${netns.namespaceAddress} -p tcp -m multiport --dports ${netnsPorts} -j arr-mapped-ports-filter 2>/dev/null || iptables -A FORWARD -d ${netns.namespaceAddress} -p tcp -m multiport --dports ${netnsPorts} -j arr-mapped-ports-filter
  '';
  networking.firewall.extraStopCommands = ''
    iptables -t nat -D OUTPUT -j netns-local-dnat 2>/dev/null || true
    iptables -t nat -D POSTROUTING -j netns-local-snat 2>/dev/null || true
    iptables -t nat -F netns-local-dnat 2>/dev/null || true
    iptables -t nat -X netns-local-dnat 2>/dev/null || true
    iptables -D FORWARD -d ${netns.namespaceAddress} -p tcp -m multiport --dports ${netnsPorts} -j arr-mapped-ports-filter 2>/dev/null || true
    iptables -F arr-mapped-ports-filter 2>/dev/null || true
    iptables -X arr-mapped-ports-filter 2>/dev/null || true
    iptables -t nat -F netns-local-snat 2>/dev/null || true
    iptables -t nat -X netns-local-snat 2>/dev/null || true
  '';
  systemd.services.airvpn = {
    serviceConfig = {
      ExecStartPost = "${pkgs.procps}/bin/sysctl -w net.ipv4.conf.airvpn-br.route_localnet=1";
      Restart = "on-failure";
      RestartSec = "5s";
    };
    unitConfig.Upholds = "prowlarr.service slskd.service";
  };
  systemd.services.airvpn-watchdog = {
    description = "Restart the AirVPN namespace after repeated tunnel check failures";
    serviceConfig = {
      Type = "oneshot";
      ExecStart = airvpnWatchdog;
      StateDirectory = "airvpn-watchdog";
    };
  };
  systemd.timers.airvpn-watchdog = {
    description = "Poll the vpn-tunnel-check result";
    wantedBy = [ "timers.target" ];
    timerConfig = {
      OnBootSec = "8m";
      OnUnitActiveSec = "10m";
    };
  };
}
