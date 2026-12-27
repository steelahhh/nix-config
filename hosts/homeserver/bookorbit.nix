{
  config,
  lib,
  pkgs,
  username,
  ...
}:
let
  env = config.age.secrets.bookorbit-env.path;
in
{
  age.secrets.bookorbit-env.file = ../../secrets/bookorbit-env.age;

  systemd.tmpfiles.rules = [
    "d /srv/bookorbit-dock 0775 bookorbit users -"
  ];

  services.postgresql.package = pkgs.postgresql_18;
  services.bookorbit = {
    enable = true;
    createDatabaseLocally = true;
    environmentFile = env;
    environment = {
      PORT = 3030;
      APP_URL = "http://homeserver:3030";
      NODE_ENV = "production";
      TZ = config.time.timeZone;
      BOOK_DOCK_PATH = "/srv/bookorbit-dock";
    };
  };

  users.users.bookorbit.extraGroups = [ "users" ];
  systemd.services.bookorbit.serviceConfig = {
    # Module default 0077 would make new book files unreadable by sasha and Samba.
    UMask = lib.mkForce "0002";
  };

  networking.firewall.allowedTCPPorts = [
    3030
  ];
}
