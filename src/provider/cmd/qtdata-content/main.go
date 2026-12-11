// 内容导入：把本地的配方注册表 JSON 写进持久层（content/recipes）。
//
// 上线一条配方 = 改这份 JSON、跑这个命令，不发版、不重启 provider：
//
//	qtdata-content -file recipes.json
//	qtdata-content -file recipes.json -dry-run           # 只校验不写
//	qtdata-content -file recipes.json -strict-v2         # 按契约 v2 校验完整证据字段
//	qtdata-content                                      # 从持久层导出到 stdout，核对用
//
// 落点由 QTDATA_STORE_DRIVER / QTDATA_STORE_PATH 决定：file 驱动写本地目录，
// oss 驱动写桶（另需 QTDATA_OSS_ENDPOINT / QTDATA_OSS_ACCESS_KEY_ID / QTDATA_OSS_ACCESS_KEY_SECRET）。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/quanttide/qtdata-provider/internal/config"
	"github.com/quanttide/qtdata-provider/internal/content"
	"github.com/quanttide/qtdata-provider/internal/store"
)

func main() {
	file := flag.String("file", "", "配方注册表 JSON 文件；省略则从持久层导出")
	dryRun := flag.Bool("dry-run", false, "只校验不写")
	strictV2 := flag.Bool("strict-v2", false, "按配方契约 v2 校验执行证据、样例数据、数据源条款、版本历史与语义验收项")
	flag.Parse()

	cfg, err := config.Load(os.Getenv("CONFIG_PATH"))
	if err != nil {
		fail("读取配置失败: %v", err)
	}
	st, err := store.New(cfg.Store)
	if err != nil {
		fail("初始化持久层失败: %v", err)
	}
	defer st.Close()

	if *file == "" {
		raw, err := content.Load(st)
		if err != nil {
			fail("导出失败: %v", err)
		}
		os.Stdout.Write(append(raw, '\n'))
		return
	}

	raw, err := os.ReadFile(*file)
	if err != nil {
		fail("读取 %s 失败: %v", *file, err)
	}
	var rows []json.RawMessage
	if err := json.Unmarshal(raw, &rows); err != nil {
		fail("%s 不是 JSON 数组: %v", *file, err)
	}
	slugs, err := content.Slugs(raw)
	if err != nil {
		fail("解析 slug 失败: %v", err)
	}
	seen := make(map[string]bool, len(slugs))
	for _, s := range slugs {
		if s == "" {
			fail("有配方缺 slug，拒绝写入")
		}
		if seen[s] {
			fail("slug 重复: %s，拒绝写入", s)
		}
		seen[s] = true
	}

	if *strictV2 {
		if err := content.ValidateV2(raw); err != nil {
			fail("%v", err)
		}
	}

	fmt.Fprintf(os.Stderr, "驱动 %s，%d 条配方：%v\n", cfg.Store.Driver, len(slugs), slugs)
	if *dryRun {
		fmt.Fprintln(os.Stderr, "dry-run：未写入")
		return
	}

	if err := st.Put(content.Collection, content.RecipesID, raw); err != nil {
		fail("写入失败: %v", err)
	}
	fmt.Fprintf(os.Stderr, "已写入 %s/%s\n", content.Collection, content.RecipesID)
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
