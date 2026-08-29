package app

import (
	"bytes"
	"encoding/json"
	"net"
	"testing"
	"time"
)

func TestFCastPacketRoundTripUsesLittleEndianLength(t *testing.T) {
	packet, err := encodeFCastPacket(fcastOpcodePlay, map[string]any{"container": "video/mp4", "url": "https://example.com/movie.mp4"})
	if err != nil {
		t.Fatal(err)
	}
	opcode, body, err := readFCastPacket(bytes.NewReader(packet))
	if err != nil {
		t.Fatal(err)
	}
	if opcode != fcastOpcodePlay {
		t.Fatalf("opcode=%d", opcode)
	}
	var message fcastPlayMessage
	if err := json.Unmarshal(body, &message); err != nil {
		t.Fatal(err)
	}
	if message.Container != "video/mp4" || message.URL != "https://example.com/movie.mp4" {
		t.Fatalf("unexpected play message: %+v", message)
	}
}

func TestFCastV3SessionPlayControlAndStateSync(t *testing.T) {
	application := newCastTestApp(t)
	server, client := net.Pipe()
	session := &fcastSession{app: application, conn: server, version: 2, remote: "pipe"}
	application.fcastMu.Lock()
	application.fcastSessions[session] = struct{}{}
	application.fcastMu.Unlock()
	go session.run()
	defer client.Close()

	_ = client.SetDeadline(time.Now().Add(3 * time.Second))
	opcode, body, err := readFCastPacket(client)
	if err != nil || opcode != fcastOpcodeVersion || !bytes.Contains(body, []byte(`"version":3`)) {
		t.Fatalf("receiver version opcode=%d body=%s err=%v", opcode, body, err)
	}
	writeFCastTestPacket(t, client, fcastOpcodeVersion, map[string]int{"version": 3})
	opcode, _, err = readFCastPacket(client)
	if err != nil || opcode != fcastOpcodeInitial {
		t.Fatalf("initial opcode=%d err=%v", opcode, err)
	}
	for range 2 {
		if _, _, err := readFCastPacket(client); err != nil {
			t.Fatal(err)
		}
	}

	writeFCastTestPacket(t, client, fcastOpcodePlay, map[string]any{
		"container": "application/vnd.apple.mpegurl",
		"url":       "https://example.com/live.m3u8",
		"time":      12.5,
		"speed":     1.25,
		"metadata":  map[string]any{"type": 0, "title": "FCast Live"},
	})
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		status := application.currentCastStatus()
		if status.Active && status.Source == "FCast" {
			if status.Title != "FCast Live" || status.Mode != "media" {
				t.Fatalf("unexpected cast status: %+v", status)
			}
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !application.currentCastStatus().Active {
		t.Fatal("FCast play did not activate cast")
	}
	playUpdateSeen := false
	for range 4 {
		opcode, _, err := readFCastPacket(client)
		if err != nil {
			t.Fatal(err)
		}
		if opcode == fcastOpcodePlayUpdate {
			playUpdateSeen = true
			break
		}
	}
	if !playUpdateSeen {
		t.Fatal("receiver did not broadcast PlayUpdate")
	}

	writeFCastTestPacket(t, client, fcastOpcodePause, nil)
	deadline = time.Now().Add(time.Second)
	for time.Now().Before(deadline) && application.currentCastStatus().Status != "paused" {
		time.Sleep(10 * time.Millisecond)
	}
	if application.currentCastStatus().Status != "paused" {
		t.Fatalf("pause not applied: %+v", application.currentCastStatus())
	}
}

func writeFCastTestPacket(t *testing.T, conn net.Conn, opcode byte, message any) {
	t.Helper()
	packet, err := encodeFCastPacket(opcode, message)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write(packet); err != nil {
		t.Fatal(err)
	}
}
