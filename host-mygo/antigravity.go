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

const antigravityGeminiIcon = "agy-g"
const antigravityGeminiSource = "Antigravity · Gemini"

func fetchAntigravity(ctx context.Context) (Provider, error) {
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
		return failedProvider(), errors.New("未找到 Antigravity CLI，请安装 agy 1.5.22 或更新版本")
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
			return failedProvider(), fmt.Errorf("Antigravity 额度查询: %w", ctx.Err())
		}
		return failedProvider(), fmt.Errorf("agy usage --json 执行失败，请检查 Antigravity CLI 版本和登录状态: %w", err)
	}
	return parseAntigravityUsage(raw)
}

func parseAntigravityUsage(raw []byte) (Provider, error) {
	var response struct {
		Status  string `json:"status"`
		Command struct {
			Data struct {
				Groups []struct {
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
		return failedProvider(), errors.New("无法解析 Antigravity 额度 JSON")
	}
	if response.Status != "SUCCESS" {
		return failedProvider(), errors.New("Antigravity CLI 未返回额度，请检查登录状态")
	}

	result := failedProvider()
	for _, group := range response.Command.Data.Groups {
		for _, bucket := range group.Buckets {
			fraction := bucket.Fraction
			if !strings.HasPrefix(bucket.ID, "gemini-") || fraction == nil || *fraction < 0 || *fraction > 1 {
				continue
			}
			left := int(math.Round(*fraction * 100))
			switch bucket.Window {
			case "5h":
				result.H5 = Window{Left: left, Reset: fmtReset(bucket.Reset, "h5")}
			case "weekly":
				result.Wk = Window{Left: left, Reset: fmtReset(bucket.Reset, "wk")}
			default:
				continue
			}
			result.OK = true
		}
	}
	if !result.OK {
		return result, errors.New("Antigravity CLI 未返回 Gemini 的 5 小时或周额度百分比")
	}
	return result, nil
}
