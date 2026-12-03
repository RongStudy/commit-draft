package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	if err := run(os.Args[1:], os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "AI Commit:", err)
		os.Exit(1)
	}
}

func run(args []string, stderr io.Writer) error {
	flags := flag.NewFlagSet("AI Commit", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {}
	repo := flags.String("repo", ".", "")
	language := flags.String("language", "", "")
	configPath := flags.String("config", "", "")
	printOnly := flags.Bool("print", false, "")
	help := flags.Bool("help", false, "")
	flags.BoolVar(help, "h", false, "")
	flagErr := flags.Parse(args)

	var cfg config
	var configErr error
	override := strings.TrimSpace(*language)
	if *configPath == "" {
		executable, err := os.Executable()
		if err != nil {
			configErr = fmt.Errorf(localeFor(override).text(msgExecutable), err)
		} else {
			*configPath = filepath.Join(filepath.Dir(executable), "config.json")
		}
	}
	if configErr == nil {
		cfg, configErr = readConfig(*configPath, override)
	}
	l := localeFor(cfg.Language)
	if override != "" {
		l = localeFor(override)
	}

	if flagErr != nil || *help {
		printUsage(stderr, l)
		if flagErr != nil {
			return fmt.Errorf(l.text(msgInvalidFlags), flagErr)
		}
		return nil
	}
	if flags.NArg() != 0 {
		return errors.New(l.text(msgRepoArgument))
	}
	if configErr != nil {
		return configErr
	}
	if len(cfg.Language) > 120 || strings.ContainsAny(cfg.Language, "\r\n") {
		return errors.New(l.text(msgInvalidLanguage))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	diff, truncated, err := stagedDiff(ctx, *repo, cfg.GitPath, l)
	if err != nil {
		return err
	}
	if truncated {
		_, _ = fmt.Fprintln(stderr, l.text(msgTruncatedDiff))
	}
	message, err := generate(ctx, cfg, diff, truncated)
	if err != nil {
		return err
	}
	return deliverMessage(os.Stdout, message, *printOnly, copyToClipboard, l)
}

func printUsage(output io.Writer, l locale) {
	_, _ = fmt.Fprintf(output, "%s: ai-commit [--language LANG] [--config FILE] [--print] [--repo PATH]\n", l.text(msgUsage))
	for _, option := range []struct {
		flag string
		help messageText
	}{
		{"--repo PATH", msgRepoFlag},
		{"--language LANG", msgLanguageFlag},
		{"--config FILE", msgConfigFlag},
		{"--print", msgPrintFlag},
		{"-h, --help", msgHelpFlag},
	} {
		_, _ = fmt.Fprintf(output, "  %-18s %s\n", option.flag, l.text(option.help))
	}
}

func deliverMessage(output io.Writer, message string, printOnly bool, copyMessage func(string) error, l locale) error {
	if printOnly {
		_, err := fmt.Fprintln(output, message)
		return err
	}
	if err := copyMessage(message); err != nil {
		if _, writeErr := fmt.Fprintln(output, message); writeErr != nil {
			return errors.Join(fmt.Errorf(l.text(msgClipboardFailed), err), fmt.Errorf(l.text(msgOutputFailed), writeErr))
		}
		return fmt.Errorf(l.text(msgClipboardFallback), err)
	}
	_, err := fmt.Fprintln(output, l.text(msgClipboardSuccess))
	return err
}
