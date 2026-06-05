package bench

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type RunnerConfig struct {
	ReasonaitBin string
	Model        string
	OllamaHost   string
	RunsDir      string
	Timeout      time.Duration
	Extensions   string
	DockerVerify bool
	DockerImage  string
}

type Runner struct {
	cfg   RunnerConfig
	runID string
}

func NewRunner(cfg RunnerConfig) *Runner {
	if cfg.Model == "" {
		cfg.Model = "qwen2.5:0.5b"
	}
	if cfg.OllamaHost == "" {
		cfg.OllamaHost = "http://localhost:11434"
	}
	if cfg.RunsDir == "" {
		cfg.RunsDir = "runs"
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 10 * time.Minute
	}
	if cfg.DockerImage == "" {
		cfg.DockerImage = "local-model-benchmarks/polyglot:latest"
	}
	return &Runner{
		cfg:   cfg,
		runID: time.Now().Format("20060102-150405"),
	}
}

func (r *Runner) Run(ctx context.Context, tasks []Task) ([]Result, error) {
	if strings.TrimSpace(r.cfg.ReasonaitBin) == "" {
		return nil, fmt.Errorf("REASONAIT_BIN or -reasonait is required")
	}
	var results []Result
	for _, task := range tasks {
		result := r.RunTask(ctx, task)
		results = append(results, result)
	}
	return results, nil
}

func (r *Runner) RunTask(parent context.Context, task Task) Result {
	start := time.Now()
	result := Result{
		Task:     task.Name,
		Tier:     task.Tier,
		Language: task.Language,
	}

	workDir, err := r.prepareWorkDir(task)
	result.WorkDir = workDir
	if err != nil {
		result.ReasonaitError = err.Error()
		result.Duration = time.Since(start)
		return result
	}

	ctx, cancel := context.WithTimeout(parent, r.cfg.Timeout)
	defer cancel()

	reasonaitOut, err := r.runReasonait(ctx, workDir, task.Prompt)
	_ = os.WriteFile(filepath.Join(workDir, "reasonait.out"), reasonaitOut, 0o644)
	if err != nil {
		result.ReasonaitError = err.Error()
		result.Duration = time.Since(start)
		return result
	}
	result.ReasonaitOK = true

	if strings.TrimSpace(task.Verify.Command) == "" {
		result.VerifyOK = true
		result.Passed = true
		result.Duration = time.Since(start)
		_ = writeResult(workDir, result)
		return result
	}

	verifyTimeout := r.cfg.Timeout
	if task.Verify.TimeoutSeconds > 0 {
		verifyTimeout = time.Duration(task.Verify.TimeoutSeconds) * time.Second
	}
	verifyCtx, verifyCancel := context.WithTimeout(parent, verifyTimeout)
	defer verifyCancel()
	verifyOut, err := RunVerifyCommand(verifyCtx, workDir, task.Verify.Command, r.cfg.DockerVerify, r.cfg.DockerImage)
	_ = os.WriteFile(filepath.Join(workDir, "verify.out"), verifyOut, 0o644)
	if err != nil {
		result.VerifyError = err.Error()
		result.Duration = time.Since(start)
		_ = writeResult(workDir, result)
		return result
	}
	result.VerifyOK = true
	result.Passed = true
	result.Duration = time.Since(start)
	_ = writeResult(workDir, result)
	return result
}

func (r *Runner) prepareWorkDir(task Task) (string, error) {
	workDir := filepath.Join(r.cfg.RunsDir, r.runID, safeName(task.Name), "work")
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		return "", err
	}
	for path, content := range task.SetupFiles {
		clean := filepath.Clean(path)
		if clean == "." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) || filepath.IsAbs(clean) {
			return "", fmt.Errorf("invalid setup file path %q", path)
		}
		full := filepath.Join(workDir, clean)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			return "", err
		}
	}
	return workDir, writeReasonaitConfig(workDir, r.cfg.Model, r.cfg.OllamaHost)
}

func (r *Runner) runReasonait(ctx context.Context, workDir string, prompt string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, r.cfg.ReasonaitBin, prompt)
	cmd.Dir = workDir
	cmd.Env = os.Environ()
	if strings.TrimSpace(r.cfg.Extensions) != "" {
		cmd.Env = append(cmd.Env, "REASONAIT_EXTENSIONS="+r.cfg.Extensions)
	}
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	return out.Bytes(), err
}

func writeReasonaitConfig(workDir string, model string, host string) error {
	content := fmt.Sprintf(`[provider]
name = "ollama"
model = "bench"

[providers.ollama]
host = %q

[models.bench]
provider = "ollama"
display_name = "Bench"
model = %q
max_tokens = 8192
`, host, model)
	return os.WriteFile(filepath.Join(workDir, "reasonait.toml"), []byte(content), 0o644)
}

func writeResult(workDir string, result Result) error {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(workDir, "result.json"), append(data, '\n'), 0o644)
}

func safeName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.ReplaceAll(name, "/", "-")
	name = strings.ReplaceAll(name, string(filepath.Separator), "-")
	if name == "" {
		return "task"
	}
	return name
}
