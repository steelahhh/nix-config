{
  lib,
  gcc14Stdenv,
  cmake,
  ninja,
  fetchFromGitHub,
  cudaPackages,
  cudaArch ? "86",
}:
gcc14Stdenv.mkDerivation {
  pname = "atomic-engine";
  version = "0.1.66-r5";

  src = import ./source.nix { inherit fetchFromGitHub lib; };

  cmakeDir = "../engine";
  dontSetupCUDAToolkitCompilers = true;

  preConfigure = ''
    export CUDAHOSTCXX=$CXX
    cmakeFlagsArray+=("-DCMAKE_CUDA_HOST_COMPILER=$CXX")
  '';

  nativeBuildInputs = [
    cmake
    ninja
    cudaPackages.cuda_nvcc
  ];

  buildInputs = [
    cudaPackages.cuda_cudart
    cudaPackages.libcublas
  ];

  cmakeFlags = [
    "-DSTRATA_ENABLE_CUDA=ON"
    "-DSTRATA_BUILD_POLY=ON"
    "-DSTRATA_BUILD_TESTS=OFF"
    "-DSTRATA_GEOMETRY=q4_lite"
    "-DCMAKE_CUDA_ARCHITECTURES=${cudaArch}"
  ];

  buildPhase = ''
    runHook preBuild
    cmake --build . --target strata-poly -j''${NIX_BUILD_CORES:-8}
    runHook postBuild
  '';

  installPhase = ''
    runHook preInstall
    install -Dm755 strata-poly $out/bin/strata-poly
    runHook postInstall
  '';

  meta = {
    description = "Local inference engine for large MoE models on consumer GPUs, Qwen4-35B-A3B first";
    homepage = "https://github.com/AtomicBot-ai/atomic-engine";
    license = lib.licenses.mit;
    mainProgram = "strata-poly";
    platforms = [ "x86_64-linux" ];
  };
}
