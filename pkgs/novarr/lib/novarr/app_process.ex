defmodule Novarr.AppProcess do
  @moduledoc "Owns the lifecycle of one app's BEAM release child process."

  use GenServer

  @reap_after_ms 3_000

  def start_link(app, release \\ nil) do
    GenServer.start_link(__MODULE__, {app, release})
  end

  def child_spec({app, release}) do
    %{
      id: {__MODULE__, app.name},
      start: {__MODULE__, :start_link, [app, release]},
      restart: :temporary
    }
  end

  @spec control(GenServer.server(), :start | :stop | :restart | :rollback) ::
          :ok | {:error, term()}
  def control(pid, action), do: GenServer.call(pid, action)

  @spec reload(GenServer.server(), map()) :: :ok
  def reload(pid, release), do: GenServer.call(pid, {:reload, release})

  @spec name(GenServer.server()) :: String.t()
  def name(pid), do: GenServer.call(pid, :name)

  @impl true
  def init({app, release}) do
    state = %{
      app: app,
      release: release,
      previous_release: nil,
      port: nil,
      os_pid: nil,
      health_ref: nil,
      status: if(release, do: :starting, else: :stopped),
      restarts: [],
      failures: 0,
      grace_until: 0
    }

    if release, do: {:ok, state, {:continue, :spawn}}, else: {:ok, state}
  end

  @impl true
  def handle_continue(:spawn, state) do
    {:noreply, spawn_child(state, state.release)}
  end

  @impl true
  def handle_call(:name, _from, state), do: {:reply, state.app.name, state}

  def handle_call(:start, _from, %{port: nil} = state) do
    {:reply, :ok, spawn_child(state, state.release)}
  end

  def handle_call(:start, _from, state), do: {:reply, :ok, state}

  def handle_call(:stop, _from, state) do
    {:reply, :ok, stop_child(state)}
  end

  def handle_call(:restart, _from, state) do
    state = stop_child(state)
    {:reply, :ok, spawn_child(%{state | restarts: [], failures: 0}, state.release)}
  end

  def handle_call(:rollback, _from, %{previous_release: nil} = state) do
    {:reply, {:error, :no_previous}, state}
  end

  def handle_call(:rollback, _from, state) do
    current = state.release
    state = stop_child(state)
    {:reply, :ok, spawn_child(%{state | previous_release: current}, state.previous_release)}
  end

  def handle_call({:reload, nil}, _from, state), do: {:reply, :ok, state}

  def handle_call({:reload, release}, _from, state) do
    cond do
      is_nil(state.release) ->
        {:reply, :ok, spawn_child(state, release)}

      state.release.id != release.id ->
        previous = state.release
        state = stop_child(state)
        {:reply, :ok, spawn_child(%{state | previous_release: previous}, release)}

      state.status == :error ->
        {:reply, :ok, spawn_child(%{state | restarts: [], failures: 0}, release)}

      true ->
        {:reply, :ok, state}
    end
  end

  @impl true
  def handle_info({port, {:exit_status, _code}}, state) when port == state.port do
    case state.status do
      :stopped -> {:noreply, %{state | port: nil, os_pid: nil}}
      _status -> {:noreply, schedule_restart(%{state | port: nil, os_pid: nil})}
    end
  end

  def handle_info(:restart, %{status: :error} = state), do: {:noreply, state}

  def handle_info(:restart, state) do
    {:noreply, spawn_child(state, state.release)}
  end

  def handle_info({:reap, os_pid}, state) do
    reap(os_pid)
    {:noreply, state}
  end

  def handle_info({:health, ref}, %{health_ref: ref} = state) do
    state = maybe_promote(state)

    new_state =
      case state.status do
        :running -> register_probe(state)
        :starting -> state
        _status -> %{state | health_ref: nil}
      end

    new_state =
      if new_state.health_ref == ref, do: schedule_health(new_state, ref), else: new_state

    {:noreply, new_state}
  end

  def handle_info({:health, _ref}, state), do: {:noreply, state}

  def handle_info(_other, state), do: {:noreply, state}

  @impl true
  def terminate(_reason, state) do
    terminate_child(state.port, state.os_pid)
  end

  defp probe(state) do
    Novarr.Health.check(
      Novarr.bind_host(),
      state.app.port,
      state.app.health,
      config(:health_timeout_ms, 2_000)
    )
  end

  defp register_probe(state) do
    case probe(state) do
      :ok -> %{state | failures: 0}
      _failure -> register_failure(state)
    end
  end

  defp register_failure(state) do
    failures = state.failures + 1

    if failures >= config(:max_consecutive_failures, 3) do
      terminate_child(state.port, state.os_pid)
      schedule_restart(%{state | port: nil, os_pid: nil, failures: 0})
    else
      %{state | failures: failures}
    end
  end

  defp maybe_promote(%{status: :starting, grace_until: grace_until} = state) do
    if System.system_time(:millisecond) >= grace_until do
      Novarr.Status.set(state.app, :running)
      %{state | status: :running}
    else
      state
    end
  end

  defp maybe_promote(state), do: state

  defp spawn_child(%{release: nil} = state, _release), do: %{state | status: :stopped}

  defp spawn_child(state, release) do
    terminate_child(state.port, state.os_pid)
    entry = Path.join(release.dir, state.app.start)
    {port, os_pid} = open_child(entry, state.app)
    Novarr.Status.set(state.app, :starting)
    health_ref = make_ref()

    Process.send_after(
      self(),
      {:health, health_ref},
      config(:health_interval_ms, 10_000)
    )

    %{
      state
      | release: release,
        port: port,
        os_pid: os_pid,
        health_ref: health_ref,
        status: :starting,
        failures: 0,
        grace_until: System.system_time(:millisecond) + config(:health_grace_ms, 30_000)
    }
  end

  defp open_child(entry, app) do
    run_dir = config(:run_dir, "/var/lib/novarr-data/run")
    log_dir = config(:log_dir, "/var/lib/novarr-data/logs")
    File.mkdir_p!(run_dir)
    File.mkdir_p!(log_dir)
    logfile = Path.join(log_dir, "#{app.name}.log")

    inner =
      "cd #{shell_escape(Path.dirname(entry))} && " <>
        "exec env -i PORT=#{app.port} HOST=#{Novarr.bind_host()} " <>
        "PATH=#{shell_escape(System.get_env("PATH") || "")} " <>
        "HOME=#{shell_escape(System.get_env("HOME") || "/tmp")} " <>
        "#{shell_escape(entry)} start >> #{shell_escape(logfile)} 2>&1"

    port =
      Port.open(
        {:spawn_executable, ~c"/bin/sh"},
        [:binary, :exit_status, args: [~c"-c", String.to_charlist(inner)]]
      )

    {:os_pid, os_pid} = Port.info(port, :os_pid)
    {port, os_pid}
  end

  defp shell_escape(value) do
    "'" <> String.replace(value, "'", "'\\''") <> "'"
  end

  defp stop_child(state) do
    Novarr.Status.set(state.app, :stopped)
    terminate_child(state.port, state.os_pid)
    %{state | port: nil, os_pid: nil, health_ref: nil, status: :stopped, failures: 0}
  end

  defp terminate_child(nil, _os_pid), do: :ok

  defp terminate_child(port, os_pid) do
    if is_integer(os_pid), do: System.cmd("kill", [Integer.to_string(os_pid)])
    close_port(port)
    if is_integer(os_pid), do: Process.send_after(self(), {:reap, os_pid}, @reap_after_ms)
    :ok
  end

  defp close_port(port) do
    if Port.info(port) != nil do
      try do
        Port.close(port)
      rescue
        ArgumentError -> :ok
      end
    end

    :ok
  end

  defp reap(os_pid) do
    case System.cmd("kill", ["-0", Integer.to_string(os_pid)], stderr_to_stdout: true) do
      {_output, 0} -> System.cmd("kill", ["-9", Integer.to_string(os_pid)])
      _gone -> :ok
    end
  end

  defp schedule_restart(state) do
    now = System.system_time(:millisecond)
    window_ms = config(:restart_window_ms, 600_000)
    max_restarts = config(:max_restarts, 5)
    window = Enum.reject([now | state.restarts], fn time -> now - time > window_ms end)

    if length(window) > max_restarts do
      Novarr.Status.set(state.app, :error)
      %{state | status: :error, restarts: window}
    else
      delays = config(:restart_delays_ms, [5_000, 15_000, 60_000])
      delay = Enum.at(delays, min(length(window) - 1, length(delays) - 1))
      Process.send_after(self(), :restart, delay)
      Novarr.Status.set(state.app, :starting)
      %{state | status: :starting, restarts: window}
    end
  end

  defp schedule_health(state, ref) do
    Process.send_after(self(), {:health, ref}, config(:health_interval_ms, 10_000))
    state
  end

  defp config(key, default), do: Application.get_env(:novarr, key, default)
end
