defmodule Novarr.SupervisorTest do
  use ExUnit.Case, async: false

  import Novarr.TestHelpers

  test "reconcile starts, reloads and stops children" do
    svca = %Novarr{name: "svca", port: 7621, repo: "x/svca", start: "bin/svca"}
    svcb = %Novarr{name: "svcb", port: 7622, repo: "x/svcb", start: "bin/svcb"}

    Novarr.Supervisor.reconcile(%{
      "svca" => %{app: svca, release: nil},
      "svcb" => %{app: svcb, release: nil}
    })

    assert eventually(fn ->
             length(DynamicSupervisor.which_children(Novarr.Supervisor)) == 2
           end)

    assert is_pid(Novarr.Supervisor.find("svca"))
    assert is_pid(Novarr.Supervisor.find("svcb"))

    Novarr.Supervisor.reconcile(%{"svca" => %{app: svca, release: nil}})

    assert eventually(fn ->
             length(DynamicSupervisor.which_children(Novarr.Supervisor)) == 1
           end)

    assert Novarr.Supervisor.find("svcb") == nil

    Novarr.Supervisor.reconcile(%{})

    assert eventually(fn ->
             DynamicSupervisor.which_children(Novarr.Supervisor) == []
           end)
  end
end
