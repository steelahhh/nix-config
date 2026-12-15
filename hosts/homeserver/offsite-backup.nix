{ config, ... }:
{
  age.secrets.storagebox-ssh-key.file = ../../secrets/storagebox-ssh-key.age;
  age.secrets.restic-remote-password.file = ../../secrets/restic-remote-password.age;

  programs.ssh.extraConfig = ''
    Host storagebox
      HostName u753007.your-storagebox.de
      User u753007
      Port 23
      IdentityFile ${config.age.secrets.storagebox-ssh-key.path}
      IdentitiesOnly yes
  '';
  programs.ssh.knownHosts.storagebox = {
    hostNames = [ "[u753007.your-storagebox.de]:23" ];
    publicKey = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIICf9svRenC/PLKIL9nk6K/pxQgoiFC41wTNvoIncOxs";
  };

  services.restic.backups.remote = {
    repository = "sftp:storagebox:restic";
    passwordFile = config.age.secrets.restic-remote-password.path;
    initialize = true;
    paths = config.services.restic.backups.local.paths;
    exclude = config.services.restic.backups.local.exclude;
    timerConfig = {
      OnCalendar = "04:30";
      Persistent = true;
    };
    pruneOpts = [ "--keep-daily 7" "--keep-weekly 4" "--keep-monthly 12" ];
    checkOpts = [ "--read-data-subset=5%" ];
  };
  systemd.services.restic-backups-remote.unitConfig.RequiresMountsFor =
    config.services.restic.backups.remote.paths;
}
