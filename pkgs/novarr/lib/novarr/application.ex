defmodule Novarr.Application do
  @moduledoc "Top-level supervisor: status, app supervisor, pubsub, web endpoint."

  use Application

  @impl true
  def start(_type, _args) do
    children =
      [
        Novarr.Status,
        Novarr.Supervisor,
        {Phoenix.PubSub, name: Novarr.PubSub},
        Novarr.Endpoint
      ] ++ sync_child()

    with {:ok, pid} <-
           Supervisor.start_link(children,
             strategy: :one_for_one,
             name: Novarr.RootSupervisor
           ) do
      spawn(fn -> bootstrap() end)
      {:ok, pid}
    end
  end

  defp sync_child do
    if Application.get_env(:novarr, :sync_enabled, true), do: [Novarr.Sync], else: []
  end

  defp bootstrap do
    desired =
      for entry <- config(:bootstrap_apps, []), into: %{} do
        app = struct(Novarr, entry.app)
        {app.name, %{app: app, release: %{dir: entry.release_dir, id: 0}}}
      end

    if map_size(desired) > 0, do: Novarr.Supervisor.reconcile(desired)
  end

  defp config(key, default), do: Application.get_env(:novarr, key, default)
end
