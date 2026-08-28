// container_test.go — 针对 core 门面与 api.Container 的黑盒测试（登记 / 启停 / 获取）。
//
// 路径镜像生产代码；布局与覆盖率见 docs/testing.md。
// 契约见 docs/core-ioc.md。
package core_test

import (
	"context"
	"testing"

	"github.com/gnay-w/leafgo/core"
)

type helloService struct {
	msg string
}

func newHelloService() *helloService {
	return &helloService{msg: "hi"}
}

func TestRegisterStartGetSingleton(t *testing.T) {
	c := core.New()
	if err := c.Register(newHelloService); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := c.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	got, err := core.Get[*helloService](c)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got == nil || got.msg != "hi" {
		t.Fatalf("unexpected instance: %#v", got)
	}
	again, err := core.Get[*helloService](c)
	if err != nil {
		t.Fatalf("Get again: %v", err)
	}
	if again != got {
		t.Fatal("singleton must return same instance")
	}
}
