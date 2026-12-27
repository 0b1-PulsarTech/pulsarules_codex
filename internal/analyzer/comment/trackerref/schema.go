package trackerref

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type settings struct {
	extensions []string
	standards  []string
}

func defaultStandards() []string {
	return []string{
		"ADR", "AES", "AGPL", "ANSI", "ARM", "AVX", "BASE", "BCP", "BLAKE", "BSD", "COVID", "CP",
		"CRC", "CVE", "CWE", "DES", "ECMA", "EN", "EPL", "ES", "FIPS", "GB", "GMT", "GPL", "GPT",
		"HMAC", "HTTP", "IEC", "IEEE", "IP", "IPV", "ISO", "KOI", "LATIN", "LGPL", "MD", "MIT",
		"MP", "MPEG", "MPL", "NIST", "OAUTH", "PBKDF", "PCI", "PEP", "PKCS", "RFC", "RS", "RSA",
		"SEV", "SHA", "SOC", "SQL", "SSE", "SSL", "TLS", "TOP", "USB", "UTC", "UTF", "UUID",
		"WCAG", "WIN", "WINDOWS",
	}
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Extensions(
			language.SourceExtensions(), "every source extension",
			func(cfg *settings, value []string) { cfg.extensions = value },
		),
		pass.Strings(
			"standards", "prefixes of public standards, so UTF-8 or RFC-7231 is not read as a "+
				"card id", defaultStandards(),
			func(cfg *settings, value []string) { cfg.standards = value },
		),
	)
}
