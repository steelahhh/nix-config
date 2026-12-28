defmodule NovarrTest do
  use ExUnit.Case, async: true

  @abc_digest "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"

  test "sha256 returns lowercase hex" do
    assert Novarr.sha256("abc") == @abc_digest
  end

  test "verify_file accepts a matching digest" do
    path = tmp_file("abc")
    assert Novarr.verify_file(path, @abc_digest) == :ok
    assert Novarr.verify_file(path, String.upcase(@abc_digest)) == :ok
    assert Novarr.verify_file(path, @abc_digest <> "  app.tar.gz") == :ok
  end

  test "verify_file rejects a wrong digest" do
    path = tmp_file("abc")
    assert Novarr.verify_file(path, String.duplicate("0", 64)) == :mismatch
  end

  test "verify_file returns the read error for a missing file" do
    assert {:error, :enoent} = Novarr.verify_file("/nonexistent/path", @abc_digest)
  end

  test "bind_host is loopback" do
    assert Novarr.bind_host() == "127.0.0.1"
  end

  defp tmp_file(content) do
    path = Path.join(System.tmp_dir!(), "novarr-test-#{System.unique_integer([:positive])}")
    File.write!(path, content)
    on_exit(fn -> File.rm(path) end)
    path
  end
end
