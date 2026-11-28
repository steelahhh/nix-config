{ config, ... }:
{
  systemd.tmpfiles.rules = [
    "d /var/lib/ytzero 0750 root root -"
  ];

  virtualisation.oci-containers.containers.ytzero = {
    image = "ghcr.io/pelski/ytzero:2026.09.9";
    ports = [ "3002:3001" ];
    environment.TZ = config.time.timeZone;
    volumes = [ "/var/lib/ytzero:/data" ];
  };

  networking.firewall.allowedTCPPorts = [
    3002
  ];
}
