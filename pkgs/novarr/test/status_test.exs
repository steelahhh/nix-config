defmodule Novarr.StatusTest do
  use ExUnit.Case, async: false

  test "set on a new app applies the given status" do
    app = %Novarr{name: "fresh-app", port: 7700, repo: "x/fresh-app", start: "bin/fresh-app"}

    refute Enum.any?(Novarr.Status.all(), &(&1.name == "fresh-app"))

    Novarr.Status.set(app, :running)

    assert Novarr.Status.get("fresh-app").status == :running
    assert Novarr.Status.display(Novarr.Status.get("fresh-app")) == :running
  end

  test "set on an existing app updates the status" do
    app = %Novarr{
      name: "existing-app",
      port: 7701,
      repo: "x/existing-app",
      start: "bin/existing-app"
    }

    Novarr.Status.set(app, :running)
    Novarr.Status.set(app, :error)

    assert Novarr.Status.get("existing-app").status == :error
  end

  test "forget removes the app from status" do
    app = %Novarr{name: "gone-app", port: 7702, repo: "x/gone-app", start: "bin/gone"}
    Novarr.Status.set(app, :running)

    assert Enum.any?(Novarr.Status.all(), &(&1.name == "gone-app"))

    Novarr.Status.forget("gone-app")

    refute Enum.any?(Novarr.Status.all(), &(&1.name == "gone-app"))
  end
end
