package gongfeng

import (
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// TestGoldenSurfaceMatches 以金样钉住 SDK 公共面：Client 下所有服务域的
// 导出方法集（Service.Method 全集）。误加/误删公共方法即红；新增能力跑
// UPDATE 重生成金样并在提交信息里论证。
//
//	GONGFENG_UPDATE_GOLDEN=1 go test -run TestGoldenSurfaceMatches
func TestGoldenSurfaceMatches(t *testing.T) {
	c, err := NewClient("golden-token")
	if err != nil {
		t.Fatalf("NewClient = %v", err)
	}
	clientType := reflect.TypeOf(c).Elem()
	actual := collectSurface(clientType)
	sort.Strings(actual)
	if os.Getenv("GONGFENG_UPDATE_GOLDEN") == "1" {
		payload := strings.Join(actual, "\n") + "\n"
		if err := os.WriteFile("docs/api-surface.txt", []byte(payload), 0o644); err != nil {
			t.Fatalf("write golden: %v", err)
		}
		return
	}
	want, err := os.ReadFile("docs/api-surface.txt")
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	golden := strings.Split(strings.TrimRight(string(want), "\n"), "\n")
	if len(golden) != len(actual) {
		t.Fatalf("surface count = %d, golden has %d; run with GONGFENG_UPDATE_GOLDEN=1 to inspect", len(actual), len(golden))
	}
	for i := range golden {
		if golden[i] != actual[i] {
			t.Errorf("line %d: got %q, golden %q", i+1, actual[i], golden[i])
		}
	}
}

// collectSurface 用反射枚举 Client 的服务域字段与方法集。
func collectSurface(clientType reflect.Type) []string {
	lines := []string{}
	for i := 0; i < clientType.NumField(); i++ {
		f := clientType.Field(i)
		if !strings.HasSuffix(f.Type.String(), "Service") {
			continue
		}
		for m := 0; m < f.Type.NumMethod(); m++ {
			lines = append(lines, f.Name+"."+f.Type.Method(m).Name)
		}
	}
	return lines
}
