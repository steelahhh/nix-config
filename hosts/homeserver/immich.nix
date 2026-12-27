{ lib, pkgs, ... }:
{
  hardware.graphics = {
    enable = true;
    extraPackages = [ pkgs.intel-media-driver pkgs.vpl-gpu-rt ];
  };

  services.immich = {
    enable = true;
    host = "127.0.0.1";
    port = 2283;
    mediaLocation = "/srv/photos";
    machine-learning.enable = true;
    accelerationDevices = [ "/dev/dri/renderD128" ];
    environment.LIBVA_DRIVER_NAME = "iHD";
  };

  users.users.immich.extraGroups = [ "render" "video" ];

  systemd.tmpfiles.settings.immich."/srv/photos" = lib.mkForce { };

  fileSystems."/srv/photos/thumbs" = {
    device = "/var/lib/immich-thumbs";
    fsType = "none";
    options = [ "bind" "nofail" "_netdev" "x-systemd.requires-mounts-for=/srv/photos" ];
  };

  systemd.tmpfiles.rules = [
    "d /var/lib/immich-thumbs 0700 immich immich -"
    "f /var/lib/immich-thumbs/.immich 0600 immich immich -"
  ];

  services.restic.backups.local.exclude = [
    "/srv/photos/thumbs"
    "/var/lib/immich-thumbs"
    "/srv/photos/encoded-video"
  ];

  systemd.services.immich-server.unitConfig.RequiresMountsFor = [
    "/srv/photos"
    "/srv/photos/thumbs"
  ];
}
