package noop

import "app/internal/engine"

type NoopTask struct {
	ctx  *engine.TaskCtx
	name string
}

func New() *NoopTask {
	return &NoopTask{name: "noop"}
}

func (t *NoopTask) Name() string { return t.name }

func (t *NoopTask) Init(ctx *engine.TaskCtx) error {
	t.ctx = ctx
	return nil
}

func (t *NoopTask) Run() error {
	if t.ctx != nil && t.ctx.Logger != nil {
		t.ctx.Logger.Info("noop task running")
	}
	return nil
}

func (t *NoopTask) Stop() error { return nil }

func (t *NoopTask) DefaultConfig() any {
	return map[string]any{"enabled": true}
}
