defmodule Novarr.WSProxy do
  @moduledoc "WebSock proxy relaying frames between a client and an app's loopback socket."

  @behaviour WebSock

  @upgrade_timeout_ms 5_000

  @impl true
  def init({port, path, headers}) do
    case connect(port, path, headers) do
      {:ok, state} -> {:ok, state}
      {:error, reason} -> {:stop, reason, 1011, nil}
    end
  end

  @impl true
  def handle_in({data, opcode: opcode}, state) do
    case send_frame(state, {opcode, data}) do
      {:ok, state} -> {:ok, state}
      {:error, reason} -> {:stop, reason, 1011, state}
    end
  end

  @impl true
  def handle_info(message, state) do
    case Mint.WebSocket.stream(state.conn, message) do
      {:ok, conn, responses} -> relay_responses(%{state | conn: conn}, responses)
      {:error, conn, reason, _responses} -> {:stop, reason, 1011, %{state | conn: conn}}
      :unknown -> {:ok, state}
    end
  end

  defp connect(port, path, headers) do
    with {:ok, conn} <- Mint.HTTP.connect(:http, Novarr.bind_host(), port),
         {:ok, conn, ref} <- Mint.WebSocket.upgrade(:ws, conn, path, headers),
         {:ok, state} <- await_upgrade(conn, ref) do
      {:ok, state}
    else
      {:error, conn, reason} -> close_with_error(conn, reason)
      {:error, reason} -> {:error, reason}
    end
  end

  defp await_upgrade(conn, ref) do
    receive do
      {:tcp, _, _} = message -> finish_upgrade(conn, ref, message)
      {:tcp_closed, _} = message -> finish_upgrade(conn, ref, message)
    after
      @upgrade_timeout_ms -> close_with_error(conn, :upgrade_timeout)
    end
  end

  defp finish_upgrade(conn, ref, message) do
    case Mint.WebSocket.stream(conn, message) do
      {:ok, conn, responses} -> complete_upgrade(conn, ref, responses)
      {:error, conn, reason, _responses} -> close_with_error(conn, reason)
      :unknown -> await_upgrade(conn, ref)
    end
  end

  defp complete_upgrade(conn, ref, responses) do
    with {:ok, 101, headers} <- upgrade_response(responses, ref),
         {:ok, conn, websocket} <- Mint.WebSocket.new(conn, ref, 101, headers) do
      {:ok, %{conn: conn, ref: ref, websocket: websocket}}
    else
      {:ok, _status, _headers} -> close_with_error(conn, :upgrade_rejected)
      {:error, conn, reason} -> close_with_error(conn, reason)
      :error -> close_with_error(conn, :upgrade_rejected)
    end
  end

  defp upgrade_response(responses, ref) do
    status = for {:status, ^ref, status} <- responses, do: status
    headers = for {:headers, ^ref, headers} <- responses, do: headers

    case {status, headers} do
      {[status], [headers]} -> {:ok, status, headers}
      _ -> :error
    end
  end

  defp close_with_error(conn, reason) do
    Mint.HTTP.close(conn)
    {:error, reason}
  end

  defp send_frame(state, frame) do
    with {:ok, websocket, data} <- Mint.WebSocket.encode(state.websocket, frame),
         {:ok, conn} <- Mint.WebSocket.stream_request_body(state.conn, state.ref, data) do
      {:ok, %{state | conn: conn, websocket: websocket}}
    else
      {:error, _resource, reason} -> {:error, reason}
    end
  end

  defp relay_responses(state, responses) do
    chunk = for {:data, ref, data} <- responses, ref == state.ref, into: "", do: data

    if chunk == "" do
      {:ok, state}
    else
      relay_data(state, chunk)
    end
  end

  defp relay_data(state, data) do
    case Mint.WebSocket.decode(state.websocket, data) do
      {:ok, websocket, frames} -> handle_frames(%{state | websocket: websocket}, frames, [])
      {:error, websocket, reason} -> {:stop, reason, 1011, %{state | websocket: websocket}}
    end
  end

  defp handle_frames(state, [], pushes) do
    case pushes do
      [] -> {:ok, state}
      _ -> {:push, Enum.reverse(pushes), state}
    end
  end

  defp handle_frames(state, [frame | rest], pushes) do
    case frame do
      {:text, data} -> handle_frames(state, rest, [{:text, data} | pushes])
      {:binary, data} -> handle_frames(state, rest, [{:binary, data} | pushes])
      {:pong, _data} -> handle_frames(state, rest, pushes)
      {:ping, data} -> reply_pong(state, rest, pushes, data)
      {:close, code, reason} -> {:stop, :normal, close_detail(code, reason), state}
      {:error, reason} -> {:stop, reason, 1002, state}
    end
  end

  defp reply_pong(state, rest, pushes, data) do
    case send_frame(state, {:pong, data}) do
      {:ok, state} -> handle_frames(state, rest, pushes)
      {:error, reason} -> {:stop, reason, 1011, state}
    end
  end

  defp close_detail(nil, _reason), do: 1000
  defp close_detail(code, reason), do: {code, reason || ""}
end
