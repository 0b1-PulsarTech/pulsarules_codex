package trigger

type fakePayload struct {
	tool  string
	agent string
	file  string
	text  string
}

func (in fakePayload) Agent() string { return in.agent }

type fakeMarkers struct {
	once     map[string]bool
	content  map[string]string
	session  map[string]bool
	turn     map[string]bool
	cleanups int
	resets   int
}

func newFakeMarkers() *fakeMarkers {
	return &fakeMarkers{
		once: map[string]bool{}, content: map[string]string{},
		session: map[string]bool{}, turn: map[string]bool{},
	}
}

func (marks *fakeMarkers) claimOnce(scope, key string) bool {
	full := scope + ":" + key
	if marks.once[full] {
		return false
	}
	marks.once[full] = true
	return true
}

func (marks *fakeMarkers) OncePerSession(key string) bool { return marks.claimOnce("session", key) }

func (marks *fakeMarkers) OncePerTurn(key string) bool { return marks.claimOnce("turn", key) }

func (marks *fakeMarkers) FirstEmission(key, content string) bool {
	if prev, seen := marks.content[key]; seen && prev == content {
		return false
	}
	marks.content[key] = content
	return true
}

func (marks *fakeMarkers) SessionHas(name string) bool { return marks.session[name] }

func (marks *fakeMarkers) TurnHas(name string) bool { return marks.turn[name] }

func (marks *fakeMarkers) MarkSession(name string) { marks.session[name] = true }

func (marks *fakeMarkers) MarkTurn(name string) { marks.turn[name] = true }

func (marks *fakeMarkers) Cleanup() { marks.cleanups++ }

func (marks *fakeMarkers) ResetTurn() { marks.resets++ }
