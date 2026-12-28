defmodule Novarr.PlugGate do
  @moduledoc "Sends app, proxy and auth paths to the plug router; all else falls through to Phoenix."

  @behaviour Plug

  @impl true
  def init(opts), do: opts

  @impl true
  def call(%{path_info: ["apps" | _rest]} = conn, opts), do: delegate(conn, opts)
  def call(%{path_info: ["login"]} = conn, opts), do: delegate(conn, opts)
  def call(%{path_info: ["logout"]} = conn, opts), do: delegate(conn, opts)
  def call(%{path_info: ["healthz"]} = conn, opts), do: delegate(conn, opts)
  def call(conn, _opts), do: conn

  defp delegate(conn, opts) do
    conn
    |> Novarr.PlugRouter.call(opts)
    |> Plug.Conn.halt()
  end
end
