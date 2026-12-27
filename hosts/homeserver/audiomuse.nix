{ config, pkgs, ... }:
let
  env = config.age.secrets.audiomuse-env.path;
  image = "ghcr.io/neptunehub/audiomuse-ai:3.7.7@sha256:0b46a778c25e7eab0d7362cea521fbbba846b0580f8e055d1b66360e5bb0e746";
  appEnv = {
    TZ = config.time.timeZone;
    POSTGRES_DB = "audiomusedb";
    POSTGRES_HOST = "postgres";
    POSTGRES_PORT = "5432";
    TEMP_DIR = "/app/temp_audio";
  };
in
{
  age.secrets.audiomuse-env.file = ../../secrets/audiomuse-env.age;

  systemd.tmpfiles.rules = [
    "d /var/lib/audiomuse 0755 root root -"
    "d /var/lib/audiomuse/postgres 0700 70 70 -"
    "d /var/lib/audiomuse/temp-flask 0755 root root -"
    "d /var/lib/audiomuse/temp-worker 0755 root root -"
    "d /var/lib/audiomuse/plugins-flask 0755 root root -"
    "d /var/lib/audiomuse/plugins-worker 0755 root root -"
  ];

  systemd.services = {
    podman-network-audiomuse = {
      description = "podman network audiomuse";
      after = [ "network-online.target" ];
      requires = [ "network-online.target" ];
      wantedBy = [ "multi-user.target" ];
      serviceConfig = {
        Type = "oneshot";
        RemainAfterExit = true;
        ExecStart = "${pkgs.podman}/bin/podman network create audiomuse";
        ExecStop = "${pkgs.podman}/bin/podman network rm audiomuse";
      };
    };
  } // builtins.mapAttrs
    (_: _: {
      after = [ "podman-network-audiomuse.service" ];
      requires = [ "podman-network-audiomuse.service" ];
    })
    {
      podman-audiomuse-postgres = { };
      podman-audiomuse-flask = { };
      podman-audiomuse-worker = { };
    };

  virtualisation.oci-containers.containers = {
    audiomuse-postgres = {
      image = "docker.io/library/postgres@sha256:71280c83ff4f237f613c69f706729310e1ab65f70f6c06824bc53ba6b7480875";
      environment = {
        TZ = config.time.timeZone;
        POSTGRES_DB = "audiomusedb";
      };
      environmentFiles = [ env ];
      volumes = [ "/var/lib/audiomuse/postgres:/var/lib/postgresql/data" ];
      extraOptions = [
        "--network=audiomuse"
        "--network-alias=postgres"
      ];
    };
    audiomuse-flask = {
      inherit image;
      dependsOn = [ "audiomuse-postgres" ];
      ports = [ "127.0.0.1:8000:8000" ];
      environment = appEnv // {
        SERVICE_TYPE = "flask";
      };
      environmentFiles = [ env ];
      volumes = [
        "/var/lib/audiomuse/temp-flask:/app/temp_audio"
        "/var/lib/audiomuse/plugins-flask:/app/plugin/installed"
      ];
      extraOptions = [
        "--network=audiomuse"
        "--add-host=homeserver:host-gateway"
      ];
    };
    audiomuse-worker = {
      inherit image;
      dependsOn = [ "audiomuse-postgres" ];
      environment = appEnv // {
        SERVICE_TYPE = "worker";
      };
      environmentFiles = [ env ];
      volumes = [
        "/var/lib/audiomuse/temp-worker:/app/temp_audio"
        "/var/lib/audiomuse/plugins-worker:/app/plugin/installed"
      ];
      extraOptions = [
        "--network=audiomuse"
        "--add-host=homeserver:host-gateway"
      ];
    };
  };
}
