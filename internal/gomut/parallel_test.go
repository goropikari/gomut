package gomut_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/goropikari/gomut/internal/gomut"
	"github.com/goropikari/gomut/internal/gomut/result"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildTestRunConfigParallel(t *testing.T) {
	t.Run("given no current directory config, it loads the user config", func(t *testing.T) {
		// Arrange
		root := t.TempDir()
		home := t.TempDir()
		require.NoError(t, os.MkdirAll(filepath.Join(home, ".gomut"), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(home, ".gomut", "config.yaml"), []byte("parallel: 4\n"), 0o600))
		t.Setenv("HOME", home)
		t.Chdir(root)

		command := gomut.NewCommand(bytes.NewBuffer(nil), bytes.NewBuffer(nil))
		cmd := gomut.NewRootCommand(command)

		// Act
		cfg, err := gomut.BuildTestRunConfig(command, cmd, "./sample")

		// Assert
		require.NoError(t, err)
		assert.Equal(t, 4, cfg.Parallel)
	})

	t.Run("given both configs, it prioritizes the current directory config", func(t *testing.T) {
		// Arrange
		root := t.TempDir()
		home := t.TempDir()
		require.NoError(t, os.MkdirAll(filepath.Join(home, ".gomut"), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(home, ".gomut", "config.yaml"), []byte("parallel: 4\n"), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(root, ".gomut.yaml"), []byte("parallel: 2\n"), 0o600))
		t.Setenv("HOME", home)
		t.Chdir(root)

		command := gomut.NewCommand(bytes.NewBuffer(nil), bytes.NewBuffer(nil))
		cmd := gomut.NewRootCommand(command)

		// Act
		cfg, err := gomut.BuildTestRunConfig(command, cmd, "./sample")

		// Assert
		require.NoError(t, err)
		assert.Equal(t, 2, cfg.Parallel)
	})

	t.Run("given config parallel and no CLI worker count, it uses config value", func(t *testing.T) {
		// Arrange
		root := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(root, ".gomut.yaml"), []byte("parallel: 4\n"), 0o600))
		t.Chdir(root)

		command := gomut.NewCommand(bytes.NewBuffer(nil), bytes.NewBuffer(nil))
		cmd := gomut.NewRootCommand(command)

		// Act
		cfg, err := gomut.BuildTestRunConfig(command, cmd, "./sample")

		// Assert
		require.NoError(t, err)
		assert.Equal(t, 4, cfg.Parallel)
	})

	t.Run("given a CLI worker count, it overrides config", func(t *testing.T) {
		// Arrange
		root := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(root, ".gomut.yaml"), []byte("parallel: 4\n"), 0o600))
		t.Chdir(root)

		command := gomut.NewCommand(bytes.NewBuffer(nil), bytes.NewBuffer(nil))
		cmd := gomut.NewRootCommand(command)
		require.NoError(t, cmd.Flags().Set("parallel", "2"))

		// Act
		cfg, err := gomut.BuildTestRunConfig(command, cmd, "./sample")

		// Assert
		require.NoError(t, err)
		assert.Equal(t, 2, cfg.Parallel)
	})

	t.Run("given no worker count anywhere, it defaults to CPU cores", func(t *testing.T) {
		// Arrange
		root := t.TempDir()
		t.Chdir(root)

		command := gomut.NewCommand(bytes.NewBuffer(nil), bytes.NewBuffer(nil))
		cmd := gomut.NewRootCommand(command)

		// Act
		cfg, err := gomut.BuildTestRunConfig(command, cmd, "./sample")

		// Assert
		require.NoError(t, err)
		assert.Equal(t, runtime.NumCPU(), cfg.Parallel)
	})

	t.Run("given verbose enabled on the CLI, it is propagated to the run config", func(t *testing.T) {
		// Arrange
		root := t.TempDir()
		t.Chdir(root)

		command := gomut.NewCommand(bytes.NewBuffer(nil), bytes.NewBuffer(nil))
		cmd := gomut.NewRootCommand(command)
		require.NoError(t, cmd.Flags().Set("verbose", "true"))

		// Act
		cfg, err := gomut.BuildTestRunConfig(command, cmd, "./sample")

		// Assert
		require.NoError(t, err)
		assert.True(t, cfg.Verbose)
	})

	t.Run("given isolation copy excludes in config, it propagates them to the run config", func(t *testing.T) {
		// Arrange
		root := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(root, ".gomut.yaml"), []byte("isolation:\n  copy_exclude:\n    - tmp\n    - internal/cache/**\n"), 0o600))
		t.Chdir(root)

		command := gomut.NewCommand(bytes.NewBuffer(nil), bytes.NewBuffer(nil))
		cmd := gomut.NewRootCommand(command)

		// Act
		cfg, err := gomut.BuildTestRunConfig(command, cmd, "./sample")

		// Assert
		require.NoError(t, err)
		assert.Equal(t, []string{"tmp", "internal/cache/**"}, cfg.IsolationCopyExclude)
	})

	t.Run("given exclude patterns in config and on the CLI, it combines them in the run config", func(t *testing.T) {
		// Arrange
		root := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(root, ".gomut.yaml"), []byte("exclude:\n  - internal/generated\n"), 0o600))
		t.Chdir(root)

		command := gomut.NewCommand(bytes.NewBuffer(nil), bytes.NewBuffer(nil))
		cmd := gomut.NewRootCommand(command)
		require.NoError(t, cmd.Flags().Set("exclude", "*_mock.go"))

		// Act
		cfg, err := gomut.BuildTestRunConfig(command, cmd, "./sample")

		// Assert
		require.NoError(t, err)
		assert.Equal(t, []string{"internal/generated", "*_mock.go"}, cfg.Exclude)
	})
}

