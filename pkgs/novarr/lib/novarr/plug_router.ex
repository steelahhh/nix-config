defmodule Novarr.PlugRouter do
  @moduledoc "Authenticated grid, control endpoints and reverse proxy for launched apps."

  use Plug.Router

  @hop_by_hop ~w(connection keep-alive proxy-authenticate proxy-authorization te trailer
    transfer-encoding upgrade host content-length)

  @ws_handshake_skip @hop_by_hop ++
                       ~w(authorization sec-websocket-key sec-websocket-version sec-websocket-extensions)

  @methods %{
    "GET" => :get,
    "HEAD" => :head,
    "POST" => :post,
    "PUT" => :put,
    "DELETE" => :delete,
    "OPTIONS" => :options,
    "PATCH" => :patch
  }

  plug(:put_secret_key_base)

  plug(Plug.Session,
    store: :cookie,
    key: "_novarr_session",
    signing_salt: "novarr-signing-salt",
    same_site: "Lax"
  )

  plug(:fetch_novarr_session)
  plug(Novarr.Auth)
  plug(:match)
  plug(:dispatch)

  get "/healthz" do
    send_resp(conn, 200, "ok")
  end

  get "/login" do
    params = URI.decode_query(conn.query_string)

    conn
    |> put_resp_content_type("text/html")
    |> send_resp(200, Novarr.Login.page(safe_next(params["next"])))
  end

  post "/login" do
    {:ok, body, conn} = Plug.Conn.read_body(conn)
    params = URI.decode_query(body)
    next = safe_next(params["next"])

    if Novarr.Auth.valid_credentials?(params["user"], params["password"]) do
      conn
      |> Plug.Conn.put_session(:user, params["user"])
      |> Plug.Conn.configure_session(renew: true)
      |> redirect_to(next)
    else
      conn
      |> put_resp_content_type("text/html")
      |> send_resp(401, Novarr.Login.page(next, "invalid credentials"))
    end
  end

  get "/logout" do
    conn
    |> Plug.Conn.clear_session()
    |> redirect_to("/login")
  end

  post "/apps/:name/:action" do
    name = conn.path_params["name"]
    action = conn.path_params["action"]

    case Novarr.Controls.control(name, action) do
      :ok ->
        redirect_to(
          conn,
          "/?" <> URI.encode_query(%{"msg" => "#{name} #{Novarr.Controls.past_tense(action)}"})
        )

      {:error, reason} ->
        query =
          URI.encode_query(%{
            "msg" => Novarr.Controls.error_message(reason, name),
            "error" => "1"
          })

        redirect_to(conn, "/?" <> query)
    end
  end

  match "/apps/:name/*rest" do
    proxy(conn, conn.path_params["name"], conn.path_params["rest"])
  end

  def put_secret_key_base(conn, _opts) do
    %{conn | secret_key_base: Application.get_env(:novarr, :secret_key_base)}
  end

  def fetch_novarr_session(conn, _opts), do: Plug.Conn.fetch_session(conn)

  defp redirect_to(conn, path) do
    conn
    |> Plug.Conn.put_resp_header("location", path)
    |> send_resp(303, "see other")
  end

  defp safe_next("//" <> _rest), do: "/"
  defp safe_next("/" <> _rest = path), do: path
  defp safe_next(_other), do: "/"

  defp proxy(conn, name, rest) do
    entry = Novarr.Status.get(name)

    cond do
      is_nil(entry.port) ->
        send_resp(conn, 404, "unknown app")

      websocket?(conn) ->
        upgrade(conn, entry.port, rest)

      true ->
        forward(conn, entry.port, rest)
    end
  end

  defp websocket?(conn) do
    conn
    |> get_req_header("upgrade")
    |> Enum.any?(&(String.downcase(&1) == "websocket"))
  end

  defp upgrade(conn, port, rest) do
    case WebSockAdapter.UpgradeValidation.validate_upgrade(conn) do
      :ok ->
        WebSockAdapter.upgrade(
          conn,
          Novarr.WSProxy,
          {port, backend_path(rest, conn.query_string), websocket_headers(conn)},
          []
        )

      {:error, reason} ->
        send_resp(conn, 400, "invalid websocket upgrade: #{reason}")
    end
  end

  defp websocket_headers(conn) do
    for {key, value} <- conn.req_headers,
        String.downcase(key) not in @ws_handshake_skip,
        do: {key, value}
  end

  defp forward(conn, port, rest) do
    with {:ok, method} <- method_atom(conn.method),
         {:ok, body, conn} <- Plug.Conn.read_body(conn) do
      relay(conn, method, backend_url(port, rest, conn.query_string), request_headers(conn), body)
    else
      :error -> send_resp(conn, 405, "method not allowed")
      {:error, reason} -> send_resp(conn, 400, "bad request: #{inspect(reason)}")
    end
  end

  defp relay(conn, method, url, headers, body) do
    case Novarr.Http.request(method, url, headers, body) do
      {:ok, status, response_headers, response_body} ->
        conn
        |> Plug.Conn.merge_resp_headers(filter_headers(response_headers))
        |> send_resp(status, response_body)

      {:error, reason} ->
        send_resp(conn, 502, "backend error: #{inspect(reason)}")
    end
  end

  defp backend_url(port, rest, query_string) do
    "http://#{Novarr.bind_host()}:#{port}#{backend_path(rest, query_string)}"
  end

  defp backend_path(rest, query_string) do
    path = "/" <> Enum.join(rest, "/")
    if query_string == "", do: path, else: path <> "?" <> query_string
  end

  defp request_headers(conn) do
    filter_headers(conn.req_headers)
  end

  defp filter_headers(headers) do
    for {key, value} <- headers,
        String.downcase(key) not in @hop_by_hop,
        do: {key, value}
  end

  defp method_atom(method) do
    case Map.fetch(@methods, method) do
      {:ok, atom} -> {:ok, atom}
      :error -> :error
    end
  end
end
