package control

import (
	"context"
	"log"

	"caatv/internal/store"
)

type NoopExecutor struct {
	logger *log.Logger
}

func NewNoopExecutor(logger *log.Logger) *NoopExecutor {
	return &NoopExecutor{logger: logger}
}

func (n *NoopExecutor) Name() string {
	return "noop"
}

func (n *NoopExecutor) MovePointer(context.Context, float64, float64) error {
	n.logger.Printf("noop: move pointer")
	return nil
}

func (n *NoopExecutor) Click(_ context.Context, button string, double bool) error {
	n.logger.Printf("noop: click button=%s double=%t", button, double)
	return nil
}

func (n *NoopExecutor) ButtonDown(_ context.Context, button string) error {
	n.logger.Printf("noop: button down=%s", button)
	return nil
}

func (n *NoopExecutor) ButtonUp(_ context.Context, button string) error {
	n.logger.Printf("noop: button up=%s", button)
	return nil
}

func (n *NoopExecutor) Scroll(_ context.Context, delta int) error {
	n.logger.Printf("noop: scroll delta=%d", delta)
	return nil
}

func (n *NoopExecutor) KeyTap(_ context.Context, key string, modifiers []string) error {
	n.logger.Printf("noop: key=%s modifiers=%v", key, modifiers)
	return nil
}

func (n *NoopExecutor) SendText(_ context.Context, text string) error {
	n.logger.Printf("noop: text=%q", text)
	return nil
}

func (n *NoopExecutor) MediaCommand(_ context.Context, action string) error {
	n.logger.Printf("noop: media=%s", action)
	return nil
}

func (n *NoopExecutor) SystemCommand(_ context.Context, action string) error {
	n.logger.Printf("noop: system=%s", action)
	return nil
}

func (n *NoopExecutor) Launch(_ context.Context, launcher store.Launcher) error {
	n.logger.Printf("noop: launch id=%s target=%s", launcher.ID, launcher.Target)
	return nil
}

func (n *NoopExecutor) StartTVMode(ctx context.Context, launcher store.Launcher, fullscreenKey string) error {
	n.logger.Printf("noop: tv mode id=%s key=%s", launcher.ID, fullscreenKey)
	return n.Launch(ctx, launcher)
}
