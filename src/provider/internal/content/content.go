// Package content 承载对外下发的内容数据（配方注册表）。
//
// 内容不是代码，不进二进制：数据放持久层，键为 content/recipes，
// 由 GET /content 按请求读出并装配成载荷。开发用 file 驱动，生产用 oss 驱动，
// 同一套代码；上线一条配方 = 换持久层里的那份数据，不发版、不重启。
//
// 历史原因：此包曾用 go:embed 把 recipes.json 打进二进制，改一条配方要发一版 provider，
// 与「内容归数据、代码归代码」相反，2026-12-10 起废弃。
package content

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/quanttide/qtdata-provider/internal/store"
)

// 内容在持久层里的位置：集合 content，记录 recipes。
const (
	Collection = "content"
	RecipesID  = "recipes"
)

// ContentVersion 内容载荷契约版本。
// Lite 按它判断自己能否渲染：版本不认识时页面给提示，不猜字段。
const ContentVersion = 1

// Load 从持久层读取配方注册表原文（JSON 数组）。
// 读不到就报错，不拿空数组兜底——内容缺失是故障，不是「零条配方」。
func Load(st store.Store) ([]byte, error) {
	raw, err := st.Get(Collection, RecipesID)
	if err != nil {
		return nil, fmt.Errorf("content: 配方注册表读取失败: %w", err)
	}
	var rows []json.RawMessage
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, fmt.Errorf("content: 配方注册表不是 JSON 数组: %w", err)
	}
	return raw, nil
}

// Payload 把配方注册表原文装配成下发载荷：{"version":1,"recipes":[...]}。
func Payload(recipes []byte) []byte {
	body := make([]byte, 0, len(recipes)+32)
	body = append(body, `{"version":`...)
	body = append(body, strconv.Itoa(ContentVersion)...)
	body = append(body, `,"recipes":`...)
	body = append(body, recipes...)
	body = append(body, '}')
	return body
}

// Slugs 从配方注册表原文取出全部 slug，按出现顺序。
func Slugs(recipes []byte) ([]string, error) {
	var rows []struct {
		Slug string `json:"slug"`
	}
	if err := json.Unmarshal(recipes, &rows); err != nil {
		return nil, fmt.Errorf("content: 配方注册表不是 JSON 数组: %w", err)
	}
	slugs := make([]string, 0, len(rows))
	for _, r := range rows {
		slugs = append(slugs, r.Slug)
	}
	return slugs, nil
}

// 契约 v2 的字段形状。只用于校验，不参与下发；载荷版本保持 1，旧配方继续可读。
type v2Recipe struct {
	Slug      string `json:"slug"`
	Execution *struct {
		Snapshot string `json:"snapshot"`
		Image    string `json:"image"`
		Command  string `json:"command"`
		Log      string `json:"log"`
	} `json:"execution"`
	Sample *struct {
		Rows    *int              `json:"rows"`
		Columns []string          `json:"columns"`
		Preview *[]map[string]any `json:"preview"`
	} `json:"sample"`
	SourceTerms *struct {
		Source string `json:"source"`
		Terms  string `json:"terms"`
		Note   string `json:"note"`
	} `json:"sourceTerms"`
	VersionHistory []struct {
		Version string `json:"version"`
		Date    string `json:"date"`
		Note    string `json:"note"`
	} `json:"versionHistory"`
	Acceptance []struct {
		ID       string `json:"id"`
		Kind     string `json:"kind"`
		Standard string `json:"standard"`
		Check    string `json:"check"`
		Evidence string `json:"evidence"`
	} `json:"acceptance"`
}

var v2Date = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

func filled(s string) bool { return strings.TrimSpace(s) != "" }

// ValidateV2 按配方契约 v2 校验注册表：执行证据、样例数据、数据源条款、
// 版本历史齐全，且至少有一条语义验收项。只在新配方导入时显式启用。
func ValidateV2(recipes []byte) error {
	var rows []v2Recipe
	if err := json.Unmarshal(recipes, &rows); err != nil {
		return fmt.Errorf("content: 配方注册表不是 JSON 数组: %w", err)
	}
	problems := make([]string, 0)
	for _, r := range rows {
		slug := r.Slug
		if slug == "" {
			slug = "<缺 slug>"
		}
		bad := func(field string) {
			problems = append(problems, fmt.Sprintf("%s: 缺 %s", slug, field))
		}

		if r.Execution == nil {
			bad("execution")
		} else {
			if !filled(r.Execution.Snapshot) {
				bad("execution.snapshot")
			}
			if !filled(r.Execution.Image) {
				bad("execution.image")
			}
			if !filled(r.Execution.Command) {
				bad("execution.command")
			}
			if !filled(r.Execution.Log) {
				bad("execution.log")
			}
		}

		if r.Sample == nil {
			bad("sample")
		} else {
			if r.Sample.Rows == nil || *r.Sample.Rows < 0 {
				bad("sample.rows")
			}
			if len(r.Sample.Columns) == 0 {
				bad("sample.columns")
			}
			for _, c := range r.Sample.Columns {
				if !filled(c) {
					bad("sample.columns（空列名）")
					break
				}
			}
			if r.Sample.Preview == nil {
				bad("sample.preview")
			}
		}

		if r.SourceTerms == nil {
			bad("sourceTerms")
		} else {
			if !filled(r.SourceTerms.Source) {
				bad("sourceTerms.source")
			}
			if !filled(r.SourceTerms.Terms) {
				bad("sourceTerms.terms")
			}
			if !filled(r.SourceTerms.Note) {
				bad("sourceTerms.note")
			}
		}

		if len(r.VersionHistory) == 0 {
			bad("versionHistory")
		}
		for _, v := range r.VersionHistory {
			if !filled(v.Version) {
				bad("versionHistory.version")
			}
			if !v2Date.MatchString(v.Date) {
				bad("versionHistory.date")
			}
			if !filled(v.Note) {
				bad("versionHistory.note")
			}
		}

		if len(r.Acceptance) == 0 {
			bad("acceptance")
		}
		semantic := false
		for _, a := range r.Acceptance {
			if a.Kind == "semantic" {
				semantic = true
			}
			if !filled(a.ID) {
				bad("acceptance.id")
			}
			if !filled(a.Standard) {
				bad("acceptance.standard")
			}
			if !filled(a.Check) {
				bad("acceptance.check")
			}
			if !filled(a.Evidence) {
				bad("acceptance.evidence")
			}
		}
		if !semantic {
			bad("acceptance（至少一条 kind=semantic）")
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("content: 配方契约 v2 校验失败：%s", strings.Join(problems, "；"))
	}
	return nil
}
