defmodule Novarr.Auth do
  @moduledoc "Session-cookie auth with a UI login page; Basic auth still accepted for curl."

  @behaviour Plug

  @impl true
  def init(opts), do: opts

  @impl true
  def call(%{path_info: ["healthz"]} = conn, _opts), do: conn
  def call(%{path_info: ["login"]} = conn, _opts), do: conn

  def call(conn, _opts) do
    with {:ok, user, password} <- configured(),
         true <- authenticated?(conn, user, password) do
      conn
    else
      _ -> deny(conn)
    end
  end

  @spec configured() :: {:ok, String.t(), String.t()} | :error
  def configured do
    case {Application.get_env(:novarr, :auth_user), Application.get_env(:novarr, :auth_password)} do
      {user, password} when is_binary(user) and is_binary(password) -> {:ok, user, password}
      _ -> :error
    end
  end

  @spec valid_credentials?(String.t() | nil, String.t() | nil) :: boolean()
  def valid_credentials?(provided_user, provided_password) do
    with {:ok, user, password} <- configured(),
         true <- secure_compare(to_string(provided_user || ""), user),
         true <- secure_compare(to_string(provided_password || ""), password) do
      true
    else
      _ -> false
    end
  end

  defp authenticated?(conn, user, password) do
    session_user?(conn, user) or basic_auth?(conn, user, password)
  end

  defp session_user?(conn, user) do
    Plug.Conn.get_session(conn, :user) == user
  end

  defp basic_auth?(conn, user, password) do
    with [header] <- Plug.Conn.get_req_header(conn, "authorization"),
         "Basic " <> encoded <- header,
         {:ok, decoded} <- Base.decode64(encoded),
         [provided_user, provided_password] <- String.split(decoded, ":", parts: 2) do
      secure_compare(provided_user, user) and secure_compare(provided_password, password)
    else
      _ -> false
    end
  end

  defp secure_compare(left, right) do
    byte_size(left) == byte_size(right) and Plug.Crypto.secure_compare(left, right)
  end

  defp deny(conn) do
    case conn.method do
      "GET" ->
        next = URI.encode_www_form(conn.request_path)

        conn
        |> Plug.Conn.put_resp_header("location", "/login?next=#{next}")
        |> Plug.Conn.send_resp(303, "see other")
        |> Plug.Conn.halt()

      _method ->
        conn
        |> Plug.Conn.put_resp_header("www-authenticate", ~s(Basic realm="novarr"))
        |> Plug.Conn.send_resp(401, "unauthorized")
        |> Plug.Conn.halt()
    end
  end
end
