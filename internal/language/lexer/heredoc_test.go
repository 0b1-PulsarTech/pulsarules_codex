package lexer

import (
	"slices"
	"testing"
)

func TestHeredocIDs(t *testing.T) {
	t.Parallel()

	syntax := CommentSyntax{Line: []string{"#"}, Heredocs: []string{"<<-", "<<"}}
	hcl := CommentSyntax{
		Line: []string{"#", "//"}, Blocks: []BlockDelim{{Open: "/*", Close: "*/"}},
		Heredocs: []string{"<<-", "<<"},
	}
	testCases := []struct {
		name   string
		syntax CommentSyntax
		line   string
		want   []heredocMarker
	}{
		{"plain", syntax, "COPY <<EOF /etc/a", []heredocMarker{{"EOF", false}}},
		{"dash", syntax, "COPY <<-CFG /etc/a", []heredocMarker{{"CFG", true}}},
		{"tilde is no opener", hcl, `policy = <<~EOT`, nil},
		{"hyphenated", hcl, "p = <<END-OF-POLICY", []heredocMarker{{"END-OF-POLICY", false}}},
		{"single quoted", syntax, "COPY <<-'CFG' /etc/a", []heredocMarker{{"CFG", true}}},
		{"double quoted", syntax, `RUN <<"END"`, []heredocMarker{{"END", false}}},
		{"inside quotes", syntax, `RUN echo "a <<EOF"`, nil},
		{"inside single quotes", syntax, `RUN echo 'a <<EOF'`, nil},
		{"no id", syntax, "x = 1 << 2", nil},
		{"shift without space", syntax, "x = 1 <<2", nil},
		{"shift after a word", syntax, "RUN echo $((1<<SHIFT)) && true", nil},
		{"shift after a paren", syntax, "RUN echo $((a)<<B)", nil},
		{"here-string", syntax, "RUN cat <<<word", nil},
		{"in block comment", hcl, "a = 1 /* see <<EOT */", nil},
		{"in unclosed block comment", hcl, "a = 1 /* see <<EOT", nil},
		{"after block comment", hcl, "a = /* x */ <<EOT", []heredocMarker{{"EOT", false}}},
		{"in trailing comment", syntax, "RUN make # <<EOF", nil},
		{"unterminated quote id", syntax, `RUN <<"END`, nil},
		{"plain line", syntax, "FROM scratch", nil},
		{
			"every marker in order", syntax, "COPY <<A <<-B /dst/",
			[]heredocMarker{{"A", false}, {"B", true}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := heredocIDs(testCase.line, testCase.syntax)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("heredocIDs(%q) = %v; want %v", testCase.line, got, testCase.want)
			}
		})
	}
}

type heredocCase struct {
	name   string
	syntax CommentSyntax
	lines  []string
	want   []bool
}

func hclHeredocCases() []heredocCase {
	hcl := CommentSyntax{
		Line: []string{"#", "//"}, Blocks: []BlockDelim{{Open: "/*", Close: "*/"}},
		Heredocs: []string{"<<-", "<<"}, HeredocLoose: true,
	}
	return []heredocCase{
		{
			"hcl closes on an unindented plain closer",
			hcl,
			[]string{"p = <<EOT", "{}", "EOT", "# a", "# b"},
			[]bool{false, false, false, true, true},
		},
		{
			"hcl closes on an indented plain closer",
			hcl,
			[]string{"p = <<EOT", "{}", "  EOT", "# a", "# b"},
			[]bool{false, false, false, true, true},
		},
		{
			"hcl closes on a closer with a trailing space",
			hcl,
			[]string{"p = <<EOT", "{}", "EOT ", "# a", "# b"},
			[]bool{false, false, false, true, true},
		},
		{
			"hcl marker may contain a hyphen",
			hcl,
			[]string{"p = <<END-OF-POLICY", "{}", "END-OF-POLICY", "# a", "# b"},
			[]bool{false, false, false, true, true},
		},
		{
			"hcl dash heredoc closes on an indented closer",
			hcl,
			[]string{"p = <<-EOT", "{}", "  EOT", "# a"},
			[]bool{false, false, false, true},
		},
		{
			"hcl tilde is not an opener",
			hcl,
			[]string{"p = <<~EOT", "# a"},
			[]bool{false, true},
		},
		{
			"hcl opener inside a block comment is ignored",
			hcl,
			[]string{"a = 1 /* see <<EOT */", "# a"},
			[]bool{false, true},
		},
		{
			"hcl opener inside a quoted string is ignored",
			hcl,
			[]string{`a = "see <<EOT"`, "# a"},
			[]bool{false, true},
		},
		{
			"terraform user_data",
			hcl,
			[]string{"user_data = <<-EOF", "#!/bin/sh", "# note", "  EOF", "# after"},
			[]bool{false, false, false, false, true},
		},
	}
}

