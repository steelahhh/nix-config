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
  };
  users.groups = {
    sabnzbd.gid = 984;
    slskd.gid = 983;
    soularr.gid = 982;
    decypharr.gid = 981;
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
