package app

import (
	"context"
	"io"
	"log"
	"testing"

	"caatv/internal/control"
)

type audioRoutingExecutorStub struct {
	control.Executor
	snapshot       control.AudioRoutingSnapshot
	err            error
	calls          int
	routedProcess  uint32
	routedDeviceID string
}

func (s *audioRoutingExecutorStub) AudioRouting(context.Context) (control.AudioRoutingSnapshot, error) {
	s.calls++
	return s.snapshot, s.err
}

func TestAudioRoutingCancellationIsNotCached(t *testing.T) {
	application := newCastTestApp(t)
	stub := &audioRoutingExecutorStub{
		Executor: control.NewNoopExecutor(log.New(io.Discard, "", 0)),
		snapshot: control.AudioRoutingSnapshot{
			Available: true,
			Devices:   []control.AudioDeviceInfo{{ID: "device-1", Name: "桌面扬声器", Default: true}},
		},
		err: context.Canceled,
	}
	application.executor = stub

	if _, errText := application.audioRoutingSnapshot(context.Background()); errText == "" {
		t.Fatal("expected canceled snapshot to return an error")
	}
	stub.err = nil
	snapshot, errText := application.audioRoutingSnapshot(context.Background())
	if errText != "" || !snapshot.Available || stub.calls != 2 {
		t.Fatalf("canceled snapshot was cached: snapshot=%#v error=%q calls=%d", snapshot, errText, stub.calls)
	}
}

func (s *audioRoutingExecutorStub) RouteAudioApplication(_ context.Context, processID uint32, deviceID string) error {
	s.routedProcess = processID
	s.routedDeviceID = deviceID
	return nil
}

func TestAudioRoutingSnapshotAndAction(t *testing.T) {
	application := newCastTestApp(t)
	stub := &audioRoutingExecutorStub{
		Executor: control.NewNoopExecutor(log.New(io.Discard, "", 0)),
		snapshot: control.AudioRoutingSnapshot{
			Available: true,
			Devices:   []control.AudioDeviceInfo{{ID: "device-1", Name: "桌面扬声器", Default: true}},
			Applications: []control.AudioApplicationInfo{{
				ProcessID: 42, ProcessName: "music", DeviceID: "device-1", DeviceName: "桌面扬声器", Volume: .8,
			}},
			Status: "1 个输出设备 · 1 个活动应用",
		},
	}
	application.executor = stub

	snapshot, errText := application.audioRoutingSnapshot(context.Background())
	if errText != "" || len(snapshot.Devices) != 1 || len(snapshot.Applications) != 1 {
		t.Fatalf("unexpected routing snapshot: %#v, error %q", snapshot, errText)
	}
	if err := application.performAction(context.Background(), actionRequest{Type: "audio_route", TargetID: "42", Text: "device-1"}); err != nil {
		t.Fatal(err)
	}
	if stub.routedProcess != 42 || stub.routedDeviceID != "device-1" {
		t.Fatalf("unexpected route call: process=%d device=%q", stub.routedProcess, stub.routedDeviceID)
	}
}

func TestPrepareCastStartKeepsAudioDevice(t *testing.T) {
	deviceID := `{0.0.0.00000000}.{01234567-89ab-cdef-0123-456789abcdef}`
	prepared, err := prepareCastStart(castStartRequest{URL: "https://example.com/video.mp4", AudioDeviceID: deviceID}, "test")
	if err != nil {
		t.Fatal(err)
	}
	if prepared.AudioDeviceID != deviceID {
		t.Fatalf("audio device = %q", prepared.AudioDeviceID)
	}
}
