defmodule Novarr.SyncTest do
  use ExUnit.Case, async: false

  @app_a %Novarr{name: "sync-app-a", port: 7611, repo: "x/sync-app-a", start: "bin/a"}
  @app_b %Novarr{name: "sync-app-b", port: 7612, repo: "x/sync-app-b", start: "bin/b"}

  setup do
    Enum.each([@app_a, @app_b], fn app ->
      Novarr.Status.clear_stale(app.name)
      Novarr.Status.forget(app.name)
    end)

    {:ok, log} =
      Agent.start_link(fn ->
        %{
          discovery_tokens: [],
          release_calls: [],
          alerts: [],
          reconciles: [],
          discovery_result: {:ok, %{apps: [], invalid: []}},
          release_result: fn _app -> {:error, :no_release} end
        }
      end)

    {:ok, log: log}
  end

  test "successful sync fetches releases and reconciles", %{log: log} do
    set_discovery(log, ok([@app_a, @app_b]))
    set_releases(log, fn app -> {:ok, %{dir: "/tmp/#{app.name}", id: 1}} end)
    pid = start_sync(log)

    :ok = Novarr.Sync.sync(pid)

    state = Agent.get(log, & &1)
    assert state.discovery_tokens == ["test-token"]

    assert Enum.sort(state.release_calls) == [
             {"sync-app-a", "test-token"},
             {"sync-app-b", "test-token"}
           ]

    assert [desired] = state.reconciles
    assert desired["sync-app-a"].release == %{dir: "/tmp/sync-app-a", id: 1}
    assert desired["sync-app-b"].app == @app_b
    assert Novarr.Sync.catalog_state(pid) == :ok
    assert state.alerts == []
  end

  test "auth failure alerts once per episode and keeps the previous apps", %{log: log} do
    set_discovery(log, ok([@app_a]))
    set_releases(log, fn app -> {:ok, %{dir: "/tmp/#{app.name}", id: 1}} end)
    pid = start_sync(log)

    :ok = Novarr.Sync.sync(pid)
    assert [first_desired] = Agent.get(log, & &1.reconciles)

    set_discovery(log, {:error, :forbidden})
    :ok = Novarr.Sync.sync(pid)
    :ok = Novarr.Sync.sync(pid)

    state = Agent.get(log, & &1)
    assert Novarr.Sync.catalog_state(pid) == :auth_error
    assert length(state.alerts) == 1
    assert hd(state.alerts) =~ "401/403"
    assert state.reconciles == [first_desired]
    refute Novarr.Status.get("sync-app-a").stale
  end

  test "network failure retries 3 times, marks stale, and does not alert", %{log: log} do
    set_discovery(log, ok([@app_a]))
    set_releases(log, fn app -> {:ok, %{dir: "/tmp/#{app.name}", id: 1}} end)
    pid = start_sync(log)

    :ok = Novarr.Sync.sync(pid)

    set_discovery(log, {:error, :network})
    :ok = Novarr.Sync.sync(pid)

    state = Agent.get(log, & &1)
    assert length(state.discovery_tokens) == 1 + 4
    assert Novarr.Sync.catalog_state(pid) == :stale
    assert Novarr.Status.get("sync-app-a").stale
    assert state.alerts == []
    assert length(state.reconciles) == 1
  end

  test "network recovery clears stale and restores ok state", %{log: log} do
    set_discovery(log, ok([@app_a]))
    set_releases(log, fn app -> {:ok, %{dir: "/tmp/#{app.name}", id: 1}} end)
    pid = start_sync(log)

    :ok = Novarr.Sync.sync(pid)

    set_discovery(log, {:error, :network})
    :ok = Novarr.Sync.sync(pid)
    assert Novarr.Status.get("sync-app-a").stale

    set_discovery(log, ok([@app_a]))
    set_releases(log, fn app -> {:ok, %{dir: "/tmp/#{app.name}", id: 2}} end)
    :ok = Novarr.Sync.sync(pid)

    assert Novarr.Sync.catalog_state(pid) == :ok
    refute Novarr.Status.get("sync-app-a").stale

    assert [latest | _] = Agent.get(log, & &1.reconciles)
    assert latest["sync-app-a"].release == %{dir: "/tmp/sync-app-a", id: 2}
  end

  test "invalid discovery alerts each cycle and keeps the previous apps", %{log: log} do
    set_discovery(log, ok([@app_a]))
    set_releases(log, fn app -> {:ok, %{dir: "/tmp/#{app.name}", id: 1}} end)
    pid = start_sync(log)

    :ok = Novarr.Sync.sync(pid)
    assert [first_desired] = Agent.get(log, & &1.reconciles)

    set_discovery(log, {:error, {:invalid, :duplicate_name}})
    :ok = Novarr.Sync.sync(pid)
    :ok = Novarr.Sync.sync(pid)

    state = Agent.get(log, & &1)
    assert length(state.alerts) == 2
    assert Enum.all?(state.alerts, &(&1 =~ "duplicate_name"))
    assert Novarr.Sync.catalog_state(pid) == :ok
    assert state.reconciles == [first_desired]
  end

  test "invalid markers alert but valid apps still sync", %{log: log} do
    set_discovery(log, {:ok, %{apps: [@app_a], invalid: [{"x/bad", :invalid_name}]}})
    set_releases(log, fn app -> {:ok, %{dir: "/tmp/#{app.name}", id: 1}} end)
    pid = start_sync(log)

    :ok = Novarr.Sync.sync(pid)

    state = Agent.get(log, & &1)
    assert [alert] = state.alerts
    assert alert =~ "x/bad"
    assert [desired] = state.reconciles
    assert Map.has_key?(desired, "sync-app-a")
    assert Novarr.Sync.catalog_state(pid) == :ok
  end

  test "apps removed from discovery are forgotten and no longer reconciled", %{log: log} do
    set_discovery(log, ok([@app_a, @app_b]))
    set_releases(log, fn app -> {:ok, %{dir: "/tmp/#{app.name}", id: 1}} end)
    pid = start_sync(log)

    :ok = Novarr.Sync.sync(pid)
    assert Enum.any?(Novarr.Status.all(), &(&1.name == "sync-app-b"))

    set_discovery(log, ok([@app_a]))
    :ok = Novarr.Sync.sync(pid)

    refute Enum.any?(Novarr.Status.all(), &(&1.name == "sync-app-b"))
    assert [latest | _] = Agent.get(log, & &1.reconciles)
    refute Map.has_key?(latest, "sync-app-b")
    assert Map.has_key?(latest, "sync-app-a")
  end

  test "release failure keeps the previous release and marks the app stale", %{log: log} do
    set_discovery(log, ok([@app_a]))
    set_releases(log, fn app -> {:ok, %{dir: "/tmp/#{app.name}", id: 1}} end)
    pid = start_sync(log)

    :ok = Novarr.Sync.sync(pid)

    set_releases(log, fn _app -> {:error, :checksum_mismatch} end)
    :ok = Novarr.Sync.sync(pid)

    state = Agent.get(log, & &1)
    assert [latest, _first] = state.reconciles
    assert latest["sync-app-a"].release == %{dir: "/tmp/sync-app-a", id: 1}
    assert Novarr.Status.get("sync-app-a").stale
    assert Novarr.Sync.catalog_state(pid) == :ok
  end

  test "release failure for a new app reconciles with a nil release", %{log: log} do
    set_discovery(log, ok([@app_b]))
    set_releases(log, fn _app -> {:error, :missing_assets} end)
    pid = start_sync(log)

    :ok = Novarr.Sync.sync(pid)

    assert [desired] = Agent.get(log, & &1.reconciles)
    assert desired["sync-app-b"].release == nil
    assert Novarr.Status.get("sync-app-b").stale
  end

  test "network retry succeeds mid-way", %{log: log} do
    counter = :counters.new(1, [:atomics])

    discoverer = fn token ->
      Agent.update(log, &%{&1 | discovery_tokens: [token | &1.discovery_tokens]})
      :counters.add(counter, 1, 1)

      if :counters.get(counter, 1) < 3 do
        {:error, :network}
      else
        ok([@app_a])
      end
    end

    set_releases(log, fn app -> {:ok, %{dir: "/tmp/#{app.name}", id: 1}} end)
    pid = start_sync(log, discoverer: discoverer)

    :ok = Novarr.Sync.sync(pid)

    assert length(Agent.get(log, & &1.discovery_tokens)) == 3
    assert Novarr.Sync.catalog_state(pid) == :ok
    assert length(Agent.get(log, & &1.reconciles)) == 1
  end

  test "classify_catalog_error maps raw discovery errors to sync failure modes" do
    assert Novarr.Sync.classify_catalog_error(:forbidden) == :forbidden
    assert Novarr.Sync.classify_catalog_error({:http_status, 500}) == :network
    assert Novarr.Sync.classify_catalog_error({:http_status, 503}) == :network

    assert Novarr.Sync.classify_catalog_error({:http_status, 404}) ==
             {:invalid, {:http_status, 404}}

    assert Novarr.Sync.classify_catalog_error(:duplicate_name) == {:invalid, :duplicate_name}
    assert Novarr.Sync.classify_catalog_error(:duplicate_port) == {:invalid, :duplicate_port}

    assert Novarr.Sync.classify_catalog_error(:unexpected_payload) ==
             {:invalid, :unexpected_payload}

    assert Novarr.Sync.classify_catalog_error({:failed_connect, []}) == :network
    assert Novarr.Sync.classify_catalog_error(:timeout) == :network
    assert Novarr.Sync.classify_catalog_error(:econnrefused) == :network
  end

  defp ok(apps), do: {:ok, %{apps: apps, invalid: []}}

  defp start_sync(log, overrides \\ []) do
    base = [
      name: nil,
      sync_on_start: false,
      interval_ms: 3_600_000,
      backoff_ms: [0, 0, 0],
      token: "test-token",
      discoverer: fn token ->
        Agent.update(log, &%{&1 | discovery_tokens: [token | &1.discovery_tokens]})
        Agent.get(log, & &1.discovery_result)
      end,
      release_fetcher: fn app, token ->
        Agent.update(log, &%{&1 | release_calls: [{app.name, token} | &1.release_calls]})
        Agent.get(log, & &1.release_result).(app)
      end,
      reconciler: fn desired ->
        Agent.update(log, &%{&1 | reconciles: [desired | &1.reconciles]})
      end,
      alerter: fn message ->
        Agent.update(log, &%{&1 | alerts: [message | &1.alerts]})
      end
    ]

    start_supervised!({Novarr.Sync, Keyword.merge(base, overrides)})
  end

  defp set_discovery(log, result), do: Agent.update(log, &%{&1 | discovery_result: result})

  defp set_releases(log, result_fun),
    do: Agent.update(log, &%{&1 | release_result: result_fun})
end
