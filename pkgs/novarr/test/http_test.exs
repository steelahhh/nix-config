defmodule Novarr.HttpTest do
  use ExUnit.Case, async: false

  defmodule EchoPlug do
    use Plug.Router

    plug(:match)
    plug(:dispatch)

    get "/echo" do
      auth = get_req_header(conn, "authorization") |> List.first() || "none"
      send_resp(conn, 200, auth)
    end

    post "/echo" do
      {:ok, body, conn} = Plug.Conn.read_body(conn)
      send_resp(conn, 200, body)
    end
  end

  setup_all do
    start_supervised!({Bandit, plug: EchoPlug, port: 45_911, ip: {127, 0, 0, 1}})
    :ok
  end

  test "get without token sends no authorization header" do
    assert {:ok, 200, "none"} = Novarr.Http.get("http://127.0.0.1:45911/echo")
  end

  test "get with token sends the forgejo-format header" do
    assert {:ok, 200, "token secret"} =
             Novarr.Http.get("http://127.0.0.1:45911/echo", "secret")
  end

  test "request relays method, headers and body" do
    assert {:ok, 200, _headers, "payload"} =
             Novarr.Http.request(
               :post,
               "http://127.0.0.1:45911/echo",
               [{"content-type", "text/plain"}],
               "payload"
             )
  end

  test "connection failure returns an error" do
    assert {:error, _reason} = Novarr.Http.get("http://127.0.0.1:1/echo")
  end
end
