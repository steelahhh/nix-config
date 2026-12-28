defmodule Novarr.Status do
  @moduledoc "Shared status for every launched app, held in an Agent."

  use Agent

  @type entry :: %{
          name: String.t(),
          icon: String.t(),
          port: integer() | nil,
          needs: [String.t()],
          status: atom(),
          stale: boolean()
        }

  def start_link(_opts \\ []) do
    Agent.start_link(fn -> %{} end, name: __MODULE__)
  end

  @spec set(Novarr.t(), atom()) :: :ok
  def set(%Novarr{} = app, status) do
    Agent.update(__MODULE__, fn state ->
      Map.update(state, app.name, %{entry(app) | status: status}, fn existing ->
        %{existing | status: status, icon: app.icon, port: app.port, needs: app.needs}
      end)
    end)

    broadcast(get(app.name))
  end

  @spec mark_stale(String.t()) :: :ok
  def mark_stale(name), do: put_stale(name, true)

  @spec clear_stale(String.t()) :: :ok
  def clear_stale(name), do: put_stale(name, false)

  @spec forget(String.t()) :: :ok
  def forget(name) do
    Agent.update(__MODULE__, &Map.delete(&1, name))

    if Process.whereis(Novarr.PubSub) do
      Phoenix.PubSub.broadcast(Novarr.PubSub, "status", {:status_removed, name})
    end

    :ok
  end

  @spec get(String.t()) :: entry()
  def get(name) do
    Agent.get(__MODULE__, &Map.get(&1, name, default_entry(name)))
  end

  @spec all() :: [entry()]
  def all do
    Agent.get(__MODULE__, fn state ->
      state |> Map.values() |> Enum.sort_by(& &1.name)
    end)
  end

  @spec display(entry()) :: atom()
  def display(%{status: :error}), do: :error
  def display(%{stale: true}), do: :stale
  def display(%{status: status}), do: status

  defp put_stale(name, stale) do
    Agent.update(__MODULE__, fn state ->
      Map.update(
        state,
        name,
        %{default_entry(name) | stale: stale},
        &Map.put(&1, :stale, stale)
      )
    end)

    broadcast(get(name))
  end

  defp broadcast(entry) do
    if Process.whereis(Novarr.PubSub) do
      Phoenix.PubSub.broadcast(Novarr.PubSub, "status", {:status_changed, entry})
    end

    :ok
  end

  defp entry(%Novarr{} = app) do
    %{
      name: app.name,
      icon: app.icon,
      port: app.port,
      needs: app.needs,
      status: :stopped,
      stale: false
    }
  end

  defp default_entry(name) do
    %{name: name, icon: "mdi-app", port: nil, needs: [], status: :stopped, stale: false}
  end
end
