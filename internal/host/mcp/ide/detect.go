package ide

import (
	"encoding/json"
	"net"
	"net/url"
	"slices"
	"strings"
)

const (
	ReasonName = "name-match"
	ReasonPort = "ide-port"
)

type entry struct {
	URL string `json:"url"`
}

func names() []string {
	return []string{"goland", "intellij", "webstorm", "pycharm", "jetbrains", "vscode"}
}

func ports() []string { return []string{"63342", "64342"} }

func Reason(key string, raw json.RawMessage) string {
	tokens := strings.FieldsFunc(strings.ToLower(key), func(char rune) bool {
		return char == '-' || char == '_' || char == '.' || char == ' '
	})
	if slices.ContainsFunc(
		tokens,
		func(token string) bool { return slices.Contains(names(), token) },
	) {
		return ReasonName
	}
	var server entry
	if json.Unmarshal(raw, &server) != nil {
		return ""
	}
	address, err := url.Parse(server.URL)
	if err != nil || !isLoopback(address.Hostname()) {
		return ""
	}
	if slices.Contains(ports(), address.Port()) {
		return ReasonPort
	}
	return ""
}

func isLoopback(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
