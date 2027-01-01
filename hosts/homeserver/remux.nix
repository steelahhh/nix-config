{ config, ... }:
{
  systemd.tmpfiles.rules = [
    "d /var/lib/remux 0750 root root -"
  ];

  systemd.services.podman-remux = {
    after = [ "podman-network-yamtrack.service" ];
    requires = [ "podman-network-yamtrack.service" ];
  };

  virtualisation.oci-containers.containers.remux = {
    image = "ghcr.io/lostb1t/remux@sha256:c0f45148df5d5cd5f852f56cf128518f63d63fbe3824e5ad6c3566bb90fc3e64";
    ports = [ "127.0.0.1:8096:3000" ];
    networks = [ "podman" "yamtrack" ];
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
}
