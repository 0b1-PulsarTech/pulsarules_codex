package trigger

func (eng *Engine[Input]) satisfied(req Requires) bool {
	return eng.environmentMet(req) && eng.factsMet(req) && eng.markersMet(req)
}

func (eng *Engine[Input]) environmentMet(req Requires) bool {
	if req.ProjectDir && eng.Env.ProjectDir == "" {
		return false
	}
	if req.NoProjectDir && eng.Env.ProjectDir != "" {
		return false
	}
	return req.NotDialect == "" || req.NotDialect != eng.Env.Dialect
}

func (eng *Engine[Input]) factsMet(req Requires) bool {
	if req.Language == "" && req.MCPCommand == "" && req.MCPName == "" && req.Skill == "" {
		return true
	}
	if eng.Facts == nil {
		return false
	}
	if req.Language != "" && !eng.Facts.HasLanguage(req.Language) {
		return false
	}
	if req.MCPCommand != "" && !eng.mcpCommandConfigured(req.MCPCommand) {
		return false
	}
	if req.MCPName != "" && !eng.Facts.HasMCP(req.MCPName) {
		return false
	}
	return req.Skill == "" || eng.Facts.SkillInstalled(req.Skill)
}

func (eng *Engine[Input]) markersMet(req Requires) bool {
	if req.TurnHas != "" && !eng.Markers.TurnHas(req.TurnHas) {
		return false
	}
	if req.TurnLacks != "" && eng.Markers.TurnHas(req.TurnLacks) {
		return false
	}
	return req.SessionLacks == "" || !eng.Markers.SessionHas(req.SessionLacks)
}

func (eng *Engine[Input]) mcpCommandConfigured(command string) bool {
	_, ok := eng.Facts.MCPName(command)
	return ok
}
