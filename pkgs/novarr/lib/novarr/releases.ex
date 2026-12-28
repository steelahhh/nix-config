defmodule Novarr.Releases do
  @moduledoc "Fetch, verify and extract app releases from Forgejo."

  @keep 2

  @spec fetch(Novarr.t(), String.t(), keyword()) ::
          {:ok, %{dir: String.t(), id: integer()}} | {:error, term()}
  def fetch(app, token, opts \\ []) do
    fetcher = Keyword.get(opts, :fetcher, default_fetcher())

    releases_dir =
      Keyword.get(
        opts,
        :releases_dir,
        Application.get_env(:novarr, :releases_dir, "/var/lib/novarr/releases")
      )

    with {:ok, release} <- latest(app, token, fetcher),
         {:ok, archive_path, digest} <- download(app, release, token, fetcher),
         :ok <- verify(archive_path, digest),
         {:ok, dir} <- extract(app, release, archive_path, releases_dir) do
      retain(app.name, releases_dir)
      {:ok, %{dir: dir, id: release.id}}
    end
  end

  defp latest(app, token, fetcher) do
    case fetcher.(releases_url(app), token) do
      {:ok, 200, body} ->
        with {:ok, %{"id" => id, "tag_name" => tag, "assets" => assets}} <- Jason.decode(body),
             {:ok, archive_name, digest_name} <- pick_assets(assets) do
          {:ok, %{id: id, tag: tag, archive_name: archive_name, digest_name: digest_name}}
        else
          {:error, _reason} = error -> error
          _ -> {:error, :unexpected_release}
        end

      {:ok, status, _body} ->
        {:error, {:http_status, status}}

      {:error, reason} ->
        {:error, reason}
    end
  end

  defp pick_assets(assets) when is_list(assets) do
    archive =
      Enum.find(assets, fn asset ->
        String.ends_with?(Map.get(asset, "name", ""), [".tar", ".tar.gz", ".tgz"])
      end)

    digest =
      Enum.find(assets, fn asset ->
        String.ends_with?(Map.get(asset, "name", ""), ".sha256")
      end)

    case {archive, digest} do
      {nil, _digest} -> {:error, :missing_assets}
      {_archive, nil} -> {:error, :missing_assets}
      {archive, digest} -> {:ok, Map.get(archive, "name"), Map.get(digest, "name")}
    end
  end

  defp pick_assets(_assets), do: {:error, :missing_assets}

  defp download(app, release, token, fetcher) do
    with {:ok, 200, archive} <-
           fetcher.(download_url(app, release.tag, release.archive_name), token),
         {:ok, 200, digest} <-
           fetcher.(download_url(app, release.tag, release.digest_name), token) do
      path = Path.join(System.tmp_dir!(), "novarr-#{app.name}-#{release.id}.tar.gz")

      case File.write(path, archive) do
        :ok -> {:ok, path, String.trim(digest)}
        {:error, reason} -> {:error, {:write, reason}}
      end
    else
      {:ok, status, _body} -> {:error, {:http_status, status}}
      {:error, reason} -> {:error, reason}
    end
  end

  defp verify(path, digest) do
    case Novarr.verify_file(path, digest) do
      :ok -> :ok
      :mismatch -> {:error, :checksum_mismatch}
      {:error, reason} -> {:error, {:read, reason}}
    end
  end

  defp extract(app, release, archive_path, releases_dir) do
    dest = Path.join([releases_dir, app.name, Integer.to_string(release.id)])

    with :ok <- File.mkdir_p(dest),
         {_output, 0} <-
           System.cmd("tar", ["-axf", archive_path, "-C", dest], stderr_to_stdout: true) do
      File.rm(archive_path)
      {:ok, dest}
    else
      {:error, reason} -> {:error, {:mkdir, reason}}
      {output, code} -> {:error, {:tar, code, output}}
    end
  end

  defp retain(name, releases_dir) do
    base = Path.join(releases_dir, name)

    case File.ls(base) do
      {:ok, entries} ->
        entries
        |> Enum.map(&Path.join(base, &1))
        |> Enum.filter(&File.dir?/1)
        |> Enum.sort_by(fn dir -> File.stat!(dir).mtime end, :desc)
        |> Enum.drop(@keep)
        |> Enum.each(&File.rm_rf!/1)

      {:error, _reason} ->
        :ok
    end
  end

  defp default_fetcher do
    fn url, token ->
      case Novarr.Http.request(:get, url, [{"accept", "application/octet-stream"}], "", token) do
        {:ok, status, _headers, body} -> {:ok, status, body}
        {:error, reason} -> {:error, reason}
      end
    end
  end

  defp releases_url(app) do
    forgejo_url() <> "/api/v1/repos/" <> app.repo <> "/releases/latest"
  end

  defp download_url(app, tag, name) do
    "#{forgejo_url()}/#{app.repo}/releases/download/#{URI.encode_www_form(tag)}/#{URI.encode_www_form(name)}"
  end

  defp forgejo_url do
    Application.get_env(:novarr, :forgejo_url, "http://homeserver:3004")
  end
end
