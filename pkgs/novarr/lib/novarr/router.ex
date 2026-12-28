defmodule Novarr.Router do
  @moduledoc "Phoenix router: the live grid. App, proxy and auth paths go through the plug gate."

  use Phoenix.Router

  import Phoenix.LiveView.Router
  import Plug.Conn

  pipeline :browser do
    plug(:fetch_session)
    plug(:protect_from_forgery)
  end

  scope "/" do
    pipe_through(:browser)

    live_session :auth,
      on_mount: {Novarr.GridLive, :auth},
      root_layout: {Novarr.Layouts, :root} do
      live("/", Novarr.GridLive)
    end
  end
end
