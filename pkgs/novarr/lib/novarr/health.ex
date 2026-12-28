defmodule Novarr.Health do
  @moduledoc "Loopback HTTP health probe for a launched app."

  @spec check(String.t(), integer(), String.t(), integer()) ::
          :ok | :unhealthy | {:error, term()}
  def check(host, port, path, timeout_ms) do
    with {:ok, address} <- parse_address(host),
         {:ok, socket} <- :gen_tcp.connect(address, port, [:binary, active: false], timeout_ms),
         :ok <-
           :gen_tcp.send(
             socket,
             "GET #{path} HTTP/1.1\r\nHost: #{host}\r\nConnection: close\r\n\r\n"
           ),
         {:ok, status_line} <- recv_status_line(socket, timeout_ms, "") do
      :gen_tcp.close(socket)
      classify(status_line)
    else
      {:error, _reason} = error -> error
    end
  end

  defp recv_status_line(socket, timeout_ms, acc) do
    case :gen_tcp.recv(socket, 0, timeout_ms) do
      {:ok, data} ->
        acc = acc <> data

        case String.split(acc, "\r\n", parts: 2) do
          [line, _rest] -> {:ok, line}
          _ -> recv_status_line(socket, timeout_ms, acc)
        end

      {:error, reason} ->
        {:error, reason}
    end
  end

  defp parse_address(host) do
    case :inet.parse_address(String.to_charlist(host)) do
      {:ok, address} -> {:ok, address}
      {:error, reason} -> {:error, reason}
    end
  end

  defp classify(status_line) do
    with ["HTTP/" <> _version, code | _rest] <- String.split(status_line, " ", parts: 3),
         {status, _rest} <- Integer.parse(code) do
      if status < 500, do: :ok, else: :unhealthy
    else
      _ -> :unhealthy
    end
  end
end
