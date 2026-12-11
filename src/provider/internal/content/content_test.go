package content

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/quanttide/qtdata-provider/internal/store"
)

// 测试用假数据：字段形状照契约，值一律是编的，不拿线上配方当夹具。
const sample = `[{"slug":"demo-a","name":"示例配方 A"},{"slug":"demo-b","name":"示例配方 B"}]`

func newStore(t *testing.T) store.Store {
	t.Helper()
	st, err := store.New(store.Config{Driver: "file", Path: t.TempDir()})
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestPayload(t *testing.T) {
	var payload struct {
		Version int               `json:"version"`
		Recipes []json.RawMessage `json:"recipes"`
	}
	if err := json.Unmarshal(Payload([]byte(sample)), &payload); err != nil {
		t.Fatalf("Payload 不是合法 JSON: %v", err)
	}
	if payload.Version != ContentVersion {
		t.Errorf("version = %d, want %d", payload.Version, ContentVersion)
	}
	if len(payload.Recipes) != 2 {
		t.Fatalf("recipes = %d 条, want 2", len(payload.Recipes))
	}
}

func TestSlugs(t *testing.T) {
	slugs, err := Slugs([]byte(sample))
	if err != nil {
		t.Fatalf("Slugs: %v", err)
	}
	if len(slugs) != 2 || slugs[0] != "demo-a" || slugs[1] != "demo-b" {
		t.Fatalf("slugs = %v", slugs)
	}
}

// 内容不在持久层里是故障，不能当「零条配方」糊过去。
func TestLoadMissingIsError(t *testing.T) {
	if _, err := Load(newStore(t)); err == nil {
		t.Fatal("持久层没有内容时 Load 应报错")
	}
}

func TestLoadFromStore(t *testing.T) {
	st := newStore(t)
	if err := st.Put(Collection, RecipesID, []byte(sample)); err != nil {
		t.Fatalf("Put: %v", err)
	}
	raw, err := Load(st)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	slugs, err := Slugs(raw)
	if err != nil || len(slugs) != 2 {
		t.Fatalf("slugs = %v, err = %v", slugs, err)
	}
}

// 契约 v2 的夹具：所有值均为编造数据，不对应线上配方。
const v2Sample = `[{
  "slug": "demo-panel-profile",
  "name": "示例配方",
  "belongsTo": "demo 示例分组",
  "summary": "示例摘要",
  "status": "live",
  "steps": ["步骤一"],
  "execution": {"snapshot":"snap-demo","image":"example/runner:1","command":"run demo","log":"示例执行记录"},
  "sample": {"rows":1,"columns":["variable","year"],"preview":[{"variable":"demo_var","year":2000}]},
  "sourceTerms": {"source":"示例数据源","terms":"示例条款","note":"仅整理元数据"},
  "versionHistory": [{"version":"示例版本","date":"2026-01-01","note":"示例记录"}],
  "acceptance": [
    {"id":"demo-rows","kind":"structural","standard":"示例结构标准","check":"示例判法","evidence":"示例证据"},
    {"id":"demo-values","kind":"semantic","standard":"示例语义标准","check":"示例判法","evidence":"示例证据"}
  ]
}]`

func TestValidateV2AcceptsCompleteRecipe(t *testing.T) {
	if err := ValidateV2([]byte(v2Sample)); err != nil {
		t.Fatalf("ValidateV2: %v", err)
	}
}

func TestValidateV2RejectsMissingEvidence(t *testing.T) {
	missing := strings.Replace(v2Sample, `"snapshot":"snap-demo",`, "", 1)
	err := ValidateV2([]byte(missing))
	if err == nil || !strings.Contains(err.Error(), "execution.snapshot") {
		t.Fatalf("缺执行快照应报错并指名字段，err = %v", err)
	}
}

func TestValidateV2RequiresSemanticCriterion(t *testing.T) {
	noSemantic := strings.Replace(v2Sample, `"kind":"semantic"`, `"kind":"structural"`, 1)
	err := ValidateV2([]byte(noSemantic))
	if err == nil || !strings.Contains(err.Error(), "kind=semantic") {
		t.Fatalf("缺语义验收项应报错，err = %v", err)
	}
}

func TestValidateV2RejectsLegacyShape(t *testing.T) {
	if err := ValidateV2([]byte(sample)); err == nil {
		t.Fatal("v1 配方不带 v2 字段时 strict 校验应拒绝")
	}
}
