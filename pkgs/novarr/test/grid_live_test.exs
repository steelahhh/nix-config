defmodule Novarr.GridLiveTest do
  use ExUnit.Case, async: false

  import Phoenix.ConnTest
  import Phoenix.LiveViewTest

  @endpoint Novarr.Endpoint

  setup do
    Novarr.Status.set(
      %Novarr{name: "gridapp", port: 7631, repo: "x/gridapp", start: "bin/gridapp"},
      :running
    )

    :ok
  end

  defp authed_conn do
    body = URI.encode_query(%{"user" => "test", "password" => "test-pass", "next" => "/"})

    login =
      build_conn()
      |> Plug.Conn.put_req_header("content-type", "application/x-www-form-urlencoded")
      |> post("/login", body)

    assert login.status == 303

    cookie =
      login
      |> Plug.Conn.get_resp_header("set-cookie")
      |> List.first("")
      |> String.split(";")
      |> List.first()

    build_conn() |> Plug.Conn.put_req_header("cookie", cookie)
  end

  test "unauthenticated GET redirects to login" do
    assert {:error, {:redirect, %{to: "/login"}}} = live(build_conn(), "/")
  end

  test "renders the grid with apps and live status" do
    {:ok, view, html} = live(authed_conn(), "/")
    assert html =~ "gridapp"
    assert has_element?(view, ".status.running", "running")
    assert has_element?(view, "a.btn.primary", "open")
  end

  test "control event sets a flash" do
    app = %Novarr{name: "liveapp", port: 7651, repo: "x/liveapp", start: "bin/liveapp"}
    Novarr.Supervisor.reconcile(%{"liveapp" => %{app: app, release: nil}})
    on_exit(fn -> Novarr.Supervisor.reconcile(%{}) end)

    {:ok, view, _html} = live(authed_conn(), "/")

    render_click(view, "control", %{"name" => "liveapp", "action" => "restart"})
    assert has_element?(view, ".flash", "liveapp restarting")
  end

  test "control event with unknown app sets an error flash" do
    {:ok, view, _html} = live(authed_conn(), "/")

    render_click(view, "control", %{"name" => "nope", "action" => "restart"})
    assert has_element?(view, ".flash.error", "unknown app")
  end

  test "status broadcasts update the grid live" do
    {:ok, view, _html} = live(authed_conn(), "/")
    assert has_element?(view, ".status.running", "running")

    Novarr.Status.set(
      %Novarr{name: "gridapp", port: 7631, repo: "x/gridapp", start: "bin/gridapp"},
      :error
    )

    assert has_element?(view, ".status.error", "error")
  end

  test "status removal deletes the card live" do
    {:ok, view, _html} = live(authed_conn(), "/")
    assert has_element?(view, "h2", "gridapp")

    Novarr.Status.forget("gridapp")

    refute has_element?(view, "h2", "gridapp")
  end
end
