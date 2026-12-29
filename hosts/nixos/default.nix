{ pkgs, username, ... }:
{
  imports = [
    ./hardware-configuration.nix
  ];

  environment.systemPackages = [
    pkgs.darkhttpd
  ];

  boot.loader.systemd-boot.enable = true;
  boot.loader.efi.canTouchEfiVariables = true;

  # VRAM preservation fails to allocate system memory at suspend without a disk fallback, killing HDMI on resume
  boot.kernelParams = [
    "nvidia.NVreg_TemporaryFilePath=/var/tmp"
    "pm_async=off"
    "mem_sleep_default=s2idle"
    "ramoops_mem_size=8M"
    "ramoops_console_size=1M"
    "ramoops_record_size=1M"
    "ramoops_fsr_size=4K"
    "ramoops_pmsg_size=16K"
  ];

  boot.kernelModules = [ "ramoops" ];
  boot.initrd.kernelModules = [ "ramoops" ];

  networking = {
    hostName = "nixie";
    networkmanager.enable = true;
  };

  services.avahi = {
    enable = true;
    openFirewall = true;
    settings.publish = {
      disable-publishing = false;
      publish-addresses = true;
    };
  };

  time.timeZone = "Europe/Oslo";

  i18n.defaultLocale = "en_GB.UTF-8";
  i18n.extraLocaleSettings = {
    LC_ADDRESS = "nb_NO.UTF-8";
    LC_IDENTIFICATION = "nb_NO.UTF-8";
    LC_MEASUREMENT = "nb_NO.UTF-8";
    LC_MONETARY = "nb_NO.UTF-8";
    LC_NAME = "nb_NO.UTF-8";
    LC_NUMERIC = "nb_NO.UTF-8";
    LC_PAPER = "nb_NO.UTF-8";
    LC_TELEPHONE = "nb_NO.UTF-8";
    LC_TIME = "nb_NO.UTF-8";
  };

  services.xserver.xkb = {
    layout = "us";
    variant = "";
  };

  services.printing.enable = true;

  services.pulseaudio.enable = false;
  security.rtkit.enable = true;
  services.pipewire = {
    enable = true;
    alsa.enable = true;
    alsa.support32Bit = true;
    pulse.enable = true;
  };

  services.tailscale.enable = true;

  services.openssh = {
    enable = true;
    openFirewall = false;
    settings.PasswordAuthentication = false;
    settings.PermitRootLogin = "no";
  };
  networking.firewall.interfaces.tailscale0.allowedTCPPorts = [ 22 ];
  networking.firewall.extraCommands = ''
    iptables -A nixos-fw -p tcp --dport 22 -s 192.168.1.0/24 -j nixos-fw-accept
    ip6tables -A nixos-fw -p tcp --dport 22 -s fd52:968b:86ce::/64 -j nixos-fw-accept
  '';
  networking.firewall.extraStopCommands = ''
    iptables -D nixos-fw -p tcp --dport 22 -s 192.168.1.0/24 -j nixos-fw-accept || true
    ip6tables -D nixos-fw -p tcp --dport 22 -s fd52:968b:86ce::/64 -j nixos-fw-accept || true
  '';

  users.users.${username} = {
    isNormalUser = true;
    description = username;
    openssh.authorizedKeys.keys = import ../ssh-keys.nix;
    extraGroups = [
      "networkmanager"
      "wheel"
      "openrazer"
    ];
    shell = pkgs.zsh;
  };

  home-manager.users.${username} = {
    imports = [ ../../home/nixos/default.nix ];
    home.stateVersion = "25.05";
    home.username = username;
  };

  system.stateVersion = "25.05";
}
