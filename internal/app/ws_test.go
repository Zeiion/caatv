package app

import (
	"testing"

	"github.com/gorilla/websocket"
)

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

func TestRemoteCloseReasons(t *testing.T) {
	for message, want := range map[string]string{
		"remote-retry":      "手机正在重新建立遥控通道",
		"remote-hidden":     "遥控页进入后台或已离开",
		"remote-offline":    "手机网络已离线",
		"remote-disconnect": "用户主动断开",
		"":                  "客户端正常关闭",
	} {
		if got := describeWSClose(&websocket.CloseError{Code: websocket.CloseNormalClosure, Text: message}); got != want {
			t.Errorf("%q: got %q, want %q", message, got, want)
		}
	}
}
