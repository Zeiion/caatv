package app

import "testing"

func TestWSHeartbeatResponse(t *testing.T) {
	t.Parallel()

	response, ok := wsHeartbeatResponse(wsMessage{Type: "ping"})
	if !ok || response["type"] != "pong" {
		t.Fatalf("expected pong response, got ok=%t response=%+v", ok, response)
	}
	if response, ok := wsHeartbeatResponse(wsMessage{Type: "pointer.move"}); ok || response != nil {
		t.Fatalf("non-heartbeat message should not produce response: ok=%t response=%+v", ok, response)
	}
}
