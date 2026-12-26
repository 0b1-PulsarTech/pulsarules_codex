package messageshape

import "testing"

func TestDartProjectClassParentsReported(t *testing.T) {
	t.Parallel()

	runParentCases(t, []parentCase{
		{
			name: "error class without parent",
			files: map[string]string{
				"lib/a.dart": classCallSource(
					"class LoginError {}",
					`LoginError("Invalid session")`,
				),
			},
			want: []string{"lib/a.dart:3: " + wantCapital},
		},
		{
			name: "extends Error",
			files: map[string]string{
				"lib/a.dart": classCallSource(
					"class LoginError extends Error {}",
					`LoginError("Invalid session")`,
				),
			},
			want: []string{"lib/a.dart:3: " + wantCapital},
		},
		{
			name: "extends Exception",
			files: map[string]string{
				"lib/a.dart": classCallSource(
					"class LoginError extends Exception {}",
					`LoginError("Invalid session")`,
				),
			},
			want: []string{"lib/a.dart:3: " + wantCapital},
		},
		{
			name: "extends DomainError",
			files: map[string]string{
				"lib/a.dart": classCallSource(
					"class LoginError extends DomainError {}",
					`LoginError("Invalid session")`,
				),
			},
			want: []string{"lib/a.dart:3: " + wantCapital},
		},
		{
			name: "implements Exception",
			files: map[string]string{
				"lib/a.dart": classCallSource(
					"class LoginError implements Exception {}",
					`LoginError("Invalid session")`,
				),
			},
			want: []string{"lib/a.dart:3: " + wantCapital},
		},
		{
			name: "deep chain reaches Exception",
			files: map[string]string{
				"lib/a.dart": "class BaseIssue extends Exception {}\n" +
					"class LoginError extends BaseIssue {}\nvoid run() {\n" +
					"  LoginError(\"Invalid session\");\n}\n",
			},
			want: []string{"lib/a.dart:4: " + wantCapital},
		},
		{
			name: "duplicate name one without parent",
			files: map[string]string{
				"lib/a.dart": classCallSource(
					"class FormError extends StatelessWidget {}",
					`FormError("Invalid session")`,
				),
				"lib/b.dart": "class FormError {}\n",
			},
			want: []string{"lib/a.dart:3: " + wantCapital},
		},
	})
}
