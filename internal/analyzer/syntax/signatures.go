package syntax

type (
	Result struct{ Name, Type string }

	Rest struct {
		Name  string
		Line  int
		Reads []int
	}

	Signature struct {
		Name    string
		Line    int
		Results []Result
	}
)
