defmodule Novarr.Supervisor do
  @moduledoc "DynamicSupervisor owning one AppProcess per catalog app."

  use DynamicSupervisor

  def start_link(opts \\ []) do
    DynamicSupervisor.start_link(__MODULE__, :ok, Keyword.put_new(opts, :name, __MODULE__))
  end

  @impl true
  def init(:ok) do
    DynamicSupervisor.init(strategy: :one_for_one)
  end

  @spec reconcile(map()) :: :ok
  def reconcile(desired) when is_map(desired) do
    running = running_children()

    Enum.each(desired, fn {name, %{app: app, release: release}} ->
      case Map.get(running, name) do
        nil -> DynamicSupervisor.start_child(__MODULE__, {Novarr.AppProcess, {app, release}})
        pid -> Novarr.AppProcess.reload(pid, release)
      end
    end)

    running
    |> Enum.reject(fn {name, _pid} -> Map.has_key?(desired, name) end)
    |> Enum.each(fn {_name, pid} -> DynamicSupervisor.terminate_child(__MODULE__, pid) end)

    :ok
  end

  @spec find(String.t()) :: pid() | nil
  def find(name) do
    Enum.find_value(running_children(), fn {child_name, pid} ->
      if child_name == name, do: pid
    end)
  end

  defp running_children do
    for {_id, pid, _type, _modules} <- DynamicSupervisor.which_children(__MODULE__),
        is_pid(pid),
        into: %{},
        do: {Novarr.AppProcess.name(pid), pid}
  end
end
