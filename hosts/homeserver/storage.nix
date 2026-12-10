{ ... }:
let
  nasOptions = [
    "x-systemd.automount"
    "_netdev"
    # Boot even if the NAS is off; services below wait for it instead.
    "nofail"
    "x-systemd.mount-timeout=30s"
    "noatime"
    "nfsvers=4.1"
  ];
  nas = export: {
    device = "attic:${export}";
    fsType = "nfs";
    options = nasOptions;
  };
in
{
  networking.hosts."192.168.1.154" = [ "attic" ];

  boot.supportedFilesystems = [ "nfs" ];

  fileSystems = {
    "/srv/music" = nas "/music";
    "/srv/photos" = nas "/photos";
    "/srv/nextcloud" = nas "/cloud";
    "/srv/slskd-share" = nas "/slskd_share";
    "/srv/archive" = nas "/archive";
  };
}
