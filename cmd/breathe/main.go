package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/paveezheng/Breathe/internal/config"
	"github.com/paveezheng/Breathe/internal/ui"
)

func main() {
	cfg := config.Default()

	var (
		durationFlag    string
		stepFlag        string
		patternFlag     string
		themeFlag       string
		strictFlag      bool
		startFlag       bool
		bellFlag        bool
		noCountdownFlag bool
	)

	flag.StringVar(&durationFlag, "d", "1.5m", "训练总时长，如 1.5m、90s、3m（默认 1.5m）")
	flag.StringVar(&durationFlag, "duration", "1.5m", "训练总时长，如 1.5m、90s、3m（默认 1.5m）")
	flag.StringVar(&stepFlag, "s", "5s", "每个步骤的统一时长，如 5s、4（默认 5s）")
	flag.StringVar(&stepFlag, "step", "5s", "每个步骤的统一时长，如 5s、4（默认 5s）")
	flag.StringVar(&patternFlag, "pattern", "", "自定义四步时长（吸气,屏息,呼气,屏息），如 4,4,6,2")
	flag.StringVar(&themeFlag, "theme", cfg.ThemeName, "配色主题：ocean（深海青）/ forest（静谧森）/ twilight（暮光樱）")
	flag.BoolVar(&strictFlag, "strict", false, "严格按总时长结束（默认温和完成当前整轮后再结束）")
	flag.BoolVar(&startFlag, "start", false, "跳过开始页，直接进入呼吸训练")
	flag.BoolVar(&bellFlag, "bell", false, "开启换步终端提示音")
	flag.BoolVar(&noCountdownFlag, "no-countdown", false, "跳过开始前的 3 秒准备倒计时")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, `Breathe — 四步方块呼吸训练 CLI (Box Breathing)

视觉引导：想象一个正方形，顺时针每走一条边对应一个步骤
  左侧向上 ↑ 吸气  →  顶部向右 → 屏息  →  右侧向下 ↓ 呼气  →  底部向左 ← 屏息

用法:
  breathe [选项]

示例:
  breathe                     进入开始页（默认 1.5 分钟，每步 5 秒）
  breathe -d 3m -s 4s         设置总时长 3 分钟，每步 4 秒
  breathe -d 2m -s 5s --start 直接开始训练
  breathe --pattern 4,4,6,2   自定义四步节奏

选项:
`)
		flag.PrintDefaults()
	}

	flag.Parse()

	totalDur, err := config.ParseDuration(durationFlag, false)
	if err != nil {
		fmt.Fprintf(os.Stderr, "参数错误 (-d/--duration): %v\n", err)
		os.Exit(2)
	}
	cfg.TotalDuration = totalDur

	if strings.TrimSpace(patternFlag) != "" {
		pat, err := config.ParsePattern(patternFlag)
		if err != nil {
			fmt.Fprintf(os.Stderr, "参数错误 (--pattern): %v\n", err)
			os.Exit(2)
		}
		cfg.CustomPattern = pat
		cfg.UseCustomPattern = true
	} else {
		stepDur, err := config.ParseDuration(stepFlag, true)
		if err != nil {
			fmt.Fprintf(os.Stderr, "参数错误 (-s/--step): %v\n", err)
			os.Exit(2)
		}
		cfg.StepDuration = stepDur
	}

	cfg.ThemeName = themeFlag
	cfg.GracefulFinish = !strictFlag
	cfg.AutoStart = startFlag
	cfg.Bell = bellFlag
	if noCountdownFlag {
		cfg.Countdown = 0 * time.Second
	}

	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "配置无效: %v\n", err)
		os.Exit(2)
	}

	m := ui.NewModel(cfg)
	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "运行失败: %v\n", err)
		os.Exit(1)
	}
}
