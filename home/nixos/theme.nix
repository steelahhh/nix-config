{ pkgs, config, ... }:
let
  catppuccinGtk = pkgs.catppuccin-gtk.override {
    variant = "mocha";
    accents = [ "mauve" ];
  };
in
{
  catppuccin = {
    enable = true;
    autoEnable = false;
    flavor = "mocha";
    accent = "mauve";
    gtk.icon.enable = true;
    qt5ct.enable = true;
    rofi.enable = true;
  };

  home.pointerCursor = {
    enable = true;
    gtk.enable = true;
    name = "catppuccin-mocha-dark-cursors";
    package = pkgs.catppuccin-cursors.mochaDark;
    size = 24;
  };

  gtk = {
    enable = true;
    theme = {
      name = "catppuccin-mocha-mauve-standard";
      package = catppuccinGtk;
    };
    gtk4.theme = config.gtk.theme;
    font = {
      name = "Noto Sans";
      size = 11;
    };
    colorScheme = "dark";
  };

  qt = {
    enable = true;
    platformTheme.name = "qtct";
  };
}
