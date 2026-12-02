{ config, ... }:
{
  systemd.tmpfiles.rules = [
    "d /var/lib/remux 0750 root root -"
  ];

  virtualisation.oci-containers.containers.remux = {
    image = "ghcr.io/lostb1t/remux:0.42.1";
    ports = [ "8096:3000" ];
    environment = {
      TZ = config.time.timeZone;
      DISABLE_DHT = "true";
    };
    volumes = [ "/var/lib/remux:/data" ];
    extraOptions = [
      "--add-host=homeserver:host-gateway"
      "--device=/dev/dri"
    ];
  };

  networking.firewall.allowedTCPPorts = [ 8096 ];
}
