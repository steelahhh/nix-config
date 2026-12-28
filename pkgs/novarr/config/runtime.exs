import Config

if config_env() == :prod do
  secret_key_base =
    System.get_env("NOVARR_SECRET_KEY_BASE") || Base.encode64(:crypto.strong_rand_bytes(64))

  config :novarr,
    secret_key_base: secret_key_base,
    auth_user: System.get_env("NOVARR_AUTH_USER"),
    auth_password: System.get_env("NOVARR_AUTH_PASSWORD"),
    forgejo_url: System.get_env("FORGEJO_URL") || "http://homeserver:3004",
    forgejo_token: System.get_env("FORGEJO_TOKEN"),
    forgejo_owner: System.get_env("NOVARR_FORGEJO_OWNER") || "sasha",
    marker_path: System.get_env("NOVARR_MARKER_PATH") || "novarr.yml",
    releases_dir: System.get_env("NOVARR_RELEASES_DIR") || "/var/lib/novarr/releases",
    run_dir: System.get_env("NOVARR_RUN_DIR") || "/var/lib/novarr-data/run",
    log_dir: System.get_env("NOVARR_LOG_DIR") || "/var/lib/novarr-data/logs",
    ntfy_url: System.get_env("NOVARR_NTFY_URL"),
    ntfy_topic: System.get_env("NOVARR_NTFY_TOPIC")

  config :novarr, Novarr.Endpoint,
    secret_key_base: secret_key_base,
    url: [host: System.get_env("NOVARR_HOST") || "localhost"],
    http: [
      ip: {127, 0, 0, 1},
      port: String.to_integer(System.get_env("NOVARR_GRID_PORT") || "7575")
    ]
end
