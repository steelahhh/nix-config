defmodule Novarr.Icons do
  @moduledoc "Inline SVG icons for app cards; original stroke glyphs, no external assets."

  @glyphs %{
    "app" =>
      ~s(<rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/>),
    "flask" =>
      ~s(<path d="M9 3h6M10 3v5l-5 8.5A2 2 0 0 0 6.8 20h10.4a2 2 0 0 0 1.8-3.5L14 8V3"/><path d="M7.5 14h9"/>),
    "api" =>
      ~s(<path d="M8 4c-2 0-3 1-3 3v2c0 1.5-1 2-2 2 1 0 2 .5 2 2v2c0 2 1 3 3 3M16 4c2 0 3 1 3 3v2c0 1.5 1 2 2 2-1 0-2 .5-2 2v2c0 2-1 3-3 3"/>),
    "web" =>
      ~s(<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c2.5 2.5 3.5 5.5 3.5 9s-1 6.5-3.5 9c-2.5-2.5-3.5-5.5-3.5-9s1-6.5 3.5-9z"/>),
    "console" =>
      ~s(<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M7 9l3 3-3 3M13 15h4"/>),
    "database" =>
      ~s(<ellipse cx="12" cy="5" rx="8" ry="3"/><path d="M4 5v14c0 1.7 3.6 3 8 3s8-1.3 8-3V5"/><path d="M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3"/>),
    "music" =>
      ~s(<path d="M9 18V6l10-2v12"/><circle cx="6.5" cy="18" r="2.5"/><circle cx="16.5" cy="16" r="2.5"/>),
    "image" =>
      ~s(<rect x="3" y="4" width="18" height="16" rx="2"/><circle cx="9" cy="10" r="2"/><path d="M3 17l5-4 4 3 4-4 5 5"/>),
    "book" => ~s(<path d="M4 19V5a2 2 0 0 1 2-2h13v16H6a2 2 0 0 0-2 2zm0 0a2 2 0 0 0 2 2h13"/>),
    "chart" => ~s(<path d="M6 20v-6M12 20V6M18 20v-9M3 20h18"/>),
    "cog" =>
      ~s(<circle cx="12" cy="12" r="3.5"/><path d="M12 2v3M12 19v3M2 12h3M19 12h3M4.9 4.9l2.1 2.1M17 17l2.1 2.1M19.1 4.9L17 7M7 17l-2.1 2.1"/>),
    "router" =>
      ~s(<rect x="9" y="2" width="6" height="6" rx="1.5"/><rect x="2" y="16" width="6" height="6" rx="1.5"/><rect x="16" y="16" width="6" height="6" rx="1.5"/><path d="M12 8v4M5 16v-2h14v2"/>)
  }

  @aliases %{"terminal" => "console", "photo" => "image"}

  @spec svg(String.t()) :: String.t()
  def svg(icon_name) do
    key =
      icon_name
      |> to_string()
      |> String.replace_prefix("mdi-", "")
      |> then(&Map.get(@aliases, &1, &1))

    glyph = Map.get(@glyphs, key, Map.fetch!(@glyphs, "app"))

    ~s(<svg class="glyph" viewBox="0 0 24 24" fill="none" stroke="currentColor" ) <>
      ~s(stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">#{glyph}</svg>)
  end
end
