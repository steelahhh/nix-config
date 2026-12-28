import Config

secret_key_base = String.duplicate("novarr-config-exs-placeholder-overridden-at-runtime", 2)

config :novarr,
  secret_key_base: secret_key_base,
  auth_user: nil,
  auth_password: nil,
  forgejo_url: "http://homeserver:3004",
  forgejo_token: nil,
  forgejo_owner: "sasha",
  marker_path: "novarr.yml",
  releases_dir: "/var/lib/novarr/releases",
  run_dir: "/var/lib/novarr-data/run",
  log_dir: "/var/lib/novarr-data/logs",
  ntfy_url: nil,
  ntfy_topic: nil,
  sync_enabled: true,
  sync_interval_ms: 300_000,
  sync_backoff_ms: [1_000, 5_000, 15_000],
  health_interval_ms: 10_000,
  health_timeout_ms: 2_000,
  health_grace_ms: 30_000,
  max_consecutive_failures: 3,
  max_restarts: 5,
  restart_window_ms: 600_000,
  restart_delays_ms: [5_000, 15_000, 60_000],
  session_max_age_s: 30 * 24 * 60 * 60,
  cookie_secure: true,
  bootstrap_apps: []

config :novarr, Novarr.Endpoint,
  url: [host: "localhost"],
  http: [
    ip: {127, 0, 0, 1},
    port: 7575
  ],
  secret_key_base: secret_key_base,
  adapter: Bandit.PhoenixAdapter,
  server: true,
  check_origin: false,
  live_view: [signing_salt: "novarr-live-view-signing"],
  pubsub_server: Novarr.PubSub

case config_env() do
  :dev -> import_config "dev.exs"
  :test -> import_config "test.exs"
  _ -> :ok
end
