package app

import (
	"context"
	"errors"
	"io"
	"log"
	"testing"

	"caatv/internal/control"
)

type applicationManagerExecutorStub struct {
	control.Executor
	applications []control.RunningApplicationInfo
	err          error
	calls        int
	processID    uint32
	processName  string
	action       string
}

func (s *applicationManagerExecutorStub) RunningApplications(context.Context) ([]control.RunningApplicationInfo, error) {
	s.calls++
	return s.applications, s.err
}

func (s *applicationManagerExecutorStub) ControlApplication(_ context.Context, processID uint32, processName, action string) error {
	s.processID = processID
	s.processName = processName
	s.action = action
	return s.err
}

func TestRunningApplicationsSnapshotAndCloseAction(t *testing.T) {
	application := newCastTestApp(t)
	stub := &applicationManagerExecutorStub{
		Executor: control.NewNoopExecutor(log.New(io.Discard, "", 0)),
		applications: []control.RunningApplicationInfo{{
			ProcessID: 42, ProcessName: "notepad.exe", Title: "notes.txt - Notepad", WindowTitles: []string{"notes.txt - Notepad"}, WindowCount: 1,
		}},
	}
	application.executor = stub

	applications, errText := application.runningApplicationsSnapshot(context.Background())
	if errText != "" || len(applications) != 1 || applications[0].ProcessID != 42 {
		t.Fatalf("unexpected applications: %#v, error %q", applications, errText)
	}
	if err := application.performAction(context.Background(), actionRequest{
		Type: "application", Action: "close", TargetID: "42", Text: "notepad.exe", Confirm: true,
	}); err != nil {
		t.Fatal(err)
	}
	if stub.processID != 42 || stub.processName != "notepad.exe" || stub.action != "close" {
		t.Fatalf("unexpected control call: %#v", stub)
	}
}

func TestApplicationActionRequiresConfirmation(t *testing.T) {
	application := newCastTestApp(t)
	application.executor = &applicationManagerExecutorStub{Executor: control.NewNoopExecutor(log.New(io.Discard, "", 0))}
	if err := application.performAction(context.Background(), actionRequest{
		Type: "application", Action: "force_kill", TargetID: "42", Text: "notepad.exe",
	}); err == nil {
		t.Fatal("expected unconfirmed application action to fail")
	}
}

func TestRunningApplicationCancellationIsNotCached(t *testing.T) {
	application := newCastTestApp(t)
	stub := &applicationManagerExecutorStub{
		Executor: control.NewNoopExecutor(log.New(io.Discard, "", 0)),
		err:      context.Canceled,
	}
	application.executor = stub
	if _, errText := application.runningApplicationsSnapshot(context.Background()); errText == "" {
		t.Fatal("expected cancellation error")
	}
	stub.err = nil
	stub.applications = []control.RunningApplicationInfo{{ProcessID: 9, ProcessName: "app.exe", Title: "App", WindowCount: 1}}
	applications, errText := application.runningApplicationsSnapshot(context.Background())
	if errText != "" || len(applications) != 1 || stub.calls != 2 {
		t.Fatalf("cancellation was cached: applications=%#v error=%q calls=%d", applications, errText, stub.calls)
	}
}

func TestApplicationActionPropagatesExecutorError(t *testing.T) {
	application := newCastTestApp(t)
	application.executor = &applicationManagerExecutorStub{
		Executor: control.NewNoopExecutor(log.New(io.Discard, "", 0)),
		err:      errors.New("protected"),
	}
	if err := application.performAction(context.Background(), actionRequest{
		Type: "application", Action: "close", TargetID: "42", Text: "app.exe", Confirm: true,
	}); err == nil || err.Error() != "protected" {
		t.Fatalf("unexpected error: %v", err)
	}
}
