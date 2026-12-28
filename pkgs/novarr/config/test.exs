import Config

tmp = System.tmp_dir!() || "/tmp"
secret = "test-only-novarr-session-secret-0123456789abcdef0123456789abcdef0123456789abcdef"

config :novarr,
  secret_key_base: secret,
  auth_user: "test",
  auth_password: "test-pass",
  run_dir: Path.join(tmp, "novarr-test/run"),
  log_dir: Path.join(tmp, "novarr-test/logs"),
  releases_dir: Path.join(tmp, "novarr-test/releases"),
  health_interval_ms: 50,
  health_timeout_ms: 500,
  health_grace_ms: 100,
  max_consecutive_failures: 2,
  max_restarts: 2,
  restart_window_ms: 10_000,
  restart_delays_ms: [50, 50, 50],
  sync_enabled: false,
  bootstrap_apps: []

config :novarr, Novarr.Endpoint,
  http: [ip: {127, 0, 0, 1}, port: 45_999],
  secret_key_base: secret,
  server: true
