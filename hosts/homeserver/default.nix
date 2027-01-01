{ pkgs, username, ... }:
{
  imports = [
    ./hardware-configuration.nix
    ./disko.nix
    ./storage.nix
    ./immich.nix
    ./offsite-backup.nix
    ./services.nix
    ./bookorbit.nix
    ./aiostreams.nix
    ./remux.nix
    ./arr.nix
    ./usenet.nix
    ./soulseek.nix
    ./soularr-go.nix
    ./discovery.nix
    ./ytzero.nix
    ./monitoring.nix
    ./audiomuse.nix
    ./nextcloud.nix
    ./forgejo.nix
    ./novarr.nix
    ./home-assistant.nix
    ./linkwarden.nix
    ./wallos.nix
    ./yamtrack.nix
  ];

  boot.loader.systemd-boot.enable = true;
  boot.loader.efi.canTouchEfiVariables = true;

  networking.hostName = "homeserver";
  networking.interfaces.eno1.ipv4.addresses = [ {
    address = "192.168.1.162";
    prefixLength = 24;
  } ];
  networking.defaultGateway = "192.168.1.1";
  networking.nameservers = [ "192.168.1.1" ];
  time.timeZone = "Europe/Oslo";

  nix.settings.experimental-features = [
    "nix-command"
    "flakes"
  ];
  nix.settings.trusted-users = [ "@wheel" ];

  users.users.${username} = {
    isNormalUser = true;
    extraGroups = [ "wheel" ];
    openssh.authorizedKeys.keys = import ../ssh-keys.nix;
  };
  security.sudo.wheelNeedsPassword = false;

  services.openssh = {
    enable = true;
    settings.PasswordAuthentication = false;
    settings.PermitRootLogin = "no";
  };

  environment.systemPackages = [
    pkgs.rsync
    pkgs.go
    pkgs.beamPackages.erlang
    pkgs.beamPackages.elixir
    pkgs.gleam
    pkgs.beamPackages.rebar3
  ];

  zramSwap.enable = true;
  services.tailscale.enable = true;
  networking.firewall.trustedInterfaces = [ "tailscale0" ];

  services.avahi = {
    enable = true;
    openFirewall = true;
    settings.server.allow-interfaces = [ "eno1" ];
    settings.publish = {
      disable-publishing = false;
      disable-user-service-publishing = false;
      publish-addresses = true;
    };
  };

  system.autoUpgrade = {
    enable = true;
    flake = "github:steelahhh/nix-config#homeserver";
  };
  nix.gc = {
    automatic = true;
    options = "--delete-older-than 30d";
  };

  age.identityPaths = [ "/etc/agenix/id_pq" ];

  systemd.tmpfiles.rules = [
    "d /etc/agenix 0700 root root -"
    "d /srv/books 2775 ${username} users -"
    "d /srv/backups 0755 root root -"
  ];

  system.stateVersion = "26.11";
}
