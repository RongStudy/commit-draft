package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	if err := run(); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "AI Commit:", err)
		os.Exit(1)
	}
}

func run() error {
	flags := flag.NewFlagSet("AI Commit", flag.ContinueOnError)
	repo := flags.String("repo", ".", "Git 仓库路径")
	language := flags.String("language", "", "覆盖默认文案语言，例如 zh-CN、zh-TW、en、ja、ko 或 es。更多示例见 README.md")
	configPath := flags.String("config", "", "覆盖可执行文件旁的 config.json")
	printOnly := flags.Bool("print", false, "输出文案到终端")
	flags.Usage = func() {
		fmt.Fprintln(os.Stderr, "用法  ai-commit [--language en] [--config config.json] [--print] [--repo <路径>]")
		flags.PrintDefaults()
	}
	if err := flags.Parse(os.Args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("请使用 --repo 指定仓库路径")
	}
	if *configPath == "" {
		executable, err := os.Executable()
		if err != nil {
			return fmt.Errorf("无法定位可执行文件：%w", err)
		}
		*configPath = filepath.Join(filepath.Dir(executable), "config.json")
	}

	cfg, err := readConfig(*configPath)
	if err != nil {
		return err
	}
	if override := strings.TrimSpace(*language); override != "" {
		cfg.Language = override
	}
	if len(cfg.Language) > 120 || strings.ContainsAny(cfg.Language, "\r\n") {
		return errors.New("请填写单行文案语言，例如 zh-CN 或 English")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	diff, truncated, err := stagedDiff(ctx, *repo, cfg.GitPath)
	if err != nil {
		return err
	}
	if truncated {
		fmt.Fprintln(os.Stderr, "暂存改动较大，此次根据变更统计和部分补丁生成。")
	}
	message, err := generate(ctx, cfg, diff, truncated)
	if err != nil {
		return err
	}
	if *printOnly {
		fmt.Println(message)
		return nil
	}
	if err := copyToClipboard(message); err != nil {
		fmt.Println(message)
		return fmt.Errorf("复制到剪贴板失败，可手动复制上方文案：%w", err)
	}
	fmt.Println("文案已复制到剪贴板。")
	return nil
}
