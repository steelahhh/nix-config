{ ... }:
{
  services.flatpak = {
    enable = true;
    runWithoutGui = true;
    remotes = {
      "flathub" = "https://dl.flathub.org/repo/flathub.flatpakrepo";
    };
    packages = [
      "flathub:app/app.zen_browser.zen//stable"
    ];
  };
}
