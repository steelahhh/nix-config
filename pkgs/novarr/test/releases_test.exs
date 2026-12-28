defmodule Novarr.ReleasesTest do
  use ExUnit.Case, async: false

  setup do
    dir =
      Path.join(System.tmp_dir!(), "novarr-releases-test-#{System.unique_integer([:positive])}")

    File.mkdir_p!(dir)
    on_exit(fn -> File.rm_rf!(dir) end)
    {:ok, dir: dir}
  end

  defp app do
    %Novarr{name: "web", port: 7601, repo: "essah/web", start: "bin/web"}
  end

  defp make_archive(dir, id) do
    src = Path.join(dir, "src-#{id}")
    File.mkdir_p!(src)
    File.write!(Path.join(src, "app.txt"), "release #{id}")
    archive = Path.join(dir, "release-#{id}.tar.gz")
    {_output, 0} = System.cmd("tar", ["-czf", archive, "-C", src, "app.txt"])
    {archive, Novarr.sha256(File.read!(archive))}
  end

  defp fetcher_for(dir, id, opts \\ []) do
    {archive, digest} = make_archive(dir, id)
    digest = Keyword.get(opts, :digest, digest)

    assets =
      Keyword.get(opts, :assets, [
        %{"id" => 1, "name" => "app.tar.gz"},
        %{"id" => 2, "name" => "app.tar.gz.sha256"}
      ])

    release_json =
      Jason.encode!(%{"id" => id, "tag_name" => "v#{id}", "assets" => assets})

    fn url, _token ->
      cond do
        String.ends_with?(url, "/releases/latest") ->
          {:ok, 200, release_json}

        String.ends_with?(url, "/releases/download/v#{id}/app.tar.gz.sha256") ->
          {:ok, 200, digest}

        String.ends_with?(url, "/releases/download/v#{id}/app.tar.gz") ->
          {:ok, 200, File.read!(archive)}

        true ->
          {:ok, 404, ""}
      end
    end
  end

  test "fetches, verifies and extracts a release", %{dir: dir} do
    releases_dir = Path.join(dir, "releases")

    assert {:ok, %{dir: dest, id: 42}} =
             Novarr.Releases.fetch(app(), "tok",
               fetcher: fetcher_for(dir, 42),
               releases_dir: releases_dir
             )

    assert File.read!(Path.join(dest, "app.txt")) == "release 42"
  end

  test "checksum mismatch keeps previous extracts untouched", %{dir: dir} do
    releases_dir = Path.join(dir, "releases")

    assert {:error, :checksum_mismatch} =
             Novarr.Releases.fetch(app(), "tok",
               fetcher: fetcher_for(dir, 43, digest: String.duplicate("0", 64)),
               releases_dir: releases_dir
             )

    refute File.exists?(Path.join([releases_dir, "web", "43"]))
  end

  test "missing assets return an error", %{dir: dir} do
    releases_dir = Path.join(dir, "releases")

    assert {:error, :missing_assets} =
             Novarr.Releases.fetch(app(), "tok",
               fetcher: fetcher_for(dir, 44, assets: []),
               releases_dir: releases_dir
             )
  end

  test "retains only the two newest extracts", %{dir: dir} do
    releases_dir = Path.join(dir, "releases")

    for id <- [1, 2, 3] do
      assert {:ok, _result} =
               Novarr.Releases.fetch(app(), "tok",
                 fetcher: fetcher_for(dir, id),
                 releases_dir: releases_dir
               )

      Process.sleep(1_100)
    end

    assert Path.join(releases_dir, "web") |> File.ls!() |> Enum.sort() == ["2", "3"]
  end
end
