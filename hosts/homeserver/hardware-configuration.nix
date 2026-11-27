# Placeholder until nixos-anywhere regenerates this file in the bare-metal
# install (phase 4 of docs/homeserver-bare-metal-plan.md). Disk layout lives
# in ./disko.nix; this file only carries what disko doesn't own.
{ lib, ... }:
{
  nixpkgs.hostPlatform = lib.mkDefault "x86_64-linux";
  hardware.cpu.intel.updateMicrocode = lib.mkDefault true;
}
