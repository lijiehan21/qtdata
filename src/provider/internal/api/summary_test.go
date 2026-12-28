package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/quanttide/qtdata-provider/internal/model"
)

func createForSummaryTest(t *testing.T, mux *http.ServeMux, path, body string) map[string]any {
	t.Helper()
	req := httptest.NewRequest("POST", path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST %s: expected 201, got %d: %s", path, rec.Code, rec.Body.String())
	}
	var item map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &item); err != nil {
		t.Fatalf("parse POST %s: %v", path, err)
	}
	return item
}

func TestProjectSummary(t *testing.T) {
	s, cleanup := testSetup(t)
	defer cleanup()

	mux := http.NewServeMux()
	RegisterProjectRoutes(mux, s)
	RegisterTaskRoutes(mux, s)

	project := createForSummaryTest(t, mux, "/projects", `{"name":"p1","title":"电商平台用户行为分析"}`)
	id := project["id"].(string)
	other := createForSummaryTest(t, mux, "/projects", `{"name":"p2","title":"别的项目"}`)

	tasks := []string{
		`{"projectId":"` + id + `","title":"数据清理ETL开发","type":"execution","status":"doing"}`,
		`{"projectId":"` + id + `","title":"每周进度同步","type":"execution","status":"doing"}`,
		`{"projectId":"` + id + `","title":"数据探查与质量评估","type":"requirement","status":"done"}`,
		`{"projectId":"` + id + `","title":"验收标准确认","type":"acceptance","status":"todo"}`,
		`{"projectId":"` + other["id"].(string) + `","title":"别的项目任务","type":"execution","status":"doing"}`,
	}
	for _, body := range tasks {
		createForSummaryTest(t, mux, "/tasks", body)
	}

	req := httptest.NewRequest("GET", "/projects/"+id+"/summary", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var got projectSummaryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("parse response: %v", err)
	}
	if got.ProjectID != id {
		t.Errorf("expected project_id=%s, got %s", id, got.ProjectID)
	}
	for _, want := range []string{
		"项目处于执行阶段，数据工程工作正在进行中。",
		"- 需求确认：1/1 项",
		"- 开发执行：0/2 项",
		"- [进行中] 数据清理ETL开发",
		"- 验收交付：0/1 项",
		"**本周变化**",
		"- 进行中：每周进度同步",
	} {
		if !strings.Contains(got.Summary, want) {
			t.Errorf("summary missing %q:\n%s", want, got.Summary)
		}
	}
	if strings.Contains(got.Summary, "别的项目任务") {
		t.Errorf("summary should only include tasks of project %s:\n%s", id, got.Summary)
	}

	req = httptest.NewRequest("GET", "/projects/not-exist/summary", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404 for missing project, got %d", rec.Code)
	}
}

func TestSummarizeProjectWeekCutoff(t *testing.T) {
	now := time.Now().UTC()
	old := now.AddDate(0, 0, -8).Format(time.RFC3339)
	fresh := now.AddDate(0, 0, -1).Format(time.RFC3339)
	tasks := []model.Task{
		{ProjectID: "p1", Title: "上周任务", Type: "requirement", Status: "done", UpdatedAt: old},
		{ProjectID: "p1", Title: "本周任务", Type: "execution", Status: "done", UpdatedAt: fresh},
	}
	summary := summarizeProject(tasks, now)
	if strings.Contains(summary, "上周任务") {
		t.Errorf("8-day-old task should not appear in 本周变化:\n%s", summary)
	}
	if !strings.Contains(summary, "- 已完成：本周任务") {
		t.Errorf("expected recent task in 本周变化:\n%s", summary)
	}
}
