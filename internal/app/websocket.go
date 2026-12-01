package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

func (a *App) handleWS(w http.ResponseWriter, r *http.Request) {
	device, ok := a.requirePairedDevice(w, r)
	if !ok {
		return
	}
	a.acquireControl(device.Token, device.Label)

	conn, err := a.upgrader.Upgrade(w, r, nil)
	if err != nil {
		a.releaseControl(device.Token)
		return
	}

	var writeMu sync.Mutex
	writeWSJSON := func(payload any) error {
		writeMu.Lock()
		defer writeMu.Unlock()
		_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
		return conn.WriteJSON(payload)
	}

	done := make(chan struct{})
	pingTicker := time.NewTicker(30 * time.Second)
	heldButtons := make(map[string]bool)
	disconnectReason := "连接结束"
	defer func() {
		close(done)
		pingTicker.Stop()
		_ = conn.Close()
		// A lost phone connection must not leave a desktop drag pressed.
		for button := range heldButtons {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			_ = a.executor.ButtonUp(ctx, button)
			cancel()
		}
		a.releaseControl(device.Token)
		a.logEvent("控制设备断开：%s（%s）", device.Label, disconnectReason)
	}()

	a.logEvent("控制设备连接：%s", device.Label)
	_ = a.store.TouchDevice(device.Token)

	conn.SetReadLimit(2048)
	_ = conn.SetReadDeadline(time.Now().Add(90 * time.Second))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(90 * time.Second))
	})
	if err := writeWSJSON(map[string]string{"type": "ready"}); err != nil {
		disconnectReason = "写入就绪消息失败：" + err.Error()
		return
	}

	go func() {
		for {
			select {
			case <-pingTicker.C:
				writeMu.Lock()
				_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
				err := conn.WriteMessage(websocket.PingMessage, nil)
				writeMu.Unlock()
				if err != nil {
					a.logger.Printf("ws ping failed: label=%q remote=%s err=%v", device.Label, r.RemoteAddr, err)
					_ = conn.Close()
					return
				}
			case <-done:
				return
			}
		}
	}()

	for {
		var msg wsMessage
		if err := conn.ReadJSON(&msg); err != nil {
			disconnectReason = describeWSClose(err)
			a.logger.Printf("ws disconnected: label=%q remote=%s reason=%s", device.Label, r.RemoteAddr, disconnectReason)
			break
		}

		_ = conn.SetReadDeadline(time.Now().Add(90 * time.Second))
		if _, stillPaired := a.store.ValidateToken(device.Token); !stillPaired {
			_ = writeWSJSON(map[string]string{"type": "device_removed"})
			disconnectReason = "配对设备已解绑"
			break
		}
		if response, ok := wsHeartbeatResponse(msg); ok {
			if err := writeWSJSON(response); err != nil {
				disconnectReason = "写入心跳响应失败：" + err.Error()
				break
			}
			continue
		}
		if err := a.handleWSMessage(r.Context(), msg); err != nil {
			if writeErr := writeWSJSON(map[string]string{"type": "error", "message": err.Error()}); writeErr != nil {
				disconnectReason = "写入错误消息失败：" + writeErr.Error()
				break
			}
		} else if msg.Type == "pointer.down" {
			heldButtons[msg.Button] = true
		} else if msg.Type == "pointer.up" || msg.Type == "pointer.click" || msg.Type == "pointer.double_click" {
			delete(heldButtons, msg.Button)
		}
	}
}

func wsHeartbeatResponse(msg wsMessage) (map[string]string, bool) {
	if msg.Type != "ping" {
		return nil, false
	}
	return map[string]string{"type": "pong"}, true
}

func (a *App) handleWSMessage(ctx context.Context, msg wsMessage) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	switch msg.Type {
	case "pointer.move":
		return a.executor.MovePointer(ctx, msg.DX, msg.DY)
	case "pointer.scroll":
		return a.executor.Scroll(ctx, msg.Delta)
	case "pointer.click":
		return a.executor.Click(ctx, msg.Button, false)
	case "pointer.double_click":
		return a.executor.Click(ctx, msg.Button, true)
	case "pointer.down":
		return a.executor.ButtonDown(ctx, msg.Button)
	case "pointer.up":
		return a.executor.ButtonUp(ctx, msg.Button)
	case "ping":
		return nil
	default:
		return fmt.Errorf("unknown ws message: %s", msg.Type)
	}
}

func describeWSClose(err error) string {
	var closeErr *websocket.CloseError
	if errors.As(err, &closeErr) {
		switch closeErr.Code {
		case websocket.CloseNormalClosure:
			switch closeErr.Text {
			case "remote-retry":
				return "手机正在重新建立遥控通道"
			case "remote-hidden":
				return "遥控页进入后台或已离开"
			case "remote-offline":
				return "手机网络已离线"
			case "remote-disconnect":
				return "用户主动断开"
			}
			return "客户端正常关闭"
		case websocket.CloseGoingAway:
			return "客户端离开页面或网络切换"
		case websocket.CloseNoStatusReceived:
			return "连接关闭，未提供关闭码"
		}
		if closeErr.Text != "" {
			return fmt.Sprintf("关闭码 %d：%s", closeErr.Code, closeErr.Text)
		}
		return fmt.Sprintf("关闭码 %d", closeErr.Code)
	}

	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return "读超时或心跳超时"
	}
	if errors.Is(err, net.ErrClosed) {
		return "连接已关闭"
	}
	return err.Error()
}
