defmodule Novarr.Controls do
  @moduledoc "Shared app control logic for plug routes and LiveView events."

  @spec control(String.t(), String.t()) :: :ok | {:error, term()}
  def control(name, action) when action in ~w(start stop restart rollback) do
    case Novarr.Supervisor.find(name) do
      nil -> {:error, :unknown_app}
      pid -> Novarr.AppProcess.control(pid, String.to_existing_atom(action))
    end
  end

  def control(_name, _action), do: {:error, :unknown_action}

  @spec past_tense(String.t()) :: String.t()
  def past_tense(action) do
    Map.get(
      %{
        "start" => "started",
        "stop" => "stopped",
        "restart" => "restarting",
        "rollback" => "rolling back"
      },
      action,
      action
    )
  end

  @spec error_message(term(), String.t()) :: String.t()
  def error_message(:unknown_app, name), do: "unknown app: #{name}"
  def error_message(:unknown_action, _name), do: "unknown action"
  def error_message(reason, _name), do: "error: #{inspect(reason)}"
end
