defmodule Novarr.Http do
  @moduledoc "Minimal outbound HTTP client over OTP :httpc."

  @spec get(String.t(), String.t()) :: {:ok, non_neg_integer(), binary()} | {:error, term()}
  def get(url, token \\ "") do
    case request(:get, url, [{"accept", "application/json"}], "", token) do
      {:ok, status, _headers, body} -> {:ok, status, body}
      {:error, _reason} = error -> error
    end
  end

  @spec request(atom(), String.t(), [{String.t(), String.t()}], binary(), String.t()) ::
          {:ok, non_neg_integer(), [{String.t(), String.t()}], binary()} | {:error, term()}
  def request(method, url, headers, body, token \\ "") do
    headers =
      Enum.map(headers ++ auth_header(token), fn {key, value} ->
        {String.to_charlist(key), String.to_charlist(value)}
      end)

    request_args =
      if body == "" do
        {String.to_charlist(url), headers}
      else
        content_type = header_value(headers, ~c"content-type") || ~c"application/octet-stream"
        {String.to_charlist(url), headers, content_type, body}
      end

    case :httpc.request(method, request_args, [timeout: 10_000, connect_timeout: 5_000],
           body_format: :binary
         ) do
      {:ok, {{_version, status, _reason}, response_headers, response_body}} ->
        {:ok, status, normalize_headers(response_headers), response_body}

      {:ok, {{_version, status, _reason}, response_headers}} ->
        {:ok, status, normalize_headers(response_headers), ""}

      {:error, reason} ->
        {:error, reason}
    end
  end

  defp auth_header(""), do: []
  defp auth_header(token), do: [{"authorization", "token " <> token}]

  defp header_value(headers, name) do
    case List.keyfind(headers, name, 0) do
      {^name, value} -> value
      nil -> nil
    end
  end

  defp normalize_headers(headers) do
    Enum.map(headers, fn {key, value} -> {to_string(key), to_string(value)} end)
  end
end
