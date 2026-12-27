{ config, ... }:
{
  systemd.tmpfiles.rules = [
    "d /var/lib/ytzero 0750 root root -"
  ];

  virtualisation.oci-containers.containers.ytzero = {
    image = "ghcr.io/pelski/ytzero@sha256:c9989d5c7362f7f8ea0d724ac661f53cea4d39a6158bc22b3a5272033a145a96";
    ports = [ "127.0.0.1:3002:3001" ];
    environment.TZ = config.time.timeZone;
    volumes = [ "/var/lib/ytzero:/data" ];
  };
}
