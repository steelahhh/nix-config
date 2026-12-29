{ ... }:
{
  nixpkgs.config.allowUnfreePackages = [ "deconz" ];

  services.home-assistant = {
    enable = true;
    config = {
      mobile_app = { };
    };
    extraComponents = [
      "default_config"
      "deconz"
      "esphome"
      "met"
      "mobile_app"
    ];
  };

  services.deconz = {
    enable = true;
    device = "/dev/serial/by-id/usb-dresden_elektronik_ingenieurtechnik_GmbH_ConBee_II_DE2700905-if00";
    listenAddress = "127.0.0.1";
    httpPort = 8090;
    wsPort = 8443;
    openFirewall = false;
  };
}
