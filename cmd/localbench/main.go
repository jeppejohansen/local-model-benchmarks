package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jeppejohansen/local-model-benchmarks/internal/bench"
)

func main() {
	var suitePath string
	var polyglotRoot string
	var polyglotLanguage string
	var taskFilter string
	var reasonaitBin string
	var model string
	var ollamaHost string
	var timeout time.Duration
	var runsDir string
	var extensions string
	var extensionsDir string
	var dockerVerify bool
	var dockerImage string

	flag.StringVar(&suitePath, "suite", "", "JSON task suite path")
	flag.StringVar(&polyglotRoot, "polyglot-root", "", "polyglot corpus root")
	flag.StringVar(&polyglotLanguage, "polyglot-language", "", "polyglot language filter")
	flag.StringVar(&taskFilter, "task", "", "task name filter")
	flag.StringVar(&reasonaitBin, "reasonait", os.Getenv("REASONAIT_BIN"), "path to reasonait binary")
	flag.StringVar(&model, "model", envDefault("BENCH_MODEL", "qwen2.5:0.5b"), "Ollama model")
	flag.StringVar(&ollamaHost, "ollama-host", envDefault("OLLAMA_HOST", "http://localhost:11434"), "Ollama host")
	flag.DurationVar(&timeout, "timeout", 10*time.Minute, "timeout per task")
	flag.StringVar(&runsDir, "runs-dir", "runs", "run output directory")
	flag.StringVar(&extensions, "extensions", os.Getenv("REASONAIT_EXTENSIONS"), "REASONAIT_EXTENSIONS entries")
	flag.StringVar(&extensionsDir, "extensions-dir", os.Getenv("REASONAIT_EXTENSIONS_DIR"), "Reasonait extensions directory")
	flag.BoolVar(&dockerVerify, "docker", false, "run verification commands in Docker")
	flag.StringVar(&dockerImage, "docker-image", "local-model-benchmarks/polyglot:latest", "Docker verifier image")
	flag.Parse()

	tasks, err := loadTasks(suitePath, polyglotRoot, polyglotLanguage)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	tasks = filterTasks(tasks, taskFilter)
	if len(tasks) == 0 {
		fmt.Fprintln(os.Stderr, "no tasks selected")
		os.Exit(1)
	}

	runner := bench.NewRunner(bench.RunnerConfig{
		ReasonaitBin: reasonaitBin,
		Model:        model,
		OllamaHost:   ollamaHost,
		RunsDir:      runsDir,
		Timeout:      timeout,
		Extensions:   bench.MergeExtensionEnv(extensions, extensionsDir),
		DockerVerify: dockerVerify,
		DockerImage:  dockerImage,
	})
	results, err := runner.Run(context.Background(), tasks)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	passed, failed := bench.Summary(results)
	for _, result := range results {
		status := "FAIL"
		if result.Passed {
			status = "PASS"
		}
		fmt.Printf("%s %-32s %s\n", status, result.Task, result.WorkDir)
		if result.ReasonaitError != "" {
			fmt.Printf("  reasonait: %s\n", result.ReasonaitError)
		}
		if result.VerifyError != "" {
			fmt.Printf("  verify: %s\n", result.VerifyError)
		}
	}
	fmt.Printf("\n%d passed, %d failed\n", passed, failed)
	if failed > 0 {
		os.Exit(1)
	}
}

func loadTasks(suitePath string, polyglotRoot string, polyglotLanguage string) ([]bench.Task, error) {
	if strings.TrimSpace(polyglotRoot) != "" {
		exercises, err := bench.LoadPolyglotExercises(polyglotRoot, polyglotLanguage)
		if err != nil {
			return nil, err
		}
		var tasks []bench.Task
		for _, ex := range exercises {
			task, err := ex.ToTask()
			if err != nil {
				return nil, err
			}
			tasks = append(tasks, task)
		}
		return tasks, nil
	}
	if strings.TrimSpace(suitePath) == "" {
		suitePath = "suites/smoke/tasks.json"
	}
	return bench.LoadTaskFile(suitePath)
}

func filterTasks(tasks []bench.Task, filter string) []bench.Task {
	filter = strings.TrimSpace(filter)
	if filter == "" {
		return tasks
	}
	var out []bench.Task
	for _, task := range tasks {
		if task.Name == filter || strings.Contains(task.Name, filter) {
			out = append(out, task)
		}
	}
	return out
}

func envDefault(name string, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}
