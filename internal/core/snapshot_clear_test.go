package core

import "testing"

// Stopping the core must not leave its last tables resident: users watch Task
// Manager after pressing stop and expect the process to give memory back.
func TestSetStartedFalseClearsCoreState(t *testing.T) {
	s := NewState()
	s.SetStarted(true)
	s.SetProxies(map[string]Proxy{"GLOBAL": {Name: "GLOBAL", All: []string{"DIRECT"}}})
	s.SetRules([]Rule{{Type: "MATCH", Payload: "DIRECT"}})
	s.SetConnections(Connections{Connections: []Connection{{ID: "c1"}}})
	s.AppendLog(LogEntry{Type: "info", Payload: "hello"})
	s.SetVersion(Version{Version: "1.19.34"}, "rule")

	s.SetStarted(false)
	v := s.View()
	if v.Started || len(v.Proxies) != 0 || len(v.Rules) != 0 || len(v.Connections) != 0 || len(v.Logs) != 0 || v.Version != "" {
		t.Fatalf("stopped state retained core data: %+v", v)
	}
}
