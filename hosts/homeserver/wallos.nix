{ config, ... }:
{
  systemd.tmpfiles.rules = [
    "d /var/lib/wallos 0775 root users -"
    "d /var/lib/wallos/db 0775 33 33 -"
    "d /var/lib/wallos/logos 0775 33 33 -"
  ];

  virtualisation.oci-containers.containers.wallos = {
    image = "docker.io/bellamy/wallos:6.2.1@sha256:4a1307d062877f39b741844dcd9b2ea33aaf7a9abf33590ecc0c72a186377225";
    ports = [ "127.0.0.1:8083:80" ];
    environment.TZ = config.time.timeZone;
    volumes = [
      "/var/lib/wallos/db:/var/www/html/db"
      "/var/lib/wallos/logos:/var/www/html/images/uploads/logos"
    ];
  };
}
