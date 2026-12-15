let
  # Dedicated passphrase-less age key (~/.config/age/keys.txt) — required
  # because the launchd decrypt agent runs without a terminal and the SSH
  # keys are passphrase-protected.
  ignis = "age1209n7gem4w6c95yna49rq84we9ryv32lfru52xq4anrq2phj9fdqw0mvtz";
  homeserver = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIFERt4iNMqgI4rFyy//BCLLl/5DwjjyVaouyfm5lErfM";
in
{
  "bookorbit-env.age".publicKeys = [
    ignis
    homeserver
  ];
  "protonvpn-env.age".publicKeys = [
    ignis
    homeserver
  ];
  "slskd-env.age".publicKeys = [
    ignis
    homeserver
  ];
  "digarr-env.age".publicKeys = [
    ignis
    homeserver
  ];
  "listenbrainz-token.age".publicKeys = [ ignis ];
  "gatus-env.age".publicKeys = [
    ignis
    homeserver
  ];
  "caddy-cloudflare-env.age".publicKeys = [
    ignis
    homeserver
  ];
  "homeserver-domain.age".publicKeys = [
    ignis
    homeserver
  ];
  "sabnzbd-secrets.ini.age".publicKeys = [
    ignis
    homeserver
  ];
  "aiostreams-env.age".publicKeys = [
    ignis
    homeserver
  ];
  "airvpn-wg.conf.age".publicKeys = [
    ignis
    homeserver
  ];
  "prowlarr-env.age".publicKeys = [
    ignis
    homeserver
  ];
  "lidarr-env.age".publicKeys = [
    ignis
    homeserver
  ];
  "audiomuse-env.age".publicKeys = [
    ignis
    homeserver
  ];
  "restic-password.age".publicKeys = [
    ignis
    homeserver
  ];
  "storagebox-ssh-key.age".publicKeys = [
    ignis
    homeserver
  ];
  "restic-remote-password.age".publicKeys = [
    ignis
    homeserver
  ];
}