func TestRunnerRunCandidateLoopParallel(t *testing.T) {
	t.Run("given parallel workers, it starts multiple candidates before releasing output", func(t *testing.T) {
		// Arrange
		var (
			stdout bytes.Buffer
			stderr bytes.Buffer
		)

		root := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(root, "placeholder.txt"), []byte("ok"), 0o600))

		started := make(chan string, 3)
		release := make(chan struct{})
		inFlight := new(int32)
		maxFlight := new(int32)
		runner := newParallelRunnerFixture(started, release, inFlight, maxFlight, &stdout, &stderr)
		candidates := parallelCandidates()
		cfg := gomut.RunConfig{
			Parallel:     2,
			ResultFilter: result.MutationResultFilter{},
		}
		progress := gomut.NewProgressReporter(gomut.ProgressConfig{
			Mode:        gomut.ProgressModeOff,
			Writer:      &stderr,
			Interactive: false,
			CI:          true,
			Total:       len(candidates),
		})
		jsonl := &bytes.Buffer{}

		var (
			summary result.Summary
			records []result.Record
			runErr  error
		)

		done := make(chan struct{})

		// Act
		go func() {
			summary, records, runErr = gomut.RunCandidateLoop(runner, context.Background(), root, cfg, candidates, "2026-07-12T00:00:00Z", "gomut --parallel 2", jsonl, progress)

			close(done)
		}()

		startedFiles := []string{waitForStart(t, started), waitForStart(t, started)}
		assert.ElementsMatch(t, []string{"a.go", "b.go"}, startedFiles)

		close(release)

		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("runCandidateLoop did not finish")
		}

		// Assert
		require.NoError(t, runErr)
		assert.Equal(t, 3, summary.Total)
		assert.Equal(t, 2, summary.Killed)
		assert.Equal(t, 1, summary.NotViable)
		assert.Contains(t, stderr.String(), "mutation execution error for b.go:11")
		require.Len(t, records, 3)
		assert.Equal(t, "a.go", records[0].Mutation.File)
		assert.Equal(t, "b.go", records[1].Mutation.File)
		assert.Equal(t, "c.go", records[2].Mutation.File)
		assert.Equal(t, 1, records[0].Summary.Total)
		assert.Equal(t, 2, records[1].Summary.Total)
		assert.Equal(t, 3, records[2].Summary.Total)
		assert.Equal(t, int32(2), atomic.LoadInt32(maxFlight))

		lines := bytes.Split(bytes.TrimSpace(jsonl.Bytes()), []byte{'\n'})
		require.Len(t, lines, 3)

		for i, line := range lines {
			var record result.Record
			require.NoError(t, json.Unmarshal(line, &record))
			assert.Equal(t, records[i].Mutation.File, record.Mutation.File)
			assert.Equal(t, records[i].Summary.Total, record.Summary.Total)
		}
	})
}

