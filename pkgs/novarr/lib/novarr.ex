defmodule Novarr do
  @moduledoc "Native BEAM app launcher for the homeserver."

  @enforce_keys [:name, :port, :repo, :start]
  defstruct name: nil,
            icon: "mdi-app",
            port: nil,
            repo: nil,
            branch: "main",
            start: nil,
            health: "/",
            needs: []

  @type t :: %__MODULE__{
          name: String.t(),
          icon: String.t(),
          port: integer(),
          repo: String.t(),
          branch: String.t(),
          start: String.t(),
          health: String.t(),
          needs: [String.t()]
        }

  @spec sha256(binary()) :: String.t()
  def sha256(data) when is_binary(data) do
    :crypto.hash(:sha256, data)
    |> Base.encode16(case: :lower)
  end

  @spec verify_file(Path.t(), String.t()) :: :ok | :mismatch | {:error, term()}
  def verify_file(path, expected) do
    case File.read(path) do
      {:ok, data} ->
        if sha256(data) == normalize_digest(expected), do: :ok, else: :mismatch

      {:error, _reason} = error ->
        error
    end
  end

  @spec bind_host() :: String.t()
  def bind_host, do: "127.0.0.1"

  defp normalize_digest(expected) do
    expected
    |> String.trim()
    |> String.split(~r/\s+/)
    |> List.first("")
    |> String.downcase()
  end
end
