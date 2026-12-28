{ lib, beamPackages }:

let
  version = "0.1.0";

  src = lib.cleanSourceWith {
    src = ./.;
    filter =
      path: _type:
      let
        base = baseNameOf path;
      in
      !(lib.elem base [
        "_build"
        "deps"
        "demo"
        "erl_crash.dump"
        "AGENTS.md"
        "result"
      ]);
  };
in
beamPackages.mixRelease {
  pname = "novarr";
  inherit version src;

  mixFodDeps = beamPackages.fetchMixDeps {
    pname = "novarr-mix-deps";
    inherit version src;
    hash = "sha256-qisgJpaDmvbePEYl+wqE17v+LR+9byFDMpI7LzjEi/k=";
  };

  mixReleaseName = "novarr";

  postInstall = ''
    wrapProgram $out/bin/novarr --prefix PATH : ${
      lib.makeBinPath [
        beamPackages.erlang
        beamPackages.elixir
      ]
    }
  '';

  meta = {
    description = "Native BEAM app launcher for the homeserver";
    mainProgram = "novarr";
    platforms = lib.platforms.linux;
  };
}
