package app

import (
	"context"
	"io"
	"log"
	"sync/atomic"
	"testing"
	"time"

	"caatv/internal/control"
)

type audioRoutingExecutorStub struct {
	control.Executor
	snapshot        control.AudioRoutingSnapshot
	err             error
	calls           int
	routedProcess   uint32
	routedDeviceID  string
	defaultDeviceID string
}

func (s *audioRoutingExecutorStub) AudioRouting(context.Context) (control.AudioRoutingSnapshot, error) {
	s.calls++
	return s.snapshot, s.err
}

func TestAudioRoutingCancellationIsNotCached(t *testing.T) {
	stub := &audioRoutingExecutorStub{
		Executor: control.NewNoopExecutor(log.New(io.Discard, "", 0)),
		snapshot: control.AudioRoutingSnapshot{
			Available: true,
			Devices:   []control.AudioDeviceInfo{{ID: "device-1", Name: "桌面扬声器", Default: true}},
		},
		err: context.Canceled,
	}
	application := newCastTestAppWithExecutor(t, stub)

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

func (s *audioRoutingExecutorStub) SetDefaultAudioDevice(_ context.Context, deviceID string) error {
	s.defaultDeviceID = deviceID
	return nil
}

func TestAudioRoutingSnapshotAndAction(t *testing.T) {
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
	application := newCastTestAppWithExecutor(t, stub)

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
	if err := application.performAction(context.Background(), actionRequest{Type: "audio_default", Text: "device-1"}); err != nil {
		t.Fatal(err)
	}
	if stub.defaultDeviceID != "device-1" {
		t.Fatalf("unexpected default audio call: device=%q", stub.defaultDeviceID)
	}
}

func TestDefaultAudioActionRequiresDevice(t *testing.T) {
	stub := &audioRoutingExecutorStub{Executor: control.NewNoopExecutor(log.New(io.Discard, "", 0))}
	application := newCastTestAppWithExecutor(t, stub)
	if err := application.performAction(context.Background(), actionRequest{Type: "audio_default"}); err == nil {
		t.Fatal("expected empty system default audio device to fail")
	}
}

type staleAudioRoutingExecutorStub struct {
	control.Executor
	firstStarted chan struct{}
	releaseFirst chan struct{}
	calls        atomic.Int32
	selected     atomic.Value
}

func (s *staleAudioRoutingExecutorStub) AudioRouting(ctx context.Context) (control.AudioRoutingSnapshot, error) {
	if s.calls.Add(1) == 1 {
		close(s.firstStarted)
		select {
		case <-s.releaseFirst:
		case <-ctx.Done():
			return control.AudioRoutingSnapshot{}, ctx.Err()
		}
		return control.AudioRoutingSnapshot{Available: true, Devices: []control.AudioDeviceInfo{{ID: "old", Default: true}}}, nil
	}
	return control.AudioRoutingSnapshot{Available: true, Devices: []control.AudioDeviceInfo{{ID: s.selected.Load().(string), Default: true}}}, nil
}

func (s *staleAudioRoutingExecutorStub) SetDefaultAudioDevice(_ context.Context, deviceID string) error {
	s.selected.Store(deviceID)
	return nil
}

func (s *staleAudioRoutingExecutorStub) RouteAudioApplication(context.Context, uint32, string) error {
	return nil
}

func TestDefaultAudioActionDiscardsInFlightOldSnapshot(t *testing.T) {
	stub := &staleAudioRoutingExecutorStub{
		Executor:     control.NewNoopExecutor(log.New(io.Discard, "", 0)),
		firstStarted: make(chan struct{}),
		releaseFirst: make(chan struct{}),
	}
	stub.selected.Store("old")
	application := newCastTestAppWithExecutor(t, stub)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	firstDone := make(chan struct{})
	go func() {
		_, _ = application.audioRoutingSnapshot(ctx)
		close(firstDone)
	}()
	select {
	case <-stub.firstStarted:
	case <-ctx.Done():
		t.Fatal("first audio enumeration did not start")
	}
	if err := application.performAction(ctx, actionRequest{Type: "audio_default", Text: "new"}); err != nil {
		close(stub.releaseFirst)
		t.Fatal(err)
	}
	close(stub.releaseFirst)
	select {
	case <-firstDone:
	case <-ctx.Done():
		t.Fatal("old audio enumeration did not finish")
	}
	snapshot, errText := application.audioRoutingSnapshot(ctx)
	if errText != "" || len(snapshot.Devices) != 1 || snapshot.Devices[0].ID != "new" || stub.calls.Load() != 2 {
		t.Fatalf("stale enumeration replaced new default: snapshot=%#v error=%q calls=%d", snapshot, errText, stub.calls.Load())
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
