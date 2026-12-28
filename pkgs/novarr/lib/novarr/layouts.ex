defmodule Novarr.Layouts do
  @moduledoc "Root layout: HTML skeleton, csrf meta, stylesheet and LiveView client bootstrap."

  use Phoenix.Component

  def root(assigns) do
    ~H"""
    <!doctype html>
    <html lang="en">
      <head>
        <meta charset="utf-8" />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        <meta name="csrf-token" content={Plug.CSRFProtection.get_csrf_token()} />
        <title>novarr</title>
        <link rel="stylesheet" href="/app.css" />
      </head>
      <body>
        {@inner_content}
        <script type="module" src="/app.js"></script>
      </body>
    </html>
    """
  end
end
