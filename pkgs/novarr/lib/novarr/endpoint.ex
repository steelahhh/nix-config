defmodule Novarr.Endpoint do
  @moduledoc "Phoenix endpoint: static assets, session, plug gate, and the Phoenix router."

  use Phoenix.Endpoint, otp_app: :novarr

  @session_options [
    store: :cookie,
    key: "_novarr_session",
    signing_salt: "novarr-signing-salt",
    same_site: "Lax"
  ]

  socket("/live", Phoenix.LiveView.Socket, websocket: [connect_info: [session: @session_options]])

  plug(Plug.Static, at: "/", from: {:novarr, "priv/static"})
  plug(Plug.Static, at: "/assets", from: {:phoenix_live_view, "priv/static"})
  plug(Plug.Static, at: "/assets", from: {:phoenix, "priv/static"})

  plug(Plug.Session, @session_options)

  plug(Novarr.PlugGate)
  plug(Novarr.Router)
end