func TestExecutorRun(t *testing.T) {
	t.Run("given sequential covered candidates, it reuses the run root", func(t *testing.T) {
		// Arrange
		root := t.TempDir()

		var (
			prepared      int
			executedRoots []string
		)

		candidates := parallelCandidates()
		candidates[1].Covered = false

		executor := gomut.NewExecutor(gomut.ExecutorConfig{
			Root:     root,
			Timeout:  time.Second,
			Parallel: 1,
			Target: result.Target{
				Mode:  result.TargetModePackage,
				Value: "./sample",
			},
			ExecuteMutation: func(ctx context.Context, root string, candidate result.Candidate, timeout time.Duration) (result.MutationResult, string, error) {
				executedRoots = append(executedRoots, root)
				return result.MutationResultKilled, "killed", nil
			},
			PrepareMutationRoot: func(ctx context.Context, root string) (string, func() error, error) {
				prepared++
				return filepath.Join(root, "mutation-root"), func() error { return nil }, nil
			},
		})

		// Act
		summary, records, err := executor.Run(context.Background(), candidates, "2026-07-12T00:00:00Z", "gomut --parallel 1", nil, nil)

		// Assert
		require.NoError(t, err)
		assert.Equal(t, 0, prepared)
		assert.Equal(t, []string{root, root}, executedRoots)
		assert.Equal(t, 3, summary.Total)
		assert.Equal(t, 2, summary.Killed)
		assert.Equal(t, 1, summary.NotCovered)
		require.Len(t, records, 3)
		assert.Equal(t, result.MutationResultNotCovered, records[1].Mutation.Result)
	})

	t.Run("given parallel covered candidates, it prepares a fresh mutation root per candidate", func(t *testing.T) {
		// Arrange
		root := t.TempDir()

		var (
			prepared      int
			executedRoots []string
			mu            sync.Mutex
		)

		candidates := parallelCandidates()

		executor := gomut.NewExecutor(gomut.ExecutorConfig{
			Root:     root,
			Timeout:  time.Second,
			Parallel: 2,
			Target: result.Target{
				Mode:  result.TargetModePackage,
				Value: "./sample",
			},
			ExecuteMutation: func(ctx context.Context, root string, candidate result.Candidate, timeout time.Duration) (result.MutationResult, string, error) {
				mu.Lock()

				executedRoots = append(executedRoots, root)
				mu.Unlock()

				return result.MutationResultKilled, "killed", nil
			},
			PrepareMutationRoot: func(ctx context.Context, root string) (string, func() error, error) {
				mu.Lock()
				prepared++
				index := prepared
				mu.Unlock()

				mutationRoot := filepath.Join(root, fmt.Sprintf("mutation-root-%d", index))

				return mutationRoot, func() error { return nil }, nil
			},
		})

		// Act
		summary, records, err := executor.Run(context.Background(), candidates, "2026-07-12T00:00:00Z", "gomut --parallel 2", nil, nil)

		// Assert
		require.NoError(t, err)
		assert.Equal(t, 3, prepared)
		assert.ElementsMatch(t, []string{
			filepath.Join(root, "mutation-root-1"),
			filepath.Join(root, "mutation-root-2"),
			filepath.Join(root, "mutation-root-3"),
		}, executedRoots)
		assert.Equal(t, 3, summary.Total)
		assert.Equal(t, 3, summary.Killed)
		require.Len(t, records, 3)
	})
}

func waitForStart(t *testing.T, started <-chan string) string {
	t.Helper()

	select {
	case candidate := <-started:
		return candidate
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for candidate start")
		return ""
	}
}

func newParallelRunnerFixture(started chan<- string, release <-chan struct{}, inFlight, maxFlight *int32, stdout, stderr *bytes.Buffer) *gomut.Runner {
	return gomut.NewRunnerWithExecuteMutation(stdout, stderr, func(ctx context.Context, root string, candidate result.Candidate, timeout time.Duration) (result.MutationResult, string, error) {
		active := atomic.AddInt32(inFlight, 1)
		observeMaxFlight(active, maxFlight)

		started <- candidate.File

		if err := waitForParallelRelease(ctx, release); err != nil {
			return "", "", err
		}

		defer atomic.AddInt32(inFlight, -1)

		return parallelMutationResult(candidate.File)
	})
}

func observeMaxFlight(active int32, maxFlight *int32) {
	for {
		previous := atomic.LoadInt32(maxFlight)
		if active <= previous || atomic.CompareAndSwapInt32(maxFlight, previous, active) {
			return
		}
	}
}

func waitForParallelRelease(ctx context.Context, release <-chan struct{}) error {
	select {
	case <-release:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func parallelMutationResult(file string) (result.MutationResult, string, error) {
	switch file {
	case "a.go":
		time.Sleep(100 * time.Millisecond)
		return result.MutationResultKilled, "a", nil
	case "b.go":
		return result.MutationResultNotViable, "b", fmt.Errorf("boom")
	default:
		time.Sleep(10 * time.Millisecond)
		return result.MutationResultKilled, "c", nil
	}
}

func parallelCandidates() []result.Candidate {
	return []result.Candidate{
		{
			File:        "a.go",
			Line:        10,
			Kind:        result.MutationKindComparisonOperator,
			Original:    "==",
			Replacement: "!=",
			PackagePath: "./sample",
			Covered:     true,
		},
		{
			File:        "b.go",
			Line:        11,
			Kind:        result.MutationKindComparisonOperator,
			Original:    "==",
			Replacement: "!=",
			PackagePath: "./sample",
			Covered:     true,
		},
		{
			File:        "c.go",
			Line:        12,
			Kind:        result.MutationKindComparisonOperator,
			Original:    "==",
			Replacement: "!=",
			PackagePath: "./sample",
			Covered:     true,
		},
	}
}
