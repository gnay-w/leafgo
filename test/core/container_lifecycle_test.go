// container_lifecycle_test.go — Container 启停、冻结登记、Stop 拒 Get 等契约测试。
//
// 契约见 docs/core-ioc.md；测试布局见 docs/testing.md。
package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/gnay-w/leafgo/core"
)

func TestRegisterAfterStartFails(t *testing.T) {
	c := core.New()
	if err := c.Register(newHelloService); err != nil {
		t.Fatal(err)
	}
	if err := c.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	err := c.Register(func() *int { v := 1; return &v })
	if err == nil {
		t.Fatal("expected Register after Start to fail")
	}
}

func TestStopRejectsGet(t *testing.T) {
	c := core.New()
	_ = c.Register(newHelloService)
	_ = c.Start(context.Background())
	_ = c.Stop(context.Background())
	_, err := core.Get[*helloService](c)
	if err == nil {
		t.Fatal("expected Get after Stop to fail")
	}
}

func TestMissingDependencyFailsStart(t *testing.T) {
	c := core.New()
	if err := c.Register(func(dep *helloService) *struct{ H *helloService } {
		return &struct{ H *helloService }{H: dep}
	}); err != nil {
		t.Fatal(err)
	}
	err := c.Start(context.Background())
	if err == nil {
		t.Fatal("expected missing dependency to fail Start")
	}
}

type repo struct{}

func newRepo() *repo { return &repo{} }

type service struct {
	r *repo
}

func newService(r *repo) *service { return &service{r: r} }

func TestRegisterDependencyGraph(t *testing.T) {
	c := core.New()
	if err := c.Register(newRepo); err != nil {
		t.Fatal(err)
	}
	if err := c.Register(newService); err != nil {
		t.Fatal(err)
	}
	if err := c.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	svc, err := core.Get[*service](c)
	if err != nil {
		t.Fatal(err)
	}
	if svc.r == nil {
		t.Fatal("dependency not injected")
	}
}

type startStopProbe struct {
	started bool
	stopped bool
}

func (p *startStopProbe) OnStart(ctx context.Context) error {
	p.started = true
	return nil
}

func (p *startStopProbe) OnStop(ctx context.Context) error {
	p.stopped = true
	return nil
}

func newStartStopProbe() *startStopProbe { return &startStopProbe{} }

func TestStarterStopperCallbacks(t *testing.T) {
	c := core.New()
	_ = c.Register(newStartStopProbe)
	_ = c.Start(context.Background())
	p, err := core.Get[*startStopProbe](c)
	if err != nil {
		t.Fatal(err)
	}
	if !p.started {
		t.Fatal("OnStart not called")
	}
	_ = c.Stop(context.Background())
	if !p.stopped {
		t.Fatal("OnStop not called")
	}
}

func TestDuplicateRegisterFails(t *testing.T) {
	c := core.New()
	_ = c.Register(newHelloService)
	err := c.Register(newHelloService)
	if err == nil {
		t.Fatal("expected duplicate register to fail")
	}
}

func TestRegisterNonFuncFails(t *testing.T) {
	c := core.New()
	err := c.Register(42)
	if err == nil {
		t.Fatal("expected non-func Register to fail")
	}
}

func TestCtorReturningError(t *testing.T) {
	c := core.New()
	boom := errors.New("boom")
	_ = c.Register(func() (*helloService, error) { return nil, boom })
	err := c.Start(context.Background())
	if !errors.Is(err, boom) {
		t.Fatalf("got %v want %v", err, boom)
	}
}
