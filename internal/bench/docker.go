package bench

import (
	"context"
	"os/exec"
	"path/filepath"
)

func RunVerifyCommand(ctx context.Context, workDir string, command string, docker bool, image string) ([]byte, error) {
	if !docker {
		cmd := exec.CommandContext(ctx, "/bin/sh", "-lc", command)
		cmd.Dir = workDir
		return cmd.CombinedOutput()
	}

	abs, err := filepath.Abs(workDir)
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx,
		"docker", "run", "--rm",
		"-v", abs+":/work",
		"-w", "/work",
		image,
		"/bin/sh", "-lc", command,
	)
	return cmd.CombinedOutput()
}
