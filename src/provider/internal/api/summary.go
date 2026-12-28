package api

import (
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/quanttide/qtdata-provider/internal/model"
	"github.com/quanttide/qtdata-provider/internal/store"
)

// 项目进度摘要的只读聚合：阶段模板 + 任务状态分组 + 近 7 天状态变化。
// 所有内容均来自已有 Project / Task 记录，不改变任何数据。

var stageDesc = map[string]string{
	"agreement":  "项目处于商务约定阶段，正在确认合同与交付标准。",
	"execution":  "项目处于执行阶段，数据工程工作正在进行中。",
	"acceptance": "项目处于验收阶段，交付物正在接受客户验证。",
}

var statusLabel = map[string]string{
	"todo":    "待开始",
	"doing":   "进行中",
	"done":    "已完成",
	"blocked": "已阻塞",
}

var typeLabel = map[string]string{
	"requirement": "需求确认",
	"agreement":   "商务约定",
	"execution":   "开发执行",
	"acceptance":  "验收交付",
}

var typeOrder = []string{"requirement", "agreement", "execution", "acceptance"}

type projectSummaryResponse struct {
	ProjectID string `json:"project_id"`
	Summary   string `json:"summary"`
}

func projectSummary(w http.ResponseWriter, r *http.Request, st store.Store) {
	id := r.PathValue("id")
	if _, err := st.Get("qtdata/projects", id); err != nil {
		WriteError(w, "NOT_FOUND", "qtdata/projects not found", http.StatusNotFound)
		return
	}
	data, err := st.List("qtdata/tasks")
	if err != nil {
		WriteError(w, "INTERNAL_ERROR", "failed to list qtdata/tasks", http.StatusInternalServerError)
		return
	}
	var all []model.Task
	if err := json.Unmarshal(data, &all); err != nil {
		WriteError(w, "INTERNAL_ERROR", "failed to parse qtdata/tasks", http.StatusInternalServerError)
		return
	}

	tasks := make([]model.Task, 0, len(all))
	for _, t := range all {
		if t.ProjectID == id {
			tasks = append(tasks, t)
		}
	}

	WriteJSON(w, projectSummaryResponse{
		ProjectID: id,
		Summary:   summarizeProject(tasks, time.Now().UTC()),
	}, http.StatusOK)
}

func summarizeProject(tasks []model.Task, now time.Time) string {
	stage := inferStage(tasks)
	parts := []string{stageDesc[stage], currentStatus(tasks)}

	weekAgo := now.AddDate(0, 0, -7)
	changed := make([]model.Task, 0)
	for _, t := range tasks {
		if ts, err := parseTimestamp(t.UpdatedAt); err == nil && !ts.Before(weekAgo) {
			changed = append(changed, t)
		}
	}
	if len(changed) > 0 {
		var b strings.Builder
		b.WriteString("**本周变化**：\n")
		for _, t := range changed {
			b.WriteString("- ")
			b.WriteString(statusLabelOf(t.Status))
			b.WriteString("：")
			b.WriteString(t.Title)
			b.WriteString("\n")
		}
		parts = append(parts, strings.TrimRight(b.String(), "\n"))
	}

	return strings.Join(parts, "\n\n")
}

func inferStage(tasks []model.Task) string {
	for _, t := range tasks {
		if t.Type == "execution" && t.Status == "doing" {
			return "execution"
		}
	}
	for _, t := range tasks {
		if t.Type == "acceptance" && t.Status != "todo" {
			return "acceptance"
		}
	}
	return "agreement"
}

func currentStatus(tasks []model.Task) string {
	groups := make(map[string][]model.Task)
	others := make([]string, 0)
	for _, t := range tasks {
		if _, ok := typeLabel[t.Type]; !ok && !containsString(others, t.Type) {
			others = append(others, t.Type)
		}
		groups[t.Type] = append(groups[t.Type], t)
	}
	sort.Strings(others)
	order := append(append([]string{}, typeOrder...), others...)

	lines := make([]string, 0)
	for _, ttype := range order {
		items := groups[ttype]
		if len(items) == 0 {
			continue
		}
		done := 0
		for _, t := range items {
			if t.Status == "done" {
				done++
			}
		}
		label := ttype
		if v, ok := typeLabel[ttype]; ok {
			label = v
		}
		lines = append(lines, "- "+label+"："+strconv.Itoa(done)+"/"+strconv.Itoa(len(items))+" 项")
		for _, t := range items {
			if t.Status == "doing" || t.Status == "blocked" {
				lines = append(lines, "  - ["+statusLabelOf(t.Status)+"] "+t.Title)
			}
		}
	}
	return strings.Join(lines, "\n")
}

func statusLabelOf(status string) string {
	if label, ok := statusLabel[status]; ok {
		return label
	}
	return status
}

func parseTimestamp(s string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t, nil
	}
	return time.Parse(time.RFC3339, s)
}

func containsString(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
