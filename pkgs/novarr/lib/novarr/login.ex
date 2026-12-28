defmodule Novarr.Login do
  @moduledoc "HTML for the login page."

  @spec page(String.t(), String.t() | nil) :: String.t()
  def page(next, error \\ nil) do
    error_html =
      if error do
        ~s(<p class="error">#{Plug.HTML.html_escape(error)}</p>)
      else
        ""
      end

    """
    <!doctype html>
    <html lang="en">
    <head>
      <meta charset="utf-8">
      <meta name="viewport" content="width=device-width, initial-scale=1">
      <title>novarr — log in</title>
      <link rel="stylesheet" href="/app.css">
    </head>
    <body class="login">
      <form method="post" action="/login">
        <h1>#{Novarr.Icons.svg("mdi-app")} novarr</h1>
        #{error_html}
        <input type="hidden" name="next" value="#{Plug.HTML.html_escape(next)}">
        <label>user
          <input name="user" autocomplete="username" required autofocus>
        </label>
        <label>password
          <input type="password" name="password" autocomplete="current-password" required>
        </label>
        <button type="submit">log in</button>
      </form>
    </body>
    </html>
    """
  end
end
