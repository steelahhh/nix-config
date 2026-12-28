defmodule Novarr.Sync do
  @moduledoc "Periodic Forgejo sync: app discovery, releases, reconcile, and failure alerts."

  use GenServer

  @default_interval_ms 300_000
  @default_backoff_ms [1_000, 5_000, 15_000]

  @auth_alert "novarr: Forgejo auth failed (401/403) — check FORGEJO_TOKEN"

  @invalid_reasons [:duplicate_name, :duplicate_port, :unexpected_payload]

  def start_link(opts \\ []) do
    case Keyword.get(opts, :name, __MODULE__) do
      nil -> GenServer.start_link(__MODULE__, opts)
      name -> GenServer.start_link(__MODULE__, opts, name: name)
    end
  end

  @spec sync(GenServer.server()) :: :ok
  def sync(pid \\ __MODULE__), do: GenServer.call(pid, :sync, :infinity)

  @spec catalog_state(GenServer.server()) :: :ok | :auth_error | :stale
  def catalog_state(pid \\ __MODULE__), do: GenServer.call(pid, :catalog_state)

  @spec classify_catalog_error(term()) :: :forbidden | :network | {:invalid, term()}
  def classify_catalog_error(:forbidden), do: :forbidden
  def classify_catalog_error({:http_status, status}) when status in 500..599, do: :network
  def classify_catalog_error({:http_status, _} = reason), do: {:invalid, reason}
  def classify_catalog_error(reason) when reason in @invalid_reasons, do: {:invalid, reason}
  def classify_catalog_error(_reason), do: :network

  @impl true
  def init(opts) do
    state = %{
      interval_ms:
        Keyword.get(
          opts,
          :interval_ms,
          Application.get_env(:novarr, :sync_interval_ms, @default_interval_ms)
        ),
      backoff_ms:
        Keyword.get(
          opts,
          :backoff_ms,
          Application.get_env(:novarr, :sync_backoff_ms, @default_backoff_ms)
        ),
      token: Keyword.get(opts, :token, Application.get_env(:novarr, :forgejo_token)),
      discoverer: Keyword.get(opts, :discoverer, default_discoverer()),
      release_fetcher: Keyword.get(opts, :release_fetcher, default_release_fetcher()),
      reconciler: Keyword.get(opts, :reconciler, &Novarr.Supervisor.reconcile/1),
      alerter: Keyword.get(opts, :alerter, default_alerter()),
      catalog: nil,
      releases: %{},
      catalog_state: :ok,
      auth_alerted: false
    }

    if Keyword.get(opts, :sync_on_start, true) do
      {:ok, state, {:continue, :sync}}
    else
      {:ok, state}
    end
  end

  @impl true
  def handle_continue(:sync, state), do: {:noreply, state |> run_cycle() |> schedule()}

  @impl true
  def handle_info(:sync, state), do: {:noreply, state |> run_cycle() |> schedule()}

  @impl true
  def handle_call(:sync, _from, state), do: {:reply, :ok, run_cycle(state)}

  @impl true
  def handle_call(:catalog_state, _from, state), do: {:reply, state.catalog_state, state}

  defp schedule(state) do
    Process.send_after(self(), :sync, state.interval_ms)
    state
  end

  defp run_cycle(state) do
    case discover(state) do
      {:ok, result} ->
        alert_invalid_markers(state, result.invalid)
        forget_removed(state.catalog, result.apps)

        %{state | catalog: result.apps, catalog_state: :ok, auth_alerted: false}
        |> sync_releases(result.apps)

      {:error, :forbidden} ->
        state = %{state | catalog_state: :auth_error}

        if state.auth_alerted do
          state
        else
          state.alerter.(@auth_alert)
          %{state | auth_alerted: true}
        end

      {:error, :network} ->
        Enum.each(state.catalog || [], fn app -> Novarr.Status.mark_stale(app.name) end)
        %{state | catalog_state: :stale}

      {:error, {:invalid, reason}} ->
        state.alerter.("novarr: discovery invalid (#{inspect(reason)}) — keeping previous apps")
        state
    end
  end

  defp alert_invalid_markers(_state, []), do: :ok

  defp alert_invalid_markers(state, invalid) do
    repos = Enum.map_join(invalid, ", ", fn {repo, _reason} -> repo end)
    state.alerter.("novarr: invalid novarr.yml in: #{repos} — skipped")
  end

  defp forget_removed(nil, _apps), do: :ok

  defp forget_removed(previous, apps) do
    names = MapSet.new(apps, & &1.name)

    previous
    |> Enum.reject(&MapSet.member?(names, &1.name))
    |> Enum.each(&Novarr.Status.forget(&1.name))
  end

  defp discover(%{token: nil}), do: {:error, :forbidden}
  defp discover(state), do: discover(state, state.backoff_ms)

  defp discover(state, []), do: state.discoverer.(state.token)

  defp discover(state, [delay | rest]) do
    case state.discoverer.(state.token) do
      {:error, :network} ->
        Process.sleep(delay)
        discover(state, rest)

      result ->
        result
    end
  end

  defp sync_releases(state, apps) do
    {desired, releases} =
      Enum.reduce(apps, {%{}, state.releases}, fn app, {desired, releases} ->
        case state.release_fetcher.(app, state.token) do
          {:ok, release} ->
            Novarr.Status.clear_stale(app.name)

            {Map.put(desired, app.name, %{app: app, release: release}),
             Map.put(releases, app.name, release)}

          {:error, _reason} ->
            Novarr.Status.mark_stale(app.name)
            release = Map.get(releases, app.name)
            {Map.put(desired, app.name, %{app: app, release: release}), releases}
        end
      end)

    state.reconciler.(desired)
    %{state | releases: Map.take(releases, Map.keys(desired))}
  end

  defp default_discoverer do
    fn token ->
      case Novarr.Catalog.discover(token) do
        {:ok, result} -> {:ok, result}
        {:error, reason} -> {:error, classify_catalog_error(reason)}
      end
    end
  end

  defp default_release_fetcher do
    fn app, token -> Novarr.Releases.fetch(app, token) end
  end

  defp default_alerter do
    fn message ->
      url = Application.get_env(:novarr, :ntfy_url)
      topic = Application.get_env(:novarr, :ntfy_topic)

      if is_binary(url) and is_binary(topic) do
        Novarr.Http.request(
          :post,
          "#{String.trim_trailing(url, "/")}/#{topic}",
          [{"content-type", "text/plain"}],
          message,
          ""
        )
      end

      :ok
    end
  end
end
