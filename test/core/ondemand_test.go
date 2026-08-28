// Package core_test 的 ondemand_test.go：OnDemand 延迟解析黑盒测试。
//
// 契约见 docs/core-ioc.md。
package core_test

import (
	"context"
	"testing"

	"github.com/gnay-w/leafgo/core"
)

func TestOnDemandGet(t *testing.T) {
	c := core.New()
	_ = c.Register(newHelloService)
	_ = c.Start(context.Background())
	od := core.NewOnDemand[*helloService](c)
	got, err := od.Get()
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.msg != "hi" {
		t.Fatalf("bad ondemand: %#v", got)
	}
}
