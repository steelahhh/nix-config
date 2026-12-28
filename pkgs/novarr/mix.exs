defmodule NovarrMix do
  use Mix.Project

  def project do
    [
      app: :novarr,
      version: "0.1.0",
      elixir: "~> 1.20",
      start_permanent: Mix.env() == :prod,
      releases: [novarr: [include_erts: false]],
      deps: deps()
    ]
  end

  def application do
    [
      extra_applications: [:logger, :inets, :crypto],
      mod: {Novarr.Application, []}
    ]
  end

  defp deps do
    [
      {:bandit, "~> 1.5"},
      {:plug, "~> 1.17"},
      {:jason, "~> 1.4"},
      {:yamerl, "~> 0.1"},
      {:phoenix, "~> 1.8"},
      {:phoenix_html, "~> 4.0"},
      {:phoenix_live_view, "~> 1.0"},
      {:mint, "~> 1.12"},
      {:mint_web_socket, "~> 1.0"},
      {:websock, "~> 0.5"},
      {:websock_adapter, "~> 0.7"},
      {:lazy_html, ">= 0.1.0", only: :test},
      {:credo, "~> 1.7", only: [:dev, :test], runtime: false},
      {:dialyxir, "~> 1.4", only: [:dev], runtime: false}
    ]
  end
end
