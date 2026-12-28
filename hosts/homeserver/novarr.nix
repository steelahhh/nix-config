{ config, lib, pkgs, ... }:

let
  novarr = pkgs.callPackage ../../pkgs/novarr { };
in
{
  age.secrets.novarr-env.file = ../../secrets/novarr-env.age;

  systemd.services.novarr = {
    description = "Novarr BEAM app launcher";
    wantedBy = [ "multi-user.target" ];
    after = [ "network-online.target" "forgejo.service" ];
    wants = [ "network-online.target" ];
    restartTriggers = [ config.age.secrets.novarr-env.file ];
    path = [ pkgs.gnutar pkgs.gzip ];
    serviceConfig = {
      ExecStart = "${novarr}/bin/novarr start";
      EnvironmentFile = [ config.age.secrets.novarr-env.path ];
      Environment = [ "RELEASE_COOKIE=novarr" ];
      User = "novarr";
      Group = "novarr";
      StateDirectory = "novarr novarr-data";
      StateDirectoryMode = "0750";
      WorkingDirectory = "/var/lib/novarr-data";
      Restart = "always";
      RestartSec = "5s";
      NoNewPrivileges = true;
      PrivateTmp = true;
      ProtectSystem = "strict";
      ProtectHome = true;
      ReadWritePaths = [
        "/var/lib/novarr"
        "/var/lib/novarr-data"
      ];
    };
  };

  networking.firewall.interfaces.eno1.allowedTCPPorts = [ 7575 ];
  networking.firewall.interfaces.tailscale0.allowedTCPPorts = [ 7575 ];

  services.restic.backups.local.exclude = [
    "/var/lib/novarr/releases"
    "/var/lib/novarr-data/run"
    "/var/lib/novarr-data/logs"
  ];
}
