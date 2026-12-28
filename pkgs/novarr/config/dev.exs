import Config

tmp = System.tmp_dir!() || "/tmp"
secret = "dev-only-novarr-session-secret-0123456789abcdef0123456789abcdef0123456789abcdef"

config :novarr,
  secret_key_base: secret,
  auth_user: "admin",
  auth_password: "novarr-dev",
  run_dir: Path.join(tmp, "novarr-dev/run"),
  log_dir: Path.join(tmp, "novarr-dev/logs"),
  releases_dir: Path.join(tmp, "novarr-dev/releases"),
  health_grace_ms: 2_000,
  sync_enabled: false,
  cookie_secure: false,
  bootstrap_apps: [
    %{
      app: %{name: "fake", icon: "mdi-flask", port: 7601, repo: "demo/fake", start: "bin/fakeapp"},
      release_dir: Path.expand("../demo/fake-release", __DIR__)
    }
  ]

config :novarr, Novarr.Endpoint,
  http: [ip: {127, 0, 0, 1}, port: 7575],
  secret_key_base: secret,
  debug_errors: true
