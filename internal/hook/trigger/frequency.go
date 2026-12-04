package trigger

import (
	"crypto/sha256"
	"encoding/hex"
)

type claimer[Input Payload] struct {
	markers Markers
}

func (cl claimer[Input]) claim(row Row[Input], in Input, content string) bool {
	const hashChars = 32
	key := row.claimKey()
	switch row.Frequency {
	case OncePerSession:
		return cl.markers.OncePerSession(key)
	case OncePerAgent:
		return cl.markers.OncePerSession(key + "-agent-" + AgentKey(in.Agent()))
	case OncePerTurn:
		return cl.markers.OncePerTurn(key)
	case OncePerWindow:
		return cl.markers.OncePerWindow(key, row.Window)
	case OncePerFile:
		file := row.Key(in)
		return cl.markers.FirstEmission(key+"-"+digest(file, hashChars), file)
	case OncePerContent:
		if row.Key != nil {
			key += "-" + digest(row.Key(in), hashChars)
		}
		return cl.markers.FirstEmission(key, content)
	default:
		return true
	}
}

func (cl claimer[Input]) taken(row Row[Input], in Input) bool {
	const hashChars = 32
	key := row.claimKey()
	switch row.Frequency {
	case OncePerSession:
		return cl.markers.SessionClaimed(key)
	case OncePerAgent:
		return cl.markers.SessionClaimed(key + "-agent-" + AgentKey(in.Agent()))
	case OncePerTurn:
		return cl.markers.TurnClaimed(key)
	case OncePerWindow:
		return cl.markers.WindowClaimed(key, row.Window)
	case OncePerFile:
		file := row.Key(in)
		return cl.markers.EmissionSeen(key+"-"+digest(file, hashChars), file)
	default:
		return false
	}
}

func AgentKey(agentID string) string {
	const mainAgent, agentChars = "main", 16
	if agentID == "" {
		return mainAgent
	}
	return digest(agentID, agentChars)
}

func digest(value string, chars int) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])[:chars]
}
