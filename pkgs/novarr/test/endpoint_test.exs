defmodule Novarr.EndpointTest do
  use ExUnit.Case, async: true

  test "live socket decodes the session cookie on websocket connect" do
    assert [{"/live", Phoenix.LiveView.Socket, opts}] = Novarr.Endpoint.__sockets__()

    session = get_in(opts, [:websocket, :connect_info, :session])
    assert session[:key] == "_novarr_session"
    assert session[:signing_salt] == "novarr-signing-salt"
    assert session[:store] == :cookie
    assert session[:max_age] == 2_592_000
  end
end
