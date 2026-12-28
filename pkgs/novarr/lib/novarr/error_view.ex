defmodule Novarr.ErrorView do
  @moduledoc "Plain error responses so endpoint errors never secondary-crash."

  def render(template, _assigns) do
    template
    |> Phoenix.Controller.status_message_from_template()
    |> Kernel.<>("\n")
  end
end
