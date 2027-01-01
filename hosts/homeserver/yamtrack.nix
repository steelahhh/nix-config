{ config, pkgs, ... }:
let
  appId = "20000";
  redisId = "20001";
in
{
  age.secrets.yamtrack-env.file = ../../secrets/yamtrack-env.age;

  systemd.tmpfiles.rules = [
    "d /var/lib/yamtrack 0755 root root -"
    "d /var/lib/yamtrack/db 0700 ${appId} ${appId} -"
    "d /var/lib/yamtrack/redis 0700 ${redisId} ${redisId} -"
  ];

  systemd.services = {
    podman-network-yamtrack = {
      description = "podman network yamtrack";
      after = [ "network-online.target" ];
      requires = [ "network-online.target" ];
      wantedBy = [ "multi-user.target" ];
      serviceConfig = {
        Type = "oneshot";
        RemainAfterExit = true;
        ExecStart = "${pkgs.podman}/bin/podman network create yamtrack";
        ExecStop = "${pkgs.podman}/bin/podman network rm yamtrack";
      };
    };
  }
  //
    builtins.mapAttrs
      (_: _: {
        after = [ "podman-network-yamtrack.service" ];
        requires = [ "podman-network-yamtrack.service" ];
      })
      {
        podman-yamtrack = { };
        podman-yamtrack-redis = { };
      };

  virtualisation.oci-containers.containers = {
    yamtrack-redis = {
      image = "docker.io/library/redis:8-alpine@sha256:7c001f908c1ff6b7cb87fabf75dce17abea4de0f4a4a1e26d94a43a7c2a4ddb2";
      networks = [ "yamtrack" ];
      user = "${redisId}:${redisId}";
      extraOptions = [ "--network-alias=redis" ];
      volumes = [ "/var/lib/yamtrack/redis:/data" ];
    };
    yamtrack = {
      image = "ghcr.io/fuzzygrim/yamtrack:0.27.0@sha256:c45b8057eee7f924871edb67463ceab012707a666516be32c5f5ec043ccf19f6";
      dependsOn = [ "yamtrack-redis" ];
      networks = [ "yamtrack" ];
      ports = [ "127.0.0.1:8084:8000" ];
      environmentFiles = [ config.age.secrets.yamtrack-env.path ];
      environment = {
        TZ = config.time.timeZone;
        REDIS_URL = "redis://redis:6379";
        PUID = appId;
        PGID = appId;
        DEBUG = "False";
        REGISTRATION = "False";
        ALLOWED_HOSTS = "localhost,127.0.0.1";
      };
      volumes = [ "/var/lib/yamtrack/db:/yamtrack/db" ];
    };
  };
}
