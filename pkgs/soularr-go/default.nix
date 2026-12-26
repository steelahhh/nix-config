{ lib, buildGoModule }:

buildGoModule {
  pname = "soularr-go";
  version = "0.1.0";

  src = ./.;
  vendorHash = null;
  doCheck = true;

  meta = {
    description = "Independent Soulseek album download and Lidarr import automation";
    mainProgram = "soularr-go";
    platforms = lib.platforms.linux ++ lib.platforms.darwin;
  };
}
