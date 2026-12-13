{
  lib,
  stdenv,
  buildGoModule,
  makeWrapper,
  niri ? null,
  awww ? null,
}:
buildGoModule {
  pname = "wall";
  version = "0.1.0";

  src = ./.;
  vendorHash = "sha256-7K17JaXFsjf163g5PXCb5ng2gYdotnZ2IDKk8KFjNj0=";

  nativeBuildInputs = [ makeWrapper ];

  postInstall = lib.optionalString stdenv.hostPlatform.isLinux ''
    wrapProgram $out/bin/wall --prefix PATH : ${lib.makeBinPath [ niri awww ]}
  '';

  meta = {
    description = "Unsplash wallpapers with history, for niri and macOS";
    mainProgram = "wall";
    platforms = lib.platforms.linux ++ lib.platforms.darwin;
  };
}