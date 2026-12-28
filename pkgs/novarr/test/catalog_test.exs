defmodule Novarr.CatalogTest do
  use ExUnit.Case, async: false

  defmodule ForgejoPlug do
    use Plug.Router

    plug(:match)
    plug(:dispatch)

    get "/api/v1/repos/search" do
      %{"uid" => uid} = URI.decode_query(conn.query_string)

      case uid do
        "essah" ->
          search(conn, [
            repo("essah/web"),
            repo("essah/notes"),
            repo("essah/empty", true),
            repo("essah/bad")
          ])

        "authz" ->
          search(conn, [repo("essah/private")])

        "flaky" ->
          search(conn, [repo("essah/flaky")])

        "dupes" ->
          search(conn, [repo("essah/dupe-a"), repo("essah/dupe-b")])

        "dupenames" ->
          search(conn, [repo("essah/name-a"), repo("essah/name-b")])

        "private" ->
          send_resp(conn, 401, "unauthorized")
      end
    end

    get "/api/v1/repos/essah/web/contents/novarr.yml" do
      contents(conn, "port: 7601\nstart: bin/web\nicon: mdi-web\nhealth: /health\nneeds: [db]\n")
    end

    get "/api/v1/repos/essah/notes/contents/novarr.yml" do
      send_resp(conn, 404, "not found")
    end

    get "/api/v1/repos/essah/bad/contents/novarr.yml" do
      contents(conn, "port: 7700\nstart: bin/bad\n")
    end

    get "/api/v1/repos/essah/private/contents/novarr.yml" do
      send_resp(conn, 401, "unauthorized")
    end

    get "/api/v1/repos/essah/flaky/contents/novarr.yml" do
      send_resp(conn, 500, "boom")
    end

    get "/api/v1/repos/essah/dupe-a/contents/novarr.yml" do
      contents(conn, "port: 7601\nstart: bin/a\n")
    end

    get "/api/v1/repos/essah/dupe-b/contents/novarr.yml" do
      contents(conn, "port: 7601\nstart: bin/b\n")
    end

    get "/api/v1/repos/essah/name-a/contents/novarr.yml" do
      contents(conn, "name: same\nport: 7601\nstart: bin/a\n")
    end

    get "/api/v1/repos/essah/name-b/contents/novarr.yml" do
      contents(conn, "name: same\nport: 7602\nstart: bin/b\n")
    end

    defp repo(full_name, empty \\ false) do
      %{
        "full_name" => full_name,
        "name" => String.split(full_name, "/") |> List.last(),
        "default_branch" => "main",
        "empty" => empty
      }
    end

    defp contents(conn, yaml) do
      body = Jason.encode!(%{"content" => Base.encode64(yaml), "encoding" => "base64"})

      conn
      |> put_resp_content_type("application/json")
      |> send_resp(200, body)
    end

    defp search(conn, repos) do
      json(conn, %{"ok" => true, "data" => repos})
    end

    defp json(conn, term) do
      conn
      |> put_resp_content_type("application/json")
      |> send_resp(200, Jason.encode!(term))
    end
  end

  setup_all do
    start_supervised!({Bandit, plug: ForgejoPlug, port: 45_912, ip: {127, 0, 0, 1}})

    previous = {
      Application.get_env(:novarr, :forgejo_url),
      Application.get_env(:novarr, :forgejo_owner)
    }

    Application.put_env(:novarr, :forgejo_url, "http://127.0.0.1:45912")
    Application.put_env(:novarr, :forgejo_owner, "essah")

    on_exit(fn ->
      {url, owner} = previous
      if url, do: Application.put_env(:novarr, :forgejo_url, url)
      if owner, do: Application.put_env(:novarr, :forgejo_owner, owner)
    end)

    :ok
  end

  setup do
    Application.put_env(:novarr, :forgejo_owner, "essah")
    :ok
  end

  test "parses a marker with all fields" do
    yaml = "name: web\nport: 7601\nstart: bin/web\nicon: mdi-web\nhealth: /health\nneeds: [db]\n"

    assert {:ok, app} = Novarr.Catalog.parse_marker(yaml, "essah/web")
    assert app.name == "web"
    assert app.repo == "essah/web"
    assert app.port == 7601
    assert app.start == "bin/web"
    assert app.icon == "mdi-web"
    assert app.health == "/health"
    assert app.needs == ["db"]
  end

  test "defaults name to the repo name and fills optional fields" do
    assert {:ok, app} = Novarr.Catalog.parse_marker("port: 7601\nstart: bin/web\n", "essah/web")
    assert app.name == "web"
    assert app.icon == "mdi-app"
    assert app.health == "/"
    assert app.needs == []
  end

  test "rejects a missing port" do
    assert {:error, {:invalid_type, "port"}} =
             Novarr.Catalog.parse_marker("start: bin/web\n", "essah/web")
  end

  test "rejects a missing start" do
    assert {:error, {:invalid_type, "start"}} =
             Novarr.Catalog.parse_marker("port: 7601\n", "essah/web")
  end

  test "rejects an out-of-range port" do
    assert {:error, :port_out_of_range} =
             Novarr.Catalog.parse_marker("port: 7700\nstart: bin/web\n", "essah/web")
  end

  test "rejects an invalid explicit name" do
    assert {:error, :invalid_name} =
             Novarr.Catalog.parse_marker(
               "name: Bad Name\nport: 7601\nstart: bin/web\n",
               "essah/web"
             )
  end

  test "rejects a repo name that is invalid as an app name" do
    assert {:error, :invalid_name} =
             Novarr.Catalog.parse_marker("port: 7601\nstart: bin/web\n", "essah/Bad_Repo")
  end

  test "rejects malformed yaml" do
    assert {:error, {:yaml, _reason}} =
             Novarr.Catalog.parse_marker("port: [unclosed", "essah/web")
  end

  test "rejects a non-map document" do
    assert {:error, :invalid_schema} =
             Novarr.Catalog.parse_marker("- port: 7601\n", "essah/web")
  end

  test "rejects an empty document" do
    assert {:error, :empty_document} = Novarr.Catalog.parse_marker("", "essah/web")
  end

  test "rejects multiple documents" do
    assert {:error, :multiple_documents} =
             Novarr.Catalog.parse_marker("port: 7601\n---\nport: 7602\n", "essah/web")
  end

  test "discovers opted-in repos, skips unmarked and empty ones, collects invalid markers" do
    assert {:ok, result} = Novarr.Catalog.discover("tok")
    assert [%Novarr{} = web] = result.apps
    assert web.name == "web"
    assert web.repo == "essah/web"
    assert web.port == 7601
    assert web.icon == "mdi-web"
    assert result.invalid == [{"essah/bad", :port_out_of_range}]
  end

  test "discover maps a marker 401 to forbidden" do
    Application.put_env(:novarr, :forgejo_owner, "authz")
    assert {:error, :forbidden} = Novarr.Catalog.discover("bad-tok")
  end

  test "discover maps a marker 500 to an http status error" do
    Application.put_env(:novarr, :forgejo_owner, "flaky")
    assert {:error, {:http_status, 500}} = Novarr.Catalog.discover("tok")
  end

  test "discover maps a repo list 401 to forbidden" do
    Application.put_env(:novarr, :forgejo_owner, "private")
    assert {:error, :forbidden} = Novarr.Catalog.discover("bad-tok")
  end

  test "discover rejects duplicate ports across repos" do
    Application.put_env(:novarr, :forgejo_owner, "dupes")
    assert {:error, :duplicate_port} = Novarr.Catalog.discover("tok")
  end

  test "discover rejects duplicate names across repos" do
    Application.put_env(:novarr, :forgejo_owner, "dupenames")
    assert {:error, :duplicate_name} = Novarr.Catalog.discover("tok")
  end
end
