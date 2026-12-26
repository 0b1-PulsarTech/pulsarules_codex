package language

type ID string

const (
	Go         ID = "go"
	Dart       ID = "dart"
	TypeScript ID = "typescript"
	JavaScript ID = "javascript"
	Svelte     ID = "svelte"
	Vue        ID = "vue"
	Rust       ID = "rust"
	Python     ID = "python"
	Java       ID = "java"
	Kotlin     ID = "kotlin"
	Scala      ID = "scala"
	Swift      ID = "swift"
	CLang      ID = "c"
	CPP        ID = "cpp"
	CSharp     ID = "csharp"
	PHP        ID = "php"
	Proto      ID = "proto"
	Ruby       ID = "ruby"
	Shell      ID = "shell"
	YAML       ID = "yaml"
	TOML       ID = "toml"
	SQL        ID = "sql"
	Lua        ID = "lua"
	HTML       ID = "html"
	Nix        ID = "nix"
	Terraform  ID = "terraform"
	Dockerfile ID = "dockerfile"
)

func (id ID) IsScriptFamily() bool {
	return id == TypeScript || id == JavaScript || id == Svelte
}

func ScriptLanguages() []ID {
	return []ID{
		Go, Python, TypeScript, JavaScript, Svelte,
		Dart,
	}
}

func (id ID) GlobalObjects() []string {
	if id.IsScriptFamily() {
		return []string{"window", "globalThis", "self"}
	}
	return nil
}
