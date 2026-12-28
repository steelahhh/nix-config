defmodule Novarr.Catalog do
  @moduledoc "Discovers apps from Forgejo repos opted in with a novarr.yml marker."

  @name_format ~r/^[a-z0-9][a-z0-9-]*$/
  @page_size 50

  @type result :: %{apps: [Novarr.t()], invalid: [{String.t(), term()}]}

  @spec discover(String.t(), keyword()) :: {:ok, result()} | {:error, term()}
  def discover(token, opts \\ []) do
    fetcher = Keyword.get(opts, :fetcher, &Novarr.Http.get/2)

    with {:ok, repos} <- list_repos(fetcher, token),
         {:ok, result} <- fetch_markers(repos, fetcher, token) do
      validate_unique(result)
    end
  end

  @spec parse_marker(String.t(), String.t()) :: {:ok, Novarr.t()} | {:error, term()}
  def parse_marker(yaml, full_name) do
    case :yamerl_constr.string(yaml, [{:str_node_as_binary, true}, {:map_node_format, :map}]) do
      [doc] -> validate_entry(doc, full_name)
      [] -> {:error, :empty_document}
      _docs -> {:error, :multiple_documents}
    end
  catch
    kind, reason -> {:error, {:yaml, {kind, reason}}}
  end

  defp list_repos(fetcher, token), do: list_page(fetcher, token, 1, [])

  defp list_page(fetcher, token, page, acc) do
    owner = Application.get_env(:novarr, :forgejo_owner, "sasha")

    url =
      "#{forgejo_url()}/api/v1/repos/search?uid=#{URI.encode_www_form(owner)}" <>
        "&limit=#{@page_size}&page=#{page}"

    case fetcher.(url, token) do
      {:ok, 200, body} ->
        decode_list_page(body, fetcher, token, page, acc)

      {:ok, status, _body} when status in [401, 403] ->
        {:error, :forbidden}

      {:ok, status, _body} ->
        {:error, {:http_status, status}}

      {:error, reason} ->
        {:error, reason}
    end
  end

  defp decode_list_page(body, fetcher, token, page, acc) do
    case Jason.decode(body) do
      {:ok, %{"data" => repos}} when is_list(repos) ->
        accumulate_page(repos, fetcher, token, page, acc)

      _ ->
        {:error, :unexpected_payload}
    end
  end

  defp accumulate_page(repos, fetcher, token, page, acc) do
    acc = acc ++ repos

    if length(repos) < @page_size,
      do: {:ok, acc},
      else: list_page(fetcher, token, page + 1, acc)
  end

  defp fetch_markers(repos, fetcher, token) do
    marker = Application.get_env(:novarr, :marker_path, "novarr.yml")

    Enum.reduce_while(repos, {:ok, %{apps: [], invalid: []}}, fn repo, {:ok, acc} ->
      process_repo(repo, marker, fetcher, token, acc)
    end)
  end

  defp process_repo(%{"full_name" => full_name, "empty" => true}, _marker, _fetcher, _token, acc)
       when is_binary(full_name),
       do: {:cont, {:ok, acc}}

  defp process_repo(%{"full_name" => full_name} = repo, marker, fetcher, token, acc)
       when is_binary(full_name) and full_name != "",
       do: fetch_marker(repo, full_name, marker, fetcher, token, acc)

  defp process_repo(_repo, _marker, _fetcher, _token, acc), do: {:cont, {:ok, acc}}

  defp fetch_marker(repo, full_name, marker, fetcher, token, acc) do
    branch = Map.get(repo, "default_branch") || "main"

    url =
      "#{forgejo_url()}/api/v1/repos/#{encode_repo(full_name)}/contents/#{URI.encode_www_form(marker)}" <>
        "?ref=#{URI.encode_www_form(branch)}"

    case fetcher.(url, token) do
      {:ok, 200, body} ->
        case decode_content(body) do
          {:ok, yaml} -> collect(parse_marker(yaml, full_name), full_name, acc)
          {:error, reason} -> skip_invalid(acc, full_name, reason)
        end

      {:ok, 404, _body} ->
        {:cont, {:ok, acc}}

      {:ok, status, _body} when status in [401, 403] ->
        {:halt, {:error, :forbidden}}

      {:ok, status, _body} ->
        {:halt, {:error, {:http_status, status}}}

      {:error, reason} ->
        {:halt, {:error, reason}}
    end
  end

  defp collect({:ok, app}, _full_name, acc), do: {:cont, {:ok, %{acc | apps: acc.apps ++ [app]}}}
  defp collect({:error, reason}, full_name, acc), do: skip_invalid(acc, full_name, reason)

  defp skip_invalid(acc, full_name, reason),
    do: {:cont, {:ok, %{acc | invalid: acc.invalid ++ [{full_name, reason}]}}}

  defp decode_content(body) do
    with {:ok, %{"content" => content, "encoding" => "base64"}} <- Jason.decode(body),
         {:ok, yaml} <- Base.decode64(content) do
      {:ok, yaml}
    else
      _ -> {:error, :unexpected_payload}
    end
  end

  defp validate_unique(%{apps: apps} = result) do
    names = Enum.map(apps, & &1.name)
    ports = Enum.map(apps, & &1.port)

    cond do
      length(Enum.uniq(names)) != length(names) -> {:error, :duplicate_name}
      length(Enum.uniq(ports)) != length(ports) -> {:error, :duplicate_port}
      true -> {:ok, result}
    end
  end

  defp validate_entry(entry, full_name) when is_map(entry) do
    default_name = full_name |> String.split("/", parts: 2) |> List.last()

    with {:ok, name} <- string(entry, "name", default_name),
         :ok <- name_format(name),
         {:ok, port} <- integer(entry, "port"),
         :ok <- port_range(port),
         {:ok, start} <- string(entry, "start"),
         :ok <- needs_format(Map.get(entry, "needs", [])) do
      {:ok,
       struct(Novarr,
         name: name,
         icon: Map.get(entry, "icon", "mdi-app"),
         port: port,
         repo: full_name,
         start: start,
         health: Map.get(entry, "health", "/"),
         needs: Map.get(entry, "needs", [])
       )}
    end
  end

  defp validate_entry(_entry, _full_name), do: {:error, :invalid_schema}

  defp string(map, key, default \\ nil) do
    case Map.get(map, key) do
      value when is_binary(value) -> {:ok, value}
      nil when is_binary(default) -> {:ok, default}
      _ -> {:error, {:invalid_type, key}}
    end
  end

  defp integer(map, key) do
    case Map.get(map, key) do
      value when is_integer(value) -> {:ok, value}
      _ -> {:error, {:invalid_type, key}}
    end
  end

  defp name_format(name) do
    if Regex.match?(@name_format, name), do: :ok, else: {:error, :invalid_name}
  end

  defp port_range(port) do
    if port in 7600..7699, do: :ok, else: {:error, :port_out_of_range}
  end

  defp needs_format(needs) when is_list(needs) do
    if Enum.all?(needs, &is_binary/1), do: :ok, else: {:error, {:invalid_type, "needs"}}
  end

  defp needs_format(_needs), do: {:error, {:invalid_type, "needs"}}

  defp encode_repo(full_name) do
    full_name |> String.split("/") |> Enum.map_join("/", &URI.encode_www_form/1)
  end

  defp forgejo_url do
    Application.get_env(:novarr, :forgejo_url, "http://homeserver:3004")
  end
end
