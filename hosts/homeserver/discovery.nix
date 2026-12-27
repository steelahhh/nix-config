{ config, username, ... }:
let
  digarrEnv = config.age.secrets.digarr-env.path;
in
{
  age.secrets.digarr-env.file = ../../secrets/digarr-env.age;

  systemd.tmpfiles.rules = [
    "d /var/lib/digarr 0750 ${username} users -"
    "d /var/lib/digarr/data 0750 ${username} users -"
    "d /var/lib/digarr/backups 0750 ${username} users -"
  ];

  virtualisation.oci-containers.containers.digarr = {
    image = "docker.io/iuliandita/digarr@sha256:a601d7d840864bf9156a920b5c8d2511e823a2a2f2aa26c58c4fa485bc249cf4";
    ports = [ "127.0.0.1:5000:3000" ];
    environment.TZ = config.time.timeZone;
    environmentFiles = [ digarrEnv ];
    volumes = [
      "/var/lib/digarr/data:/app/data"
      "/var/lib/digarr/backups:/app/backups"
    ];
    extraOptions = [
      "--add-host=homeserver:host-gateway"
    ];
  };
}
