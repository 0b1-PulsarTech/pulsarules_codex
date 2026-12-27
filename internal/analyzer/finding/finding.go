package finding

type Finding struct {
	AnalyzerID  string
	Severity    Severity
	Category    Category
	File        string
	Line        int
	Message     string
	Suggestion  string
	RuleID      string
	RuleSummary string
	Skills      string
	Symbol      string
	Tool        string
	// The code does not compile, so no filter may hide the finding.
	IsBuildError bool
	// The change itself is judged, so the same finding at the merge base is not an old one.
	IsAboutChange bool
	// Someone has to look and may find nothing to do, so below error it decides no verdict.
	IsReminder bool
	Size       Size
}

type Size struct {
	Of    string
	Value int
	// The directory that was measured, when it is not the file of the finding.
	In string
	// IsAdvisory keeps the severity of the check when the limit is crossed for the first time.
	IsAdvisory bool
}

func (hit Finding) WithSeverity(severity Severity) Finding {
	if severity == SeverityReminder || hit.Severity == SeverityReminder {
		hit.IsReminder = severity == SeverityReminder
	}
	hit.Severity = severity
	return hit
}

func (hit Finding) IsJudged() bool { return !hit.IsReminder || hit.Severity >= SeverityError }

func (hit Finding) Sized(size Size) Finding {
	hit.Size = size
	return hit
}

type Reporter struct {
	analyzerID string
	severity   Severity
	category   Category
}

func NewReporter(analyzerID string, severity Severity, category Category) Reporter {
	return Reporter{analyzerID: analyzerID, severity: severity, category: category}
}

func (reporter Reporter) At(file string, line int, message, suggestion string) Finding {
	return Finding{
		AnalyzerID: reporter.analyzerID,
		Severity:   reporter.severity,
		Category:   reporter.category,
		File:       file,
		Line:       line,
		Message:    message,
		Suggestion: suggestion,
		IsReminder: reporter.severity == SeverityReminder,
	}
}

func (reporter Reporter) New(message string) Finding {
	return Finding{
		AnalyzerID: reporter.analyzerID,
		Severity:   reporter.severity,
		Category:   reporter.category,
		Message:    message,
		IsReminder: reporter.severity == SeverityReminder,
	}
}

func (reporter Reporter) NewWithSuggestion(message, suggestion string) Finding {
	hit := reporter.New(message)
	hit.Suggestion = suggestion
	return hit
}
