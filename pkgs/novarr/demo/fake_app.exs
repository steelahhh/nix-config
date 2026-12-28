port = String.to_integer(System.get_env("PORT") || "7601")

{:ok, listener} = :gen_tcp.listen(port, [:binary, active: false, reuseaddr: true])
IO.puts("fake app listening on #{port}")

accept = fn accept ->
  case :gen_tcp.accept(listener) do
    {:ok, socket} ->
      case :gen_tcp.recv(socket, 0, 5_000) do
        {:ok, request} ->
          path = request |> String.split(" ") |> Enum.at(1, "/")
          body = "hello from fake app (path=#{path})"

          :gen_tcp.send(
            socket,
            "HTTP/1.1 200 OK\r\ncontent-type: text/plain\r\ncontent-length: #{byte_size(body)}\r\nconnection: close\r\n\r\n#{body}"
          )

        {:error, _reason} ->
          :ok
      end

      :gen_tcp.close(socket)
      accept.(accept)

    {:error, _reason} ->
      :ok
  end
end

accept.(accept)
