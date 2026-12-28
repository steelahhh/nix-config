defmodule Novarr.WSProxyTest do
  use ExUnit.Case, async: false

  import Phoenix.ConnTest

  @endpoint Novarr.Endpoint
  @echo_port 45_915

  defmodule EchoSock do
    @behaviour WebSock

    @impl true
    def init(_opts), do: {:ok, nil}

    @impl true
    def handle_in({data, opcode: opcode}, state), do: {:push, {opcode, data}, state}

    @impl true
    def handle_info(_message, state), do: {:ok, state}
  end

  defmodule EchoPlug do
    use Plug.Router

    plug(:match)
    plug(:dispatch)

    match "/*_path" do
      WebSockAdapter.upgrade(conn, EchoSock, [], [])
    end
  end

  setup do
    start_supervised!({Bandit, plug: EchoPlug, port: @echo_port, ip: {127, 0, 0, 1}})

    Novarr.Status.set(
      %Novarr{name: "wsecho", port: @echo_port, repo: "x/wsecho", start: "bin/wsecho"},
      :running
    )

    :ok
  end

  test "relays text and binary frames between client and app backend" do
    {:ok, client} = connect_ws("/apps/wsecho/socket", [{"cookie", login_cookie()}])

    {:ok, client, [{:text, "hello"}]} = roundtrip(client, {:text, "hello"})
    {:ok, _client, [{:binary, <<1, 2, 3>>}]} = roundtrip(client, {:binary, <<1, 2, 3>>})
  end

  test "unauthenticated upgrades are redirected to login" do
    assert {:error, {:http_status, 303}} = connect_ws("/apps/wsecho/socket", [])
  end

  defp login_cookie do
    body = URI.encode_query(%{"user" => "test", "password" => "test-pass", "next" => "/"})

    login =
      build_conn()
      |> Plug.Conn.put_req_header("content-type", "application/x-www-form-urlencoded")
      |> post("/login", body)

    login
    |> Plug.Conn.get_resp_header("set-cookie")
    |> List.first("")
    |> String.split(";")
    |> List.first()
  end

  defp endpoint_port do
    get_in(Application.get_env(:novarr, Novarr.Endpoint), [:http, :port])
  end

  defp connect_ws(path, headers) do
    with {:ok, conn} <- Mint.HTTP.connect(:http, "127.0.0.1", endpoint_port()),
         {:ok, conn, ref} <- Mint.WebSocket.upgrade(:ws, conn, path, headers),
         {:ok, conn, websocket} <- await_upgrade(conn, ref) do
      {:ok, %{conn: conn, ref: ref, websocket: websocket}}
    end
  end

  defp await_upgrade(conn, ref) do
    receive do
      {:tcp, _, _} = message -> finish_upgrade(conn, ref, message)
    after
      5_000 -> {:error, :timeout}
    end
  end

  defp finish_upgrade(conn, ref, message) do
    case Mint.WebSocket.stream(conn, message) do
      {:ok, conn, responses} ->
        with {:status, ^ref, 101} <- List.keyfind(responses, :status, 0),
             {:headers, ^ref, headers} <- List.keyfind(responses, :headers, 0),
             {:ok, conn, websocket} <- Mint.WebSocket.new(conn, ref, 101, headers) do
          {:ok, conn, websocket}
        else
          {:status, ^ref, status} -> {:error, {:http_status, status}}
          _ -> {:error, :bad_handshake}
        end

      {:error, _conn, reason, _responses} ->
        {:error, reason}

      :unknown ->
        await_upgrade(conn, ref)
    end
  end

  defp roundtrip(client, frame) do
    {:ok, websocket, data} = Mint.WebSocket.encode(client.websocket, frame)
    {:ok, conn} = Mint.WebSocket.stream_request_body(client.conn, client.ref, data)
    await_frames(%{client | conn: conn, websocket: websocket})
  end

  defp await_frames(client) do
    receive do
      {:tcp, _, _} = message ->
        {:ok, conn, responses} = Mint.WebSocket.stream(client.conn, message)
        chunk = for {:data, ref, data} <- responses, ref == client.ref, into: "", do: data
        {:ok, websocket, frames} = Mint.WebSocket.decode(client.websocket, chunk)
        client = %{client | conn: conn, websocket: websocket}

        case frames do
          [] -> await_frames(client)
          _ -> {:ok, client, frames}
        end
    after
      5_000 -> {:error, :timeout}
    end
  end
end
