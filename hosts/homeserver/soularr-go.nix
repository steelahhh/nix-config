{ config, username, pkgs, ... }:

let
  soularrGo = pkgs.callPackage ../../pkgs/soularr-go { };
in
{
  environment.etc."soularr-go/config.toml".source = ./soularr-go-config.toml;

  systemd.services.soularr-go = {
    description = "Soulseek album download and Lidarr import automation";
    wantedBy = [ "multi-user.target" ];
    after = [ "lidarr.service" "slskd.service" "network-online.target" ];
    wants = [ "lidarr.service" "slskd.service" "network-online.target" ];
    unitConfig.RequiresMountsFor = [ "/srv/downloads/slskd" ];
    serviceConfig = {
      ExecStart = "${soularrGo}/bin/soularr-go -config /etc/soularr-go/config.toml";
      EnvironmentFile = [
        config.age.secrets.lidarr-env.path
        config.age.secrets.slskd-env.path
      ];
      User = "soularr";
      Group = "soularr";
      StateDirectory = "soularr-go";
      StateDirectoryMode = "0750";
      WorkingDirectory = "/var/lib/soularr-go";
      Restart = "on-failure";
      RestartSec = "5s";
      NoNewPrivileges = true;
      PrivateTmp = true;
      ProtectSystem = "strict";
      ProtectHome = true;
      ReadWritePaths = [ "/var/lib/soularr-go" ];
    };
  };

  networking.firewall.allowedTCPPorts = [ 8265 ];
}
