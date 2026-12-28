defmodule Novarr.GridLive do
  @moduledoc "Live grid: status push over the LiveView socket and phx-click controls."

  use Phoenix.LiveView

  @flash_timeout_ms 5_000
  @status_topic "status"

  def on_mount(:auth, _params, session, socket) do
    case Novarr.Auth.configured() do
      {:ok, user, _password} ->
        if session["user"] == user do
          {:cont, socket}
        else
          {:halt, redirect(socket, to: "/login")}
        end

      :error ->
        {:halt, redirect(socket, to: "/login")}
    end
  end

  @impl true
  def mount(_params, _session, socket) do
    if connected?(socket), do: Phoenix.PubSub.subscribe(Novarr.PubSub, @status_topic)
    {:ok, assign(socket, entries: Novarr.Status.all(), notice: nil)}
  end

  @impl true
  def handle_event("control", %{"name" => name, "action" => action}, socket) do
    {msg, error?} =
      case Novarr.Controls.control(name, action) do
        :ok -> {"#{name} #{Novarr.Controls.past_tense(action)}", false}
        {:error, reason} -> {Novarr.Controls.error_message(reason, name), true}
      end

    Process.send_after(self(), :clear_notice, @flash_timeout_ms)
    {:noreply, assign(socket, notice: {msg, error?})}
  end

  @impl true
  def handle_info({:status_changed, entry}, socket) do
    entries =
      socket.assigns.entries
      |> Enum.map(fn existing -> if existing.name == entry.name, do: entry, else: existing end)
      |> then(fn list ->
        if Enum.any?(list, &(&1.name == entry.name)), do: list, else: list ++ [entry]
      end)
      |> Enum.sort_by(& &1.name)

    {:noreply, assign(socket, entries: entries)}
  end

  def handle_info({:status_removed, name}, socket) do
    entries = Enum.reject(socket.assigns.entries, &(&1.name == name))
    {:noreply, assign(socket, entries: entries)}
  end

  def handle_info(:clear_notice, socket), do: {:noreply, assign(socket, notice: nil)}

  @impl true
  def render(assigns) do
    ~H"""
    <header class="topbar">
      <div class="wrap">
        <span class="brand">{Phoenix.HTML.raw(Novarr.Icons.svg("mdi-app"))} novarr</span>
        <nav><a href="/logout">log out</a></nav>
      </div>
    </header>
    <main class="wrap">
      <%= if @notice do %>
        <p class={if elem(@notice, 1), do: "flash error", else: "flash"}>{elem(@notice, 0)}</p>
      <% end %>
      <section class="grid">
        <%= if @entries == [] do %>
          <p class="empty">no apps yet</p>
        <% end %>
        <%= for entry <- @entries do %>
          <article class="card">
            <header class="card-head">
              <span class="icon">{Phoenix.HTML.raw(Novarr.Icons.svg(entry.icon))}</span>
              <h2>{entry.name}</h2>
              <span class={"status #{Novarr.Status.display(entry)}"}>
                <span class="dot"></span>{Novarr.Status.display(entry)}
              </span>
            </header>
            <p class="meta">port {entry.port || "—"}</p>
            <div class="actions">
              <%= if Novarr.Status.display(entry) in [:running, :starting] do %>
                <a class="btn primary" href={"/apps/#{entry.name}/"}>open</a>
                <button class="btn" phx-click="control" phx-value-name={entry.name} phx-value-action="restart">
                  restart
                </button>
                <button class="btn" phx-click="control" phx-value-name={entry.name} phx-value-action="stop">
                  stop
                </button>
                <button class="btn" phx-click="control" phx-value-name={entry.name} phx-value-action="rollback">
                  rollback
                </button>
              <% else %>
                <button class="btn" phx-click="control" phx-value-name={entry.name} phx-value-action="start">
                  start
                </button>
                <button class="btn" phx-click="control" phx-value-name={entry.name} phx-value-action="rollback">
                  rollback
                </button>
              <% end %>
            </div>
          </article>
        <% end %>
      </section>
    </main>
    """
  end
end
