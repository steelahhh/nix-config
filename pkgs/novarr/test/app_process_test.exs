defmodule Novarr.AppProcessTest do
  use ExUnit.Case, async: false

  import Novarr.TestHelpers

  setup do
    dir =
      Path.join(
        System.tmp_dir!(),
        "novarr-app-process-test-#{System.unique_integer([:positive])}"
      )

    File.mkdir_p!(dir)
    on_exit(fn -> File.rm_rf!(dir) end)
    {:ok, dir: dir}
  end

  defp make_release(dir, name, script) do
    release_dir = Path.join(dir, name)
    File.mkdir_p!(Path.join(release_dir, "bin"))
    entry = Path.join(release_dir, "bin/#{name}")
    File.write!(entry, "#!/bin/sh\n" <> script)
    File.chmod!(entry, 0o755)
    %{dir: release_dir, id: 1}
  end

  defp app(name, port) do
    %Novarr{name: name, port: port, repo: "x/#{name}", start: "bin/#{name}", health: "/"}
  end

  test "spawns a child and promotes it to running after the grace period", %{dir: dir} do
    Application.put_env(:novarr, :max_consecutive_failures, 100)

    on_exit(fn -> Application.put_env(:novarr, :max_consecutive_failures, 2) end)

    release = make_release(dir, "sleeper", "exec sleep 30\n")
    sleeper = app("sleeper", 7611)
    {:ok, pid} = start_supervised({Novarr.AppProcess, {sleeper, release}})

    assert eventually(fn -> Novarr.Status.get("sleeper").status == :running end)

    assert :ok = Novarr.AppProcess.control(pid, :stop)
    assert eventually(fn -> Novarr.Status.get("sleeper").status == :stopped end)
  end

  test "a crashing child is restarted and eventually marked error", %{dir: dir} do
    release = make_release(dir, "crasher", "exit 1\n")
    crasher = app("crasher", 7612)
    {:ok, _pid} = start_supervised({Novarr.AppProcess, {crasher, release}})

    assert eventually(fn -> Novarr.Status.get("crasher").status == :error end, 200)
    assert Novarr.Status.display(Novarr.Status.get("crasher")) == :error
  end

  test "reload with the same release id is a no-op", %{dir: dir} do
    Application.put_env(:novarr, :max_consecutive_failures, 100)

    on_exit(fn -> Application.put_env(:novarr, :max_consecutive_failures, 2) end)

    release = make_release(dir, "reloadable", "exec sleep 30\n")
    reloadable = app("reloadable", 7613)
    {:ok, pid} = start_supervised({Novarr.AppProcess, {reloadable, release}})

    assert eventually(fn -> Novarr.Status.get("reloadable").status == :running end)
    port_before = :sys.get_state(pid).port

    assert :ok = Novarr.AppProcess.reload(pid, %{dir: release.dir, id: 1})
    assert :sys.get_state(pid).port == port_before

    new_release = make_release(dir, "reloadable-v2", "exec sleep 30\n")
    assert :ok = Novarr.AppProcess.reload(pid, %{new_release | id: 2})
    assert eventually(fn -> :sys.get_state(pid).release.id == 2 end)
    assert :sys.get_state(pid).port != port_before
  end

  test "rollback restores the previous release", %{dir: dir} do
    Application.put_env(:novarr, :max_consecutive_failures, 100)

    on_exit(fn -> Application.put_env(:novarr, :max_consecutive_failures, 2) end)

    release = make_release(dir, "rollbackable", "exec sleep 30\n")
    rollbackable = app("rollbackable", 7614)
    {:ok, pid} = start_supervised({Novarr.AppProcess, {rollbackable, release}})

    assert eventually(fn -> Novarr.Status.get("rollbackable").status == :running end)

    new_release = make_release(dir, "rollbackable-v2", "exec sleep 30\n")
    assert :ok = Novarr.AppProcess.reload(pid, %{new_release | id: 2})
    assert eventually(fn -> :sys.get_state(pid).release.id == 2 end)

    assert :ok = Novarr.AppProcess.control(pid, :rollback)
    assert eventually(fn -> :sys.get_state(pid).release.id == 1 end)
  end

  test "rollback without a previous release returns an error", %{dir: dir} do
    release = make_release(dir, "fresh", "exec sleep 30\n")
    fresh = app("fresh", 7615)
    {:ok, pid} = start_supervised({Novarr.AppProcess, {fresh, release}})

    assert {:error, :no_previous} = Novarr.AppProcess.control(pid, :rollback)
  end
end
