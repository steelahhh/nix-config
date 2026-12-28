{ config, lib, pkgs, ... }:
let
  resticLocal = pkgs.writeShellScriptBin "restic" ''
    exec ${pkgs.util-linux}/bin/flock /run/restic-local.lock ${pkgs.restic}/bin/restic "$@"
  '';
  resticRemote = pkgs.writeShellScriptBin "restic" ''
    exec ${pkgs.util-linux}/bin/flock /run/restic-remote.lock ${pkgs.restic}/bin/restic "$@"
  '';
  systemctl = "${config.systemd.package}/bin/systemctl";
  sshd = "${config.programs.ssh.package}/bin/sshd";
in
{
  services.forgejo = {
    enable = true;
    database.type = "postgres";
    settings = {
      server = {
        HTTP_ADDR = "0.0.0.0";
        HTTP_PORT = 3004;
        DOMAIN = "homeserver";
        ROOT_URL = "http://homeserver:3004/";
        SSH_PORT = 22;
        SSH_USER = "forgejo";
      };
      service = {
        DISABLE_REGISTRATION = true;
        REQUIRE_SIGNIN_VIEW = true;
      };
      repository = {
        FORCE_PRIVATE = true;
        DISABLE_HTTP_GIT = true;
        DISABLE_MIGRATIONS = true;
        DISABLED_REPO_UNITS = "repo.packages";
      };
      actions.ENABLED = true;
      packages.ENABLED = false;
      mirror.ENABLED = false;
    };
  };

  age.secrets.forgejo-runner-token.file = ../../secrets/forgejo-runner-token.age;

  services.forgejo-runner.instances.beam = {
    enable = true;
    settings = {
      runner.labels = [ "beam:host" ];
      server.connections.default = {
        url = "http://localhost:3004/";
        uuid = "afda6a64-e25e-4358-9207-ed3111e75fae";
      };
    };
    secrets.server.connections.default.token_url =
      config.age.secrets.forgejo-runner-token.path;
    hostPackages = with pkgs; [
      bash
      coreutils
      findutils
      gnugrep
      gnused
      gnutar
      gzip
      curl
      gawk
      nodejs
      wget
      git
      jq
      beamPackages.erlang
      beamPackages.elixir
      gleam
      beamPackages.rebar3
    ];
  };

  environment.systemPackages = [
    config.services.forgejo.package
    pkgs.git
  ];

  networking.firewall.interfaces.eno1.allowedTCPPorts = [ 3004 ];
  networking.firewall.interfaces.tailscale0.allowedTCPPorts = [ 3004 ];

  services.restic.backups.local = {
    exclude = [
      "/var/lib/forgejo"
      "/srv/backups/postgresql/forgejo*.sql.gz"
    ];
    package = resticLocal;
  };
  services.restic.backups.remote.package = resticRemote;

  systemd.services.postgresqlBackup-forgejo.startAt = lib.mkForce [ ];

  services.openssh.extraConfig = lib.mkAfter ''
    Match All
    Include /run/forgejo-backup-sshd*.conf
  '';

  systemd.services.forgejo-backup = {
    description = "Back up Forgejo state and repositories";
    after = [ "network-online.target" ];
    wants = [ "network-online.target" ];
    path = [ pkgs.coreutils pkgs.procps pkgs.util-linux ];
    serviceConfig.Type = "oneshot";
    script = ''
      set -e
      umask 077
      exec 9>/run/forgejo-backup.lock
      ${pkgs.util-linux}/bin/flock 9

      was_active=0
      runner_was_active=0
      gate_active=0
      cleanup() {
        status=$?
        trap - EXIT
        if [ "$was_active" -eq 1 ]; then
          ${systemctl} start forgejo.service || status=1
        fi
        if [ "$runner_was_active" -eq 1 ]; then
          ${systemctl} start forgejo-runner-beam.service || status=1
        fi
        if [ "$gate_active" -eq 1 ]; then
          ${pkgs.coreutils}/bin/rm -f /run/forgejo-backup-sshd.conf
          ${systemctl} reload sshd.service || status=1
        fi
        exit "$status"
      }
      trap cleanup EXIT
      trap 'exit 1' HUP INT TERM

      state=$(${systemctl} show -p ActiveState --value forgejo.service)
      case "$state" in
        active|activating|failed)
          was_active=1
          ;;
      esac

      runner_state=$(${systemctl} show -p ActiveState --value forgejo-runner-beam.service 2>/dev/null || true)
      case "$runner_state" in
        active|activating)
          runner_was_active=1
          ${systemctl} stop forgejo-runner-beam.service
          ;;
      esac

      gate_active=1
      printf 'DenyUsers forgejo\n' > /run/forgejo-backup-sshd.conf
      ${sshd} -t -f /etc/ssh/sshd_config
      ${systemctl} reload sshd.service

      drain() {
        local pattern=$1
        local remaining=300
        while ${pkgs.procps}/bin/pgrep -u forgejo -f "$pattern" >/dev/null; do
          if [ "$remaining" -le 0 ]; then
            echo "Forgejo processes did not drain within 300 seconds: $pattern" >&2
            return 1
          fi
          ${pkgs.coreutils}/bin/sleep 2
          remaining=$((remaining - 2))
        done
      }

      if [ "$state" = failed ]; then
        ${systemctl} stop forgejo.service
      fi
      drain 'forgejo.* (serv|hook)( |$)|git[ -](receive-pack|upload-pack|upload-archive)'

      case "$state" in
        active|activating|failed|deactivating)
          ${systemctl} stop forgejo.service
          ;;
      esac
      drain '.'

      ${systemctl} start postgresqlBackup-forgejo.service

      status=0
      if ${pkgs.util-linux}/bin/mountpoint -q /mnt/backup; then
        /run/current-system/sw/bin/restic-local backup --tag forgejo \
          /var/lib/forgejo /srv/backups/postgresql/forgejo.sql.gz || status=1
      else
        echo '/mnt/backup is not mounted' >&2
        status=1
      fi
      /run/current-system/sw/bin/restic-remote backup --tag forgejo \
        /var/lib/forgejo /srv/backups/postgresql/forgejo.sql.gz || status=1
      exit "$status"
    '';
  };

  systemd.timers.forgejo-backup = {
    wantedBy = [ "timers.target" ];
    timerConfig = {
      OnCalendar = "05:30";
      Persistent = true;
    };
  };
}
