package bench

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type PolyglotExercise struct {
	Name     string
	Language string
	Dir      string
	Config   exerciseConfig
}

type exerciseConfig struct {
	Files struct {
		Solution []string `json:"solution"`
		Test     []string `json:"test"`
		Example  []string `json:"example"`
	} `json:"files"`
	Blurb string `json:"blurb"`
}

func LoadPolyglotExercises(root string, language string) ([]PolyglotExercise, error) {
	languages := []string{"python", "go", "javascript", "java", "cpp", "rust"}
	if strings.TrimSpace(language) != "" {
		languages = []string{language}
	}

	var exercises []PolyglotExercise
	for _, lang := range languages {
		practiceDir := filepath.Join(root, lang, "exercises", "practice")
		entries, err := os.ReadDir(practiceDir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			dir := filepath.Join(practiceDir, entry.Name())
			cfg, err := readExerciseConfig(dir)
			if err != nil {
				continue
			}
			exercises = append(exercises, PolyglotExercise{
				Name:     entry.Name(),
				Language: lang,
				Dir:      dir,
				Config:   cfg,
			})
		}
	}
	return exercises, nil
}

func readExerciseConfig(dir string) (exerciseConfig, error) {
	data, err := os.ReadFile(filepath.Join(dir, ".meta", "config.json"))
	if err != nil {
		return exerciseConfig{}, err
	}
	var cfg exerciseConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return exerciseConfig{}, err
	}
	return cfg, nil
}

func (ex PolyglotExercise) ToTask() (Task, error) {
	setupFiles := map[string]string{}
	err := filepath.Walk(ex.Dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(ex.Dir, path)
		if err != nil {
			return err
		}
		if strings.HasPrefix(rel, ".meta") || strings.HasPrefix(rel, ".docs") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		setupFiles[rel] = string(data)
		return nil
	})
	if err != nil {
		return Task{}, err
	}

	testCmd := ex.testCommand()
	prompt := fmt.Sprintf(`Implement the %s exercise "%s".

Workflow:
1. Read the test file(s): %s
2. Read the solution file(s): %s
3. Edit the solution file(s): %s
4. Run the tests: %s
5. Keep fixing and rerunning tests until all tests pass.

Instructions:
%s`,
		ex.Language,
		ex.Name,
		strings.Join(ex.Config.Files.Test, ", "),
		strings.Join(ex.Config.Files.Solution, ", "),
		strings.Join(ex.Config.Files.Solution, ", "),
		testCmd,
		ex.instructions(),
	)

	return Task{
		Name:        ex.Language + "/" + ex.Name,
		Tier:        5,
		Language:    ex.Language,
		Prompt:      prompt,
		SetupFiles:  setupFiles,
		TestCommand: testCmd,
		Verify: VerifySpec{
			Command: testCmd,
		},
	}, nil
}

func (ex PolyglotExercise) instructions() string {
	var parts []string
	for _, rel := range []string{
		filepath.Join(".docs", "instructions.md"),
		filepath.Join(".docs", "instructions.append.md"),
		filepath.Join(".docs", "introduction.md"),
	} {
		if data, err := os.ReadFile(filepath.Join(ex.Dir, rel)); err == nil {
			parts = append(parts, string(data))
		}
	}
	if len(parts) == 0 {
		return ex.Config.Blurb
	}
	return strings.Join(parts, "\n\n")
}

func (ex PolyglotExercise) testCommand() string {
	switch ex.Language {
	case "python":
		if len(ex.Config.Files.Test) > 0 {
			return "python3 -m pytest " + shellQuote(ex.Config.Files.Test[0]) + " -v --tb=short"
		}
		return "python3 -m pytest -v --tb=short"
	case "go":
		return "go test -v ./..."
	case "javascript":
		return "npm install --silent && npx jest --no-cache"
	case "java":
		return "chmod +x ./gradlew 2>/dev/null || true; ./gradlew test"
	case "cpp":
		return "mkdir -p build && cd build && cmake -G 'Unix Makefiles' .. && make && ctest --output-on-failure"
	case "rust":
		return "cargo test"
	default:
		return "echo no test command configured"
	}
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}
