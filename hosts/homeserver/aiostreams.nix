{ config, ... }:
{
  age.secrets.aiostreams-env.file = ../../secrets/aiostreams-env.age;

  # The image runs as nonroot 65532 (distroless); the data dir must match or
  # DB/cache writes fail with EACCES.
  systemd.tmpfiles.rules = [
    "d /var/lib/aiostreams 0750 65532 65532 -"
  ];

  virtualisation.oci-containers.containers.aiostreams = {
    image = "ghcr.io/tweakapps/aiofin:aiofin-v2.34.1-1";
    ports = [ "8585:3000" ];
    environmentFiles = [ config.age.secrets.aiostreams-env.path ];
    environment = {
      ENABLE_JELLYFIN_API = "true";
      TZ = config.time.timeZone;
      BASE_URL = "http://homeserver:8585";
      DATABASE_URI = "sqlite://./data/db.sqlite";
    };
    volumes = [ "/var/lib/aiostreams:/app/data" ];
    extraOptions = [ "--add-host=homeserver:host-gateway" ];
  };

  networking.firewall.allowedTCPPorts = [ 8585 ];
}
