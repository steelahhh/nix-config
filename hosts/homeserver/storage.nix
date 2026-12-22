{ config, ... }:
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
    "/srv/import" = nas "/import";
    "/mnt/backup" = {
      device = "/dev/disk/by-label/backup";
      fsType = "ext4";
      options = [
        "noatime"
        # Boot even if the drive is missing; the backup job waits for it instead.
        "nofail"
        "x-systemd.device-timeout=30s"
      ];
    };
  };

  services.postgresqlBackup = {
    enable = true;
    databases = [ "bookorbit" "immich" "nextcloud" ];
    location = "/srv/backups/postgresql";
    startAt = "*-*-* 03:00:00";
  };

  age.secrets.restic-password.file = ../../secrets/restic-password.age;
  services.restic.backups.local = {
    repository = "/mnt/backup/restic";
    passwordFile = config.age.secrets.restic-password.path;
    initialize = true;
    paths = [
      "/var/lib"
      "/home"
      "/srv/backups"
      "/srv/books"
      "/srv/bookorbit-dock"
      "/srv/music"
      "/srv/photos"
      "/srv/nextcloud"
      "/srv/slskd-share"
      "/srv/archive"
    ];
    exclude = [
      "/var/lib/postgresql"
      "/var/lib/containers"
      "/var/lib/systemd/coredump"
      "/var/lib/bookorbit/postgres"
    ];
    timerConfig = {
      OnCalendar = "03:30";
      Persistent = true;
    };
    pruneOpts = [ "--keep-daily 14" "--keep-weekly 8" "--keep-monthly 6" ];
  };
  systemd.services.restic-backups-local.unitConfig.RequiresMountsFor = [
    "/mnt/backup"
    "/srv/music"
    "/srv/photos"
    "/srv/nextcloud"
    "/srv/slskd-share"
    "/srv/archive"
  ];

  services.smartd = {
    enable = true;
    devices = [ { device = "/dev/disk/by-id/usb-WD_My_Passport_25E8_575846314135374C365A5434-0:0"; options = "-d sat -d removable"; } ];
  };
  systemd.services.smartd = {
    after = [ "systemd-udev-settle.service" ];
    wants = [ "systemd-udev-settle.service" ];
  };
}
