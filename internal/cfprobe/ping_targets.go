package cfprobe

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
)

const maxPingTargets = 32

func parsePingTargets(raw string) ([]PingTarget, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	var list []PingTarget
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return nil, fmt.Errorf("invalid ping_targets: %w", err)
	}
	if len(list) > maxPingTargets {
		return nil, fmt.Errorf("ping_targets exceeds %d", maxPingTargets)
	}
	seen := map[string]bool{}
	out := list[:0]
	for _, t := range list {
		t.ID = strings.TrimSpace(t.ID)
		t.Name = strings.TrimSpace(t.Name)
		t.Target = strings.TrimSpace(t.Target)
		if t.ID == "" || t.Target == "" || t.Target == "0" {
			continue
		}
		if seen[t.ID] {
			return nil, fmt.Errorf("duplicate ping target id %s", t.ID)
		}
		seen[t.ID] = true
		if t.Name == "" {
			t.Name = t.ID
		}
		out = append(out, t)
	}
	return out, nil
}

func encodePingTargetsB64(list []PingTarget) string {
	if len(list) == 0 {
		return ""
	}
	b, err := json.Marshal(list)
	if err != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(b)
}

func decodePingTargetsB64(raw string) []PingTarget {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	b, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return nil
	}
	list, err := parsePingTargets(string(b))
	if err != nil {
		return nil
	}
	return list
}

func pingTargetsEqual(a, b []PingTarget) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func mustParsePingTargets(raw string) []PingTarget {
	list, _ := parsePingTargets(raw)
	return list
}

func pingTargetResults(targets []PingTarget, extra map[string]ProbeResult) []PingTargetResult {
	if len(targets) == 0 {
		return nil
	}
	out := make([]PingTargetResult, 0, len(targets))
	for _, t := range targets {
		r := extra[t.ID]
		out = append(out, PingTargetResult{
			ID: t.ID, Name: t.Name, Target: t.Target,
			Ping: probeRTTValue(t.Target, r),
			Loss: probeLossValue(t.Target, r),
		})
	}
	return out
}
