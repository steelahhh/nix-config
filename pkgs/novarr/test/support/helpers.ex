defmodule Novarr.TestHelpers do
  @moduledoc "Shared test helpers."

  def eventually(fun, attempts \\ 100)
  def eventually(_fun, 0), do: false

  def eventually(fun, attempts) do
    if fun.() do
      true
    else
      Process.sleep(50)
      eventually(fun, attempts - 1)
    end
  end
end
