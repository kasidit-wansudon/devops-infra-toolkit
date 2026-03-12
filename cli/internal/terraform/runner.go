package terraform

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Runner wraps Terraform CLI operations.
type Runner struct {
	WorkDir     string
	VarFile     string
	AutoApprove bool
}

// NewRunner creates a new Terraform runner for the given working directory.
func NewRunner(workDir string) *Runner {
	return &Runner{
		WorkDir: workDir,
	}
}

// buildCmd constructs an exec.Cmd for the terraform binary.
func (r *Runner) buildCmd(args ...string) *exec.Cmd {
	cmd := exec.Command("terraform", args...)
	if r.WorkDir != "" {
		cmd.Dir = r.WorkDir
	}
	return cmd
}

// run executes a terraform command and returns stdout.
func (r *Runner) run(args ...string) (string, error) {
	cmd := r.buildCmd(args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("terraform %s failed: %w\nstderr: %s", strings.Join(args, " "), err, stderr.String())
	}
	return strings.TrimSpace(stdout.String()), nil
}

// Init runs terraform init in the configured working directory.
func (r *Runner) Init() (string, error) {
	return r.run("init")
}

// Plan runs terraform plan and returns the plan output.
func (r *Runner) Plan() (string, error) {
	args := []string{"plan"}
	if r.VarFile != "" {
		args = append(args, "-var-file="+r.VarFile)
	}
	return r.run(args...)
}

// Apply runs terraform apply. If AutoApprove is set, the -auto-approve flag
// is added.
func (r *Runner) Apply() (string, error) {
	args := []string{"apply"}
	if r.AutoApprove {
		args = append(args, "-auto-approve")
	}
	if r.VarFile != "" {
		args = append(args, "-var-file="+r.VarFile)
	}
	return r.run(args...)
}

// Destroy runs terraform destroy. If AutoApprove is set, the -auto-approve
// flag is added.
func (r *Runner) Destroy() (string, error) {
	args := []string{"destroy"}
	if r.AutoApprove {
		args = append(args, "-auto-approve")
	}
	if r.VarFile != "" {
		args = append(args, "-var-file="+r.VarFile)
	}
	return r.run(args...)
}

// Output retrieves the value of a specific terraform output variable. If name
// is empty, all outputs are returned.
func (r *Runner) Output(name string) (string, error) {
	args := []string{"output", "-no-color"}
	if name != "" {
		args = append(args, name)
	}
	return r.run(args...)
}
