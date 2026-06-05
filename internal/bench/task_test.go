package bench

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadTaskFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tasks.json")
	err := os.WriteFile(path, []byte(`{
  "tasks": [
    {
      "name": "hello",
      "tier": 1,
      "language": "python",
      "prompt": "create hello.py",
      "setup_files": {"README.md": "hi"},
      "verify": {"command": "python3 hello.py"}
    }
  ]
}`), 0o644)
	if err != nil {
		t.Fatalf("write task file: %v", err)
	}

	tasks, err := LoadTaskFile(path)
	if err != nil {
		t.Fatalf("load task file: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}
	if tasks[0].SetupFiles["README.md"] != "hi" {
		t.Fatalf("setup file not parsed: %#v", tasks[0].SetupFiles)
	}
}

func TestStandardExtensionsFromDir(t *testing.T) {
	dir := t.TempDir()
	wasm := filepath.Join(dir, "small-model-harness", "dist", "small-model-harness.wasm")
	if err := os.MkdirAll(filepath.Dir(wasm), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(wasm, []byte("wasm"), 0o644); err != nil {
		t.Fatalf("write wasm: %v", err)
	}

	got := StandardExtensionsFromDir(dir)
	if !strings.Contains(got, "small-model-harness="+wasm) {
		t.Fatalf("expected small-model-harness entry, got %q", got)
	}
}

func TestPolyglotExerciseToTask(t *testing.T) {
	root := t.TempDir()
	exDir := filepath.Join(root, "python", "exercises", "practice", "demo")
	if err := os.MkdirAll(filepath.Join(exDir, ".meta"), 0o755); err != nil {
		t.Fatalf("mkdir meta: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(exDir, ".docs"), 0o755); err != nil {
		t.Fatalf("mkdir docs: %v", err)
	}
	if err := os.WriteFile(filepath.Join(exDir, ".meta", "config.json"), []byte(`{
  "files": {
    "solution": ["demo.py"],
    "test": ["demo_test.py"],
    "example": [".meta/example.py"]
  },
  "blurb": "demo blurb"
}`), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	_ = os.WriteFile(filepath.Join(exDir, ".docs", "instructions.md"), []byte("do the demo"), 0o644)
	_ = os.WriteFile(filepath.Join(exDir, "demo.py"), []byte("pass\n"), 0o644)
	_ = os.WriteFile(filepath.Join(exDir, "demo_test.py"), []byte("def test_demo(): pass\n"), 0o644)
	_ = os.WriteFile(filepath.Join(exDir, ".meta", "example.py"), []byte("solution\n"), 0o644)

	exercises, err := LoadPolyglotExercises(root, "python")
	if err != nil {
		t.Fatalf("load polyglot: %v", err)
	}
	if len(exercises) != 1 {
		t.Fatalf("expected 1 exercise, got %d", len(exercises))
	}

	task, err := exercises[0].ToTask()
	if err != nil {
		t.Fatalf("to task: %v", err)
	}
	if task.Name != "python/demo" {
		t.Fatalf("unexpected task name %q", task.Name)
	}
	if _, ok := task.SetupFiles[".meta/example.py"]; ok {
		t.Fatalf("example solution should not be copied")
	}
	if _, ok := task.SetupFiles["demo.py"]; !ok {
		t.Fatalf("solution stub should be copied")
	}
	if !strings.Contains(task.Prompt, "do the demo") {
		t.Fatalf("instructions missing from prompt: %s", task.Prompt)
	}
}
