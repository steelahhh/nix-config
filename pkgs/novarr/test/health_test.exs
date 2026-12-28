defmodule Novarr.HealthTest do
  use ExUnit.Case, async: false

  defp serve_once(response) do
    {:ok, listener} = :gen_tcp.listen(0, [:binary, active: false])
    {:ok, {_address, port}} = :inet.sockname(listener)

    spawn(fn ->
      {:ok, socket} = :gen_tcp.accept(listener)
      {:ok, _request} = :gen_tcp.recv(socket, 0, 1_000)
      :gen_tcp.send(socket, response)
      :gen_tcp.close(socket)
      :gen_tcp.close(listener)
    end)

    port
  end

  test "classifies a 200 response as ok" do
    port = serve_once("HTTP/1.1 200 OK\r\ncontent-length: 2\r\nconnection: close\r\n\r\nok")
    assert Novarr.Health.check("127.0.0.1", port, "/", 1_000) == :ok
  end

  test "classifies a 500 response as unhealthy" do
    port = serve_once("HTTP/1.1 500 Internal Server Error\r\nconnection: close\r\n\r\n")
    assert Novarr.Health.check("127.0.0.1", port, "/", 1_000) == :unhealthy
  end

  test "classifies garbage as unhealthy" do
    port = serve_once("not http at all\r\n\r\n")
    assert Novarr.Health.check("127.0.0.1", port, "/", 1_000) == :unhealthy
  end

  test "connection failure returns an error" do
    assert {:error, _reason} = Novarr.Health.check("127.0.0.1", 1, "/", 500)
  end

  test "classifies ok from the status line without waiting for connection close" do
    {:ok, listener} = :gen_tcp.listen(0, [:binary, active: false])
    {:ok, {_address, port}} = :inet.sockname(listener)

    spawn(fn ->
      {:ok, socket} = :gen_tcp.accept(listener)
      {:ok, _request} = :gen_tcp.recv(socket, 0, 1_000)

      :gen_tcp.send(
        socket,
        "HTTP/1.1 200 OK\r\ncontent-length: 2\r\nconnection: keep-alive\r\n\r\nok"
      )

      Process.sleep(5_000)
      :gen_tcp.close(socket)
      :gen_tcp.close(listener)
    end)

    assert Novarr.Health.check("127.0.0.1", port, "/", 1_000) == :ok
  end
end
