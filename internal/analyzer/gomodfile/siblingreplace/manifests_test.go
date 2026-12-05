package siblingreplace

import "slices"

func manifestCases() []testCase {
	return slices.Concat(dartManifestCases(), nodeManifestCases(), pythonManifestCases())
}

func dartManifestCases() []testCase {
	const root = "name: root\nworkspace:\n  - pkgs/app\n  - pkgs/core\n"
	return []testCase{
		{
			name: "dart sibling by hosted version",
			files: map[string]string{
				"pubspec.yaml":           root,
				"pkgs/app/pubspec.yaml":  "name: app\ndependencies:\n  core: ^1.0.0\n",
				"pkgs/core/pubspec.yaml": "name: core\n",
			},
			want: []string{
				"error pkgs/app/pubspec.yaml:3: app depends on sibling core without a local path",
			},
		},
		{
			name: "dart sibling by path",
			files: map[string]string{
				"pubspec.yaml": root,
				"pkgs/app/pubspec.yaml": "name: app\ndependencies:\n  core:\n" +
					"    path: ../core\n",
				"pkgs/core/pubspec.yaml": "name: core\n",
			},
		},
		{
			name: "dart sibling covered by path override",
			files: map[string]string{
				"pubspec.yaml": root,
				"pkgs/app/pubspec.yaml": "name: app\ndependencies:\n  core: ^1.0.0\n" +
					"dependency_overrides:\n  core:\n    path: ../core\n",
				"pkgs/core/pubspec.yaml": "name: core\n",
			},
		},
		{
			name: "dart workspace resolution links siblings",
			files: map[string]string{
				"pubspec.yaml":           root,
				"pkgs/app/pubspec.yaml":  "name: app\nresolution: workspace\ndependencies:\n  core: any\n",
				"pkgs/core/pubspec.yaml": "name: core\n",
			},
		},
		{
			name:   "dart ignored sibling",
			params: map[string]any{"ignore": []any{"core"}},
			files: map[string]string{
				"pubspec.yaml":           root,
				"pkgs/app/pubspec.yaml":  "name: app\ndependencies:\n  core: ^1.0.0\n",
				"pkgs/core/pubspec.yaml": "name: core\n",
			},
		},
		{
			name: "dart unparsable member",
			files: map[string]string{
				"pubspec.yaml":          root,
				"pkgs/app/pubspec.yaml": "a: [",
			},
			want: []string{
				"warning pkgs/app/pubspec.yaml:0: pkgs/app/pubspec.yaml cannot be parsed",
			},
		},
	}
}

func nodeManifestCases() []testCase {
	const root = "{\"workspaces\": [\"packages/*\"]}"
	return []testCase{
		{
			name: "node sibling by registry range",
			files: map[string]string{
				"package.json":              root,
				"packages/web/package.json": "{\n  \"name\": \"@acme/web\",\n  \"dependencies\": {\n    \"@acme/ui\": \"^1.0.0\"\n  }\n}\n",
				"packages/ui/package.json":  "{\"name\": \"@acme/ui\"}",
			},
			want: []string{
				"error packages/web/package.json:4: @acme/web depends on sibling @acme/ui without a local link",
			},
		},
		{
			name: "node sibling by wildcard range is linked by the workspace",
			files: map[string]string{
				"package.json":              root,
				"packages/web/package.json": "{\"name\": \"web\", \"dependencies\": {\"ui\": \"*\"}}",
				"packages/ui/package.json":  "{\"name\": \"ui\"}",
			},
		},
		{
			name: "node sibling with workspace protocol",
			files: map[string]string{
				"package.json":              root,
				"packages/web/package.json": "{\"name\": \"web\", \"devDependencies\": {\"ui\": \"workspace:*\"}}",
				"packages/ui/package.json":  "{\"name\": \"ui\"}",
			},
		},
		{
			name: "node sibling with file protocol in object workspaces",
			files: map[string]string{
				"package.json":              "{\"workspaces\": {\"packages\": [\"packages/web\", \"packages/ui\"]}}",
				"packages/web/package.json": "{\"name\": \"web\", \"dependencies\": {\"ui\": \"file:../ui\"}}",
				"packages/ui/package.json":  "{\"name\": \"ui\"}",
			},
		},
		{
			name: "node external dependency is not a sibling",
			files: map[string]string{
				"package.json":              root,
				"packages/web/package.json": "{\"name\": \"web\", \"dependencies\": {\"left-pad\": \"^1.0.0\"}}",
				"packages/ui/package.json":  "{\"name\": \"ui\"}",
			},
		},
		{
			name: "node unparsable member",
			files: map[string]string{
				"package.json":              root,
				"packages/web/package.json": "{",
			},
			want: []string{
				"warning packages/web/package.json:0: packages/web/package.json cannot be parsed",
			},
		},
	}
}

func pythonManifestCases() []testCase {
	const root = "[tool.uv.workspace]\nmembers = [\"libs/*\"]\n"
	return []testCase{
		{
			name: "python sibling without a source",
			files: map[string]string{
				"pyproject.toml":           root,
				"libs/app/pyproject.toml":  "[project]\nname = \"acme_app\"\ndependencies = [\n  \"acme.core>=1.0\",\n]\n",
				"libs/core/pyproject.toml": "[project]\nname = \"acme-core\"\n",
			},
			want: []string{
				"error libs/app/pyproject.toml:4: acme-app depends on sibling acme-core without a local source",
			},
		},
		{
			name: "python sibling with a workspace source",
			files: map[string]string{
				"pyproject.toml": root,
				"libs/app/pyproject.toml": "[project]\nname = \"app\"\ndependencies = [\"core\"]\n" +
					"[tool.uv.sources]\ncore = { workspace = true }\n",
				"libs/core/pyproject.toml": "[project]\nname = \"core\"\n",
			},
		},
		{
			name: "python sibling with a path source",
			files: map[string]string{
				"pyproject.toml": root,
				"libs/app/pyproject.toml": "[project]\nname = \"app\"\ndependencies = [\"core ; python_version > '3.9'\"]\n" +
					"[tool.uv.sources]\ncore = { path = \"../core\" }\n",
				"libs/core/pyproject.toml": "[project]\nname = \"core\"\n",
			},
		},
		{
			name: "python external dependency is not a sibling",
			files: map[string]string{
				"pyproject.toml":           root,
				"libs/app/pyproject.toml":  "[project]\nname = \"app\"\ndependencies = [\"requests>=2\"]\n",
				"libs/core/pyproject.toml": "[project]\nname = \"core\"\n",
			},
		},
		{
			name: "python unparsable member",
			files: map[string]string{
				"pyproject.toml":          root,
				"libs/app/pyproject.toml": "[project",
			},
			want: []string{
				"warning libs/app/pyproject.toml:0: libs/app/pyproject.toml cannot be parsed",
			},
		},
	}
}
