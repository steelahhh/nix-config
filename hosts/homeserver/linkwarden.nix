{ config, ... }:
{
  age.secrets.linkwarden-env.file = ../../secrets/linkwarden-env.age;

  services.linkwarden = {
    enable = true;
    host = "127.0.0.1";
    port = 3000;
    enableRegistration = true;
    environmentFile = config.age.secrets.linkwarden-env.path;
  };
}
