defmodule Novarr.PlugRouterTest do
  use ExUnit.Case, async: false

  import Plug.Conn
  import Plug.Test

  defmodule BackendPlug do
    use Plug.Router

    plug(:match)
    plug(:dispatch)

    match "/*path" do
      query = if conn.query_string == "", do: "", else: "?" <> conn.query_string
      send_resp(conn, 200, "backend: /" <> Enum.join(conn.path_params["path"], "/") <> query)
    end
  end

  defp authed(conn) do
    put_req_header(conn, "authorization", "Basic " <> Base.encode64("test:test-pass"))
  end

  defp login(conn, user \\ "test", password \\ "test-pass", next \\ "/") do
    body = URI.encode_query(%{"user" => user, "password" => password, "next" => next})
    conn(:post, "/login", body) |> Novarr.PlugRouter.call([])
  end

  defp with_session(conn, response_conn) do
    cookie =
      response_conn
      |> get_resp_header("set-cookie")
      |> List.first("")
      |> String.split(";")
      |> List.first()

    put_req_header(conn, "cookie", cookie)
  end

  setup do
    Novarr.Status.set(
      %Novarr{name: "gridapp", port: 7631, repo: "x/gridapp", start: "bin/gridapp"},
      :running
    )

    :ok
  end

  test "healthz is unauthenticated" do
    conn = conn(:get, "/healthz") |> Novarr.PlugRouter.call([])
    assert conn.status == 200
    assert conn.resp_body == "ok"
  end

  test "unauthenticated POST gets 401 with basic challenge" do
    conn = conn(:post, "/apps/gridapp/restart") |> Novarr.PlugRouter.call([])
    assert conn.status == 401
    assert get_resp_header(conn, "www-authenticate") != []
  end

  test "wrong basic credentials are rejected" do
    conn =
      conn(:post, "/apps/gridapp/restart")
      |> put_req_header("authorization", "Basic " <> Base.encode64("test:wrong"))
      |> Novarr.PlugRouter.call([])

    assert conn.status == 401
  end

  test "login page renders a form" do
    conn = conn(:get, "/login") |> Novarr.PlugRouter.call([])
    assert conn.status == 200
    assert conn.resp_body =~ ~s(<form method="post" action="/login">)
    assert conn.resp_body =~ ~s(name="password")
    assert conn.resp_body =~ ~s(href="/app.css")
  end

  test "login with wrong credentials returns 401 with an error" do
    conn = login(conn(:post, "/login"), "test", "wrong")
    assert conn.status == 401
    assert conn.resp_body =~ "invalid credentials"
  end

  test "login with valid credentials sets a session cookie and redirects" do
    conn = login(conn(:post, "/login"))
    assert conn.status == 303
    assert get_resp_header(conn, "location") == ["/"]
    assert get_resp_header(conn, "set-cookie") != []
  end

  test "login cookie is persistent, secure and http-only" do
    conn = login(conn(:post, "/login"))
    assert [cookie] = get_resp_header(conn, "set-cookie")
    downcased = String.downcase(cookie)
    assert downcased =~ "max-age=2592000"
    assert downcased =~ "secure"
    assert downcased =~ "httponly"
  end

  test "login redirects to a safe next path" do
    conn = login(conn(:post, "/login"), "test", "test-pass", "/apps/gridapp/")
    assert get_resp_header(conn, "location") == ["/apps/gridapp/"]
  end

  test "login refuses an open-redirect next path" do
    conn = login(conn(:post, "/login"), "test", "test-pass", "//evil.example/")
    assert get_resp_header(conn, "location") == ["/"]
  end

  test "logout clears the session" do
    login_conn = login(conn(:post, "/login"))

    logout_conn =
      conn(:get, "/logout")
      |> with_session(login_conn)
      |> Novarr.PlugRouter.call([])

    assert logout_conn.status == 303
    assert get_resp_header(logout_conn, "location") == ["/login"]

    conn =
      conn(:get, "/apps/gridapp/")
      |> with_session(logout_conn)
      |> Novarr.PlugRouter.call([])

    assert conn.status == 303
    assert get_resp_header(conn, "location") |> List.first() =~ "/login"
  end

  test "control endpoint redirects with an error flash for an unknown app" do
    conn = conn(:post, "/apps/nope/restart") |> authed() |> Novarr.PlugRouter.call([])
    assert conn.status == 303
    assert get_resp_header(conn, "location") |> List.first() =~ "error=1"
    assert get_resp_header(conn, "location") |> List.first() =~ "unknown"
  end

  test "control endpoint redirects with an error flash for an unknown action" do
    conn = conn(:post, "/apps/gridapp/dance") |> authed() |> Novarr.PlugRouter.call([])
    assert conn.status == 303
    assert get_resp_header(conn, "location") |> List.first() =~ "error=1"
  end

  test "control success redirects back to the grid with a flash" do
    app = %Novarr{name: "flashapp", port: 7641, repo: "x/flashapp", start: "bin/flashapp"}
    Novarr.Supervisor.reconcile(%{"flashapp" => %{app: app, release: nil}})

    on_exit(fn -> Novarr.Supervisor.reconcile(%{}) end)

    conn = conn(:post, "/apps/flashapp/restart") |> authed() |> Novarr.PlugRouter.call([])
    assert conn.status == 303
    assert get_resp_header(conn, "location") == ["/?msg=flashapp+restarting"]
  end

  test "proxy route redirects unauthenticated GETs to login" do
    conn = conn(:get, "/apps/gridapp/") |> Novarr.PlugRouter.call([])
    assert conn.status == 303
    assert get_resp_header(conn, "location") == ["/login?next=%2Fapps%2Fgridapp%2F"]
  end

  test "proxy route 404s an unknown app" do
    conn = conn(:get, "/apps/nope/") |> authed() |> Novarr.PlugRouter.call([])
    assert conn.status == 404
  end

  test "proxies requests to the app backend" do
    start_supervised!({Bandit, plug: BackendPlug, port: 45_913, ip: {127, 0, 0, 1}})

    Novarr.Status.set(
      %Novarr{name: "proxied", port: 45_913, repo: "x/proxied", start: "bin/proxied"},
      :running
    )

    conn = conn(:get, "/apps/proxied/some/path?x=1") |> authed() |> Novarr.PlugRouter.call([])
    assert conn.status == 200
    assert conn.resp_body == "backend: /some/path?x=1"
  end

  test "incomplete websocket upgrade requests get 400" do
    Novarr.Status.set(
      %Novarr{name: "wsapp", port: 45_914, repo: "x/wsapp", start: "bin/wsapp"},
      :running
    )

    conn =
      conn(:get, "/apps/wsapp/")
      |> put_req_header("upgrade", "websocket")
      |> authed()
      |> Novarr.PlugRouter.call([])

    assert conn.status == 400
    assert conn.resp_body =~ "invalid websocket upgrade"
  end
end
