package guard

func CallsSubagent(tool string) bool { return tool == "Agent" || tool == "Task" }

func (made call) leavesModelOpen(pinsModel func(agentType string) bool) bool {
	if !CallsSubagent(made.Tool) {
		return false
	}
	// A fork always runs on the caller's model, so the host ignores a model given for it.
	return made.Model == "" && made.SubagentType != "fork" && !pinsModel(made.SubagentType)
}
