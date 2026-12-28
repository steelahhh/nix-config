{ username, lib, ... }:
{
  ids.uids.lidarr = lib.mkForce 986;
  ids.gids.lidarr = lib.mkForce 986;
  users.users = {
    lidarr.isSystemUser = true;
    sabnzbd.uid = 984;
    slskd.uid = 983;
    soularr = { uid = 982; group = "soularr"; isSystemUser = true; };
    decypharr = { uid = 981; group = "decypharr"; isSystemUser = true; };
    novarr = {
      uid = 979;
      group = "novarr";
      isSystemUser = true;
      home = "/var/lib/novarr-data";
    };
  };
  users.groups = {
    sabnzbd.gid = 984;
    slskd.gid = 983;
    soularr.gid = 982;
    decypharr.gid = 981;
    novarr.gid = 979;
    downloads.gid = 980;
  };
  users.groups.downloads.members = [
    username
    "lidarr"
    "sabnzbd"
    "slskd"
    "soularr"
    "decypharr"
  ];
}
