{ config, pkgs, ... }:
{
  users.users.nextcloud.uid = 977;
  users.groups.nextcloud.gid = 988;

  services.nextcloud = {
    enable = true;
    package = pkgs.nextcloud35;
    hostName = "files.invalid";
    https = true;
    appstoreEnable = false;
    configureRedis = true;

    database = {
      createLocally = true;
    };

    config = {
      dbtype = "pgsql";
    };

    settings = {
      default_phone_region = "NO";
      trusted_proxies = [ "127.0.0.1" ];
    };

    poolSettings = {
      "pm" = "dynamic";
      "pm.max_children" = "24";
      "pm.start_servers" = "4";
      "pm.min_spare_servers" = "2";
      "pm.max_spare_servers" = "6";
      "pm.max_requests" = "500";
      "pm.status_path" = "/status";
    };
  };

  services.nginx.virtualHosts."files.invalid".listen = [
    { addr = "127.0.0.1"; port = 9200; }
  ];

  fileSystems."/var/lib/nextcloud/data" = {
    device = "/srv/nextcloud/data";
    fsType = "none";
    options = [ "bind" "nofail" "_netdev"
                "x-systemd.requires-mounts-for=/srv/nextcloud" ];
  };

  services.restic.backups.local.exclude = [ "/var/lib/nextcloud/data" ];

  systemd.services = {
    nextcloud-setup.unitConfig.RequiresMountsFor =
      [ "/srv/nextcloud" "/var/lib/nextcloud/data" ];
    nextcloud-update-db.unitConfig.RequiresMountsFor =
      [ "/srv/nextcloud" "/var/lib/nextcloud/data" ];
    nextcloud-cron.unitConfig.RequiresMountsFor =
      [ "/srv/nextcloud" "/var/lib/nextcloud/data" ];
    phpfpm-nextcloud.unitConfig.RequiresMountsFor =
      [ "/srv/nextcloud" "/var/lib/nextcloud/data" ];

    nextcloud-trusted-domain = {
      wantedBy = [ "multi-user.target" ];
      after = [ "nextcloud-setup.service" ];
      before = [ "phpfpm-nextcloud.service" ];
      serviceConfig = {
        Type = "oneshot";
        User = "nextcloud";
        EnvironmentFile = [ config.age.secrets.homeserver-domain.path ];
      };
      script = ''
        /run/current-system/sw/bin/nextcloud-occ config:system:set trusted_domains 1 --value="files.$DOMAIN"
      '';
    };
  };
}
