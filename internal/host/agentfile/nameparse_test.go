package agentfile

import "testing"

func TestFrontmatterName(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		content string
		want    string
	}{
		{"plain", "---\nname: scout\n---\n", "scout"},
		{"comment", "---\nname: scout # mine\n---\n", "scout"},
		{"space before colon", "---\nname : scout\n---\n", "scout"},
		{"double quoted", "---\nname: \"scout\"\n---\n", "scout"},
		{"single quoted", "---\nname: 'scout'\n---\n", "scout"},
		{"crlf", "---\r\nname: scout\r\n---\r\n", "scout"},
		{"no frontmatter", "name: scout\n", ""},
		{"body only", "---\nx: 1\n---\nname: scout\n", ""},
		{"unterminated", "---\nname: scout\n", ""},
		{"invalid yaml", "---\nname: [scout\n---\n", ""},
		{"empty", "", ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := frontmatterName([]byte(testCase.content)); got != testCase.want {
				t.Errorf("frontmatterName = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestTomlName(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		content string
		want    string
	}{
		{"plain", "name = \"scout\"\n", "scout"},
		{"no spaces", "name=\"scout\"\n", "scout"},
		{"space after equals", "name= \"scout\"\n", "scout"},
		{"indented", "  name = \"scout\"\n", "scout"},
		{"wide spacing", "name  =  \"scout\"\n", "scout"},
		{"comment", "name = \"scout\" # mine\n", "scout"},
		{"comment with a quote", "name = \"scout\" # \"mine\"\n", "scout"},
		{"literal", "name = 'scout' # mine\n", "scout"},
		{"escaped quote", "name = \"sc\\\"out\"\n", "sc\"out"},
		{"unterminated basic", "name = \"scout\n", ""},
		{"unterminated literal", "name = 'scout\n", ""},
		{"after other keys", "description = \"x\"\nname = \"scout\"\n", "scout"},
		{"other key", "nickname = \"scout\"\n", ""},
		{"unquoted", "name = scout\n", ""},
		{"in a table", "[t]\nname = \"scout\"\n", ""},
		{"in a multiline basic string", "text = \"\"\"\nname = \"scout\"\n\"\"\"\n", ""},
		{"after a closed multiline", "text = '''\nx\n'''\nname = \"scout\"\n", "scout"},
		{"single line triple quotes", "text = \"\"\"x\"\"\"\nname = \"scout\"\n", "scout"},
		{"line without equals", "junk\nname = \"scout\"\n", "scout"},
		{"empty", "", ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := tomlName([]byte(testCase.content)); got != testCase.want {
				t.Errorf("tomlName = %q, want %q", got, testCase.want)
			}
		})
	}
}
