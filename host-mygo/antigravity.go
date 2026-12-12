package main

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type antigravityGroup struct {
	Name  string
	Icon  string
	Quota Provider
}

func fetchAntigravity(ctx context.Context) ([]antigravityGroup, error) {
	home, _ := os.UserHomeDir()
	path, err := exec.LookPath("agy")
	if err != nil && home != "" {
		name := "agy"
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		path, err = exec.LookPath(filepath.Join(home, ".gemini", "bin", name))
	}
	if err != nil {
		return nil, errors.New("未找到 Antigravity CLI，请安装 agy 1.5.22 或更新版本")
	}

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "usage", "--json")
	cmd.Dir = home
	cmd.WaitDelay = time.Second
	hideAntigravityConsole(cmd)
	raw, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("Antigravity 额度查询: %w", ctx.Err())
		}
		return nil, fmt.Errorf("agy usage --json 执行失败，请检查 Antigravity CLI 版本和登录状态: %w", err)
	}
	return parseAntigravityUsage(raw)
}

func parseAntigravityUsage(raw []byte) ([]antigravityGroup, error) {
	var response struct {
		Status  string `json:"status"`
		Command struct {
			Data struct {
				Groups []struct {
					Name    string `json:"name"`
					Buckets []struct {
						ID       string   `json:"id"`
						Window   string   `json:"window"`
						Fraction *float64 `json:"remaining_fraction"`
						Reset    string   `json:"reset_time"`
					} `json:"buckets"`
				} `json:"groups"`
			} `json:"data"`
		} `json:"command"`
	}
	if err := json.Unmarshal(raw, &response); err != nil {
		return nil, errors.New("无法解析 Antigravity 额度 JSON")
	}
	if response.Status != "SUCCESS" {
		return nil, errors.New("Antigravity CLI 未返回额度，请检查登录状态")
	}

	var groups []antigravityGroup
	for _, group := range response.Command.Data.Groups {
		result := antigravityGroup{Name: group.Name, Icon: "agy", Quota: failedProvider()}
		for _, bucket := range group.Buckets {
			fraction := bucket.Fraction
			if fraction == nil || *fraction < 0 || *fraction > 1 {
				continue
			}
			left := int(math.Round(*fraction * 100))
			switch bucket.Window {
			case "5h":
				result.Quota.H5 = Window{Left: left, Reset: fmtReset(bucket.Reset, "h5")}
			case "weekly":
				result.Quota.Wk = Window{Left: left, Reset: fmtReset(bucket.Reset, "wk")}
			default:
				continue
			}
			switch {
			case strings.HasPrefix(bucket.ID, "gemini-"):
				result.Icon = "agy-g"
			case strings.HasPrefix(bucket.ID, "3p-"):
				result.Icon = "agy-c"
			}
			result.Quota.OK = true
		}
		if result.Quota.OK {
			groups = append(groups, result)
		}
	}
	if len(groups) == 0 {
		return nil, errors.New("Antigravity CLI 未返回 5 小时或周额度百分比")
	}
	return groups, nil
}

func (g antigravityGroup) displayName() string {
	switch g.Icon {
	case "agy-g":
		return "Antigravity · Gemini"
	case "agy-c":
		return "Antigravity · Claude/GPT"
	}
	if g.Name == "" {
		return "Antigravity"
	}
	return "Antigravity · " + g.Name
}