func hashHeredocCases() []heredocCase {
	hash := CommentSyntax{Line: []string{"#"}, Heredocs: []string{"<<-", "<<"}}
	return []heredocCase{
		{
			"dockerfile copy heredoc",
			hash,
			[]string{"COPY <<-'CFG' /etc/app.conf", "# one", "# two", "\tCFG", "# real"},
			[]bool{false, false, false, false, true},
		},
		{
			"plain closer must be exact",
			hash,
			[]string{"x = <<EOT", "  EOT", "# still body", "EOT", "# out"},
			[]bool{false, false, false, false, true},
		},
		{
			"docker dash closer strips tabs only",
			hash,
			[]string{"COPY <<-EOF /a", "x", "  EOF", "# body", "\tEOF", "# out"},
			[]bool{false, false, false, false, false, true},
		},
		{
			"docker closer with trailing space stays body",
			hash,
			[]string{"COPY <<EOF /a", "EOF ", "# body", "EOF", "# out"},
			[]bool{false, false, false, false, true},
		},
		{
			"docker hyphenated marker",
			hash,
			[]string{"COPY <<END-OF-POLICY /a", "END-OF-POLICY", "# a"},
			[]bool{false, false, true},
		},
	}
}

func dockerHeredocCases() []heredocCase {
	hash := CommentSyntax{Line: []string{"#"}, Heredocs: []string{"<<-", "<<"}}
	return []heredocCase{
		{
			"docker shift is not an opener",
			hash,
			[]string{"RUN echo $((1<<SHIFT)) && true", "# a"},
			[]bool{false, true},
		},
		{
			"docker here-string is not an opener",
			hash,
			[]string{"RUN cat <<<word", "# a"},
			[]bool{false, true},
		},
		{
			"docker two heredocs on one line are read in order",
			hash,
			[]string{"COPY <<A <<B /dst/", "x", "A", "# one", "# two", "B", "# real"},
			[]bool{false, false, false, false, false, false, true},
		},
		{
			"closer with carriage return",
			hash,
			[]string{"x = <<EOT", "# body", "EOT\r", "# out"},
			[]bool{false, false, false, true},
		},
		{
			"heredoc inside a string is not one",
			hash,
			[]string{`RUN echo "<<EOF"`, "# real"},
			[]bool{false, true},
		},
		{
			"unsupported language keeps lines as comments",
			CommentSyntax{Line: []string{"#"}},
			[]string{"COPY <<EOF /a", "# c", "EOF"},
			[]bool{false, true, false},
		},
	}
}

func TestCommentScanner_HeredocBodyIsNotComment(t *testing.T) {
	t.Parallel()

	testCases := slices.Concat(hashHeredocCases(), dockerHeredocCases(), hclHeredocCases())
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			scanner := NewCommentScanner(testCase.syntax)
			for idx, line := range testCase.lines {
				if got := scanner.IsCommentLine(line); got != testCase.want[idx] {
					t.Errorf("IsCommentLine(%q) = %v, want %v", line, got, testCase.want[idx])
				}
			}
		})
	}
}

func TestCommentScanner_HeredocBody(t *testing.T) {
	t.Parallel()

	scanner := NewCommentScanner(CommentSyntax{Line: []string{"#"}, Heredocs: []string{"<<"}})
	scanner.Body("RUN <<EOF")
	if body, inBlock := scanner.Body("# not a comment"); body != "" || inBlock {
		t.Fatalf("Body in heredoc = %q, %v; want empty", body, inBlock)
	}
	scanner.Body("EOF")
	if body, _ := scanner.Body("# real"); body != "real" {
		t.Fatalf("Body after heredoc = %q, want real", body)
	}
}
