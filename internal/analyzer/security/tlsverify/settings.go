package tlsverify

import (
	"cmp"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const unverifiedContext = "_create_unverified_context"

func isUnsafe(setting syntax.Setting, file *syntax.File) bool {
	switch file.Language {
	case language.Go:
		return setting.Key == "InsecureSkipVerify" && setting.Value == "true" &&
			!hasOwnCheck(setting.Beside)
	case language.Python:
		return isUnsafePython(setting, file.Imports) && !isServerContext(setting, file.Calls)
	case language.Dart:
		return isUnsafeDart(setting)
	case language.TypeScript, language.JavaScript, language.Svelte:
		return isUnsafeScript(setting)
	}
	return false
}

func isUnsafePython(setting syntax.Setting, imports []syntax.Import) bool {
	isOff := setting.Value == "False"
	switch setting.Key {
	case "check_hostname",
		"ssl_check_hostname",
		"verify_ssl",
		"ssl_verify",
		"verify_certs",
		"verify_ssl_certs":
		return isOff
	case "verify_mode", "cert_reqs":
		return strings.HasSuffix(setting.Value, "CERT_NONE")
	case "ssl_cert_reqs":
		value := strings.ToLower(setting.Value)
		return value == "none" || strings.HasSuffix(value, "cert_none")
	case "_create_default_https_context":
		return strings.HasSuffix(setting.Value, unverifiedContext)
	case "PYTHONHTTPSVERIFY":
		return setting.Value == "0"
	case "verify":
		// Token and schema libraries have a verify option of their own.
		return isOff && importsAny(imports, "requests", "httpx", "urllib3", "boto3", "botocore")
	case "ssl":
		return isOff && importsAny(imports, "aiohttp")
	}
	return false
}

func hasOwnCheck(beside string) bool {
	return slices.ContainsFunc(strings.Fields(beside), func(key string) bool {
		return key == "VerifyPeerCertificate" || key == "VerifyConnection"
	})
}

func isServerContext(setting syntax.Setting, calls []syntax.Call) bool {
	isServer := false
	for _, call := range calls {
		target := cmp.Or(call.Member, call.Assign)
		if setting.Owner == "" || target != setting.Owner || call.Line > setting.Line {
			continue
		}
		// A server context asks no certificate of its clients unless it is told to.
		isServer = slices.ContainsFunc(call.Args, func(arg syntax.Arg) bool {
			return strings.HasSuffix(arg.Text, "PROTOCOL_TLS_SERVER") ||
				strings.HasSuffix(arg.Text, "CLIENT_AUTH")
		})
	}
	return isServer
}

func isUnsafeScript(setting syntax.Setting) bool {
	switch setting.Key {
	case "rejectUnauthorized", "strictSSL":
		return setting.Value == "false"
	case "NODE_TLS_REJECT_UNAUTHORIZED":
		return setting.Value == "0"
	case "checkServerIdentity":
		return setting.Value == "() undefined" || setting.Value == "() null"
	}
	return false
}

func isUnsafeDart(setting syntax.Setting) bool {
	switch setting.Key {
	case "badCertificateCallback", "onBadCertificate":
		return setting.Value == "() true" || setting.Value == "allowBadCertificates"
	}
	return false
}

func importsAny(imports []syntax.Import, modules ...string) bool {
	return slices.ContainsFunc(imports, func(imported syntax.Import) bool {
		root, _, _ := strings.Cut(imported.Literal, ".")
		return slices.Contains(modules, root)
	})
}
