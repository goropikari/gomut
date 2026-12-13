package gomut_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/goropikari/gomut/internal/gomut/result"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/goropikari/gomut/internal/gomut"
)

func TestDiscoverCandidates(t *testing.T) {
	t.Run("given a package with control flow and existing mutations, it discovers all supported kinds", func(t *testing.T) {
		// Arrange
		root := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/mut\n\ngo 1.26\n"), 0o600))
		require.NoError(t, os.MkdirAll(filepath.Join(root, "sample"), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(root, "sample", "sample.go"), []byte(`package sample

import "errors"

func CanPublish(age int, approved bool) bool {
	if age >= 18 && approved {
		return true
	}

	return false
}

func ValidateQuantity(quantity int) error {
	if quantity < 0 {
		err := errors.New("quantity must be non-negative")
		_ = err

		return err
	}

	return nil
}

func IsReady(ready bool) bool {
	if ready {
		return true
	}

	return false
}

func Add(a, b int) int {
	return a + b
}

func CountUpTo(limit int) int {
	total := 0

	for i := 0; i < limit; i++ {
		total += i
	}

	return total
}

func SetMask(mask uint8) uint8 {
	mask |= 1
	return mask
}

func KeepCommonBits(mask, flag uint8) uint8 {
	return mask & flag
}

func MergeFlags(mask, flag uint8) uint8 {
	return mask | flag
}

func ClearFlagBits(mask, flag uint8) uint8 {
	return mask &^ flag
}

func ShiftLeft(value uint8) uint8 {
	return value << 1
}

func ShiftRight(value uint8) uint8 {
	return value >> 1
}

func ShiftCounter(value uint8) uint8 {
	value <<= 1
	return value
}

func NegateScore(score int) int {
	return -score
}

func InvertBits(value uint8) uint8 {
	return ^value
}

func AddBonus(score, bonus int) int {
	score += bonus
	return score
}

func AdvanceCount(count int) int {
	count++
	return count
}

func DefaultRetryLimit() int {
	return 3
}

func Greeting() string {
	return "hello"
}

func DefaultTaxRate() float64 {
	return 0.1
}

func DefaultGrade() rune {
	return 'A'
}

func IsBlocked(approved bool) bool {
	return !approved
}

func ApprovalLabel(approved bool) string {
	switch approved {
	case true:
		return "approved"
	default:
		return "blocked"
	}
}

func HasNickname(nickname *string) bool {
	return nickname != nil
}

func AlwaysEnabled() bool {
	return true
}

func AlwaysDisabled() bool {
	return false
}
`), 0o600))

		// Act
		candidates, err := gomut.DiscoverCandidates(root, []string{"./sample"}, result.Target{
			Mode:  result.TargetModePackage,
			Value: "./sample",
		}, nil)

		// Assert
		require.NoError(t, err)
		require.NotEmpty(t, candidates)

		kinds := collectMutationKinds(candidates)

		assert.True(t, kinds[result.MutationKindComparisonOperator], "expected comparison operator mutation to remain available")
		assert.True(t, kinds[result.MutationKindLogicalOperator], "expected logical operator mutation to remain available")
		assert.True(t, kinds[result.MutationKindArithmeticOperator], "expected arithmetic operator mutation to remain available")
		assert.True(t, kinds[result.MutationKindBitwiseOperator], "expected bitwise operator mutation to be discovered")
		assert.True(t, kinds[result.MutationKindShiftOperator], "expected shift operator mutation to be discovered")
		assert.True(t, kinds[result.MutationKindAssignmentArithmetic], "expected assignment arithmetic mutation to be discovered")
		assert.True(t, kinds[result.MutationKindAssignmentShift], "expected assignment shift mutation to be discovered")
		assert.True(t, kinds[result.MutationKindAssignmentBitwise], "expected assignment bitwise mutation to be discovered")
		assert.True(t, kinds[result.MutationKindIncDec], "expected inc/dec mutation to be discovered")
		assert.True(t, kinds[result.MutationKindGuardClause], "expected guard clause mutation to remain available")
		assert.True(t, kinds[result.MutationKindControlFlow], "expected control flow mutation to be discovered")
		assert.True(t, kinds[result.MutationKindReturn], "expected return mutation to be discovered")
		assert.True(t, kinds[result.MutationKindNilCheck], "expected nil check mutation to be discovered")
		assert.True(t, kinds[result.MutationKindBooleanLiteral], "expected boolean literal mutation to be discovered")
		assert.True(t, kinds[result.MutationKindIntegerLiteral], "expected integer literal mutation to be discovered")
		assert.True(t, kinds[result.MutationKindFloatLiteral], "expected float literal mutation to be discovered")
		assert.True(t, kinds[result.MutationKindRuneLiteral], "expected rune literal mutation to be discovered")
		assert.True(t, kinds[result.MutationKindUnaryNot], "expected unary not mutation to be discovered")
		assert.True(t, kinds[result.MutationKindUnaryMinus], "expected unary minus mutation to be discovered")
		assert.True(t, kinds[result.MutationKindUnaryBitwiseNot], "expected unary bitwise not mutation to be discovered")
		assert.True(t, kinds[result.MutationKindSwitchCondition], "expected switch condition mutation to be discovered")
		assert.True(t, kinds[result.MutationKindStringLiteral], "expected string literal mutation to be discovered")

		controlFlowCandidate := findCandidateByKindAndOriginal(candidates, result.MutationKindControlFlow, "ready")
		require.NotNil(t, controlFlowCandidate)
		assert.Contains(t, controlFlowCandidate.File, filepath.ToSlash(filepath.Join("sample", "sample.go")))
		assert.Equal(t, result.MutationKindControlFlow, controlFlowCandidate.Kind)
		assert.Equal(t, "ready", controlFlowCandidate.Original)
		assert.Equal(t, "!ready", controlFlowCandidate.Replacement)
		assert.Positive(t, controlFlowCandidate.Line)

		guardClauseCandidate := findCandidateByKindAndOriginal(candidates, result.MutationKindGuardClause, "err")
		require.NotNil(t, guardClauseCandidate)
		assert.Contains(t, guardClauseCandidate.File, filepath.ToSlash(filepath.Join("sample", "sample.go")))
		assert.Equal(t, result.MutationKindGuardClause, guardClauseCandidate.Kind)
		assert.Equal(t, "err", guardClauseCandidate.Original)
		assert.Equal(t, "nil", guardClauseCandidate.Replacement)
		assert.Positive(t, guardClauseCandidate.Line)
	})

	t.Run("given import declarations and normal string literals, it excludes import paths from string literal mutations", func(t *testing.T) {
		// Arrange
		root := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/mut\n\ngo 1.26\n"), 0o600))
		require.NoError(t, os.MkdirAll(filepath.Join(root, "sample"), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(root, "sample", "sample.go"), []byte(`package sample

import "errors"

import (
	alias "encoding/json"
	_ "net/http/pprof"
	. "math"
)

var _ = errors.New
var _ = alias.Marshal
var _ = Abs

func Greeting() string {
	return "hello"
}
`), 0o600))

		// Act
		candidates, err := gomut.DiscoverCandidates(root, []string{"./sample"}, result.Target{
			Mode:  result.TargetModePackage,
			Value: "./sample",
		}, nil)

		// Assert
		require.NoError(t, err)

		var stringLiterals []result.Candidate

		for _, candidate := range candidates {
			if candidate.Kind == result.MutationKindStringLiteral {
				stringLiterals = append(stringLiterals, candidate)
			}
		}

		require.Len(t, stringLiterals, 1)
		assert.Equal(t, `"hello"`, stringLiterals[0].Original)
		assert.NotContains(t, []string{`"errors"`, `"encoding/json"`, `"net/http/pprof"`, `"math"`}, stringLiterals[0].Original)
	})

	t.Run("given standard logging calls, it skips their arguments and keeps nearby logic", func(t *testing.T) {
		// Arrange
		root := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/mut\n\ngo 1.26\n"), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(root, "sample.go"), []byte(`package sample

import (
	"log"
	. "log"
	diagnostics "log/slog"
)

type reporter struct{}

func (reporter) Info(string) {}

func calculate(n int) int {
	log.Printf(
		"progress %d",
		n + 1,
	)
	diagnostics.Info("progress", "ready", n > 2); n += 3
	Println("dot import")
	log.Panic("panic")
	{
		diagnostics := reporter{}
		diagnostics.Info("application")
	}
	return n
}
`), 0o600))

		// Act
		candidates, err := gomut.DiscoverCandidates(root, []string{"."}, result.Target{
			Mode:  result.TargetModePackage,
			Value: ".",
		}, nil)

		// Assert
		require.NoError(t, err)

		var originals []string

		for _, candidate := range candidates {
			originals = append(originals, candidate.Original)
		}

		assert.ElementsMatch(t, []string{"3", "+=", `"panic"`, `"application"`, "n"}, originals)
	})

	t.Run("given loop branches, it discovers break and continue only inside loops", func(t *testing.T) {
		// Arrange
		root := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/mut\n\ngo 1.26\n"), 0o600))
		require.NoError(t, os.MkdirAll(filepath.Join(root, "sample"), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(root, "sample", "sample.go"), []byte(`package sample

func SumPositive(values []int) int {
	total := 0

	for _, value := range values {
		if value < 0 {
			break
		}

		if value == 0 {
			continue
		}

		total += value
	}

	return total
}

func BreakInsideSwitch(values []int) int {
	for _, value := range values {
		switch value {
		case 0:
			break
		}
	}

	return 0
}
`), 0o600))

		// Act
		candidates, err := gomut.DiscoverCandidates(root, []string{"./sample"}, result.Target{
			Mode:  result.TargetModePackage,
			Value: "./sample",
		}, nil)

		// Assert
		require.NoError(t, err)

		var loopControlCandidates []result.Candidate

		for _, candidate := range candidates {
			if candidate.Kind == result.MutationKindLoopControl {
				loopControlCandidates = append(loopControlCandidates, candidate)
			}
		}

		require.Len(t, loopControlCandidates, 2)

		originals := []string{loopControlCandidates[0].Original, loopControlCandidates[1].Original}
		replacements := []string{loopControlCandidates[0].Replacement, loopControlCandidates[1].Replacement}

		assert.ElementsMatch(t, []string{"break", "continue"}, originals)
		assert.ElementsMatch(t, []string{"continue", "break"}, replacements)

		for _, candidate := range loopControlCandidates {
			assert.Contains(t, candidate.File, filepath.ToSlash(filepath.Join("sample", "sample.go")))
			assert.Equal(t, result.MutationKindLoopControl, candidate.Kind)
			assert.Positive(t, candidate.Line)
		}
	})
}

func TestDiscoverCandidatesForCondition(t *testing.T) {
	t.Run("given a for loop with a condition, it discovers the control flow mutation", func(t *testing.T) {
		// Arrange
		root := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/mut\n\ngo 1.26\n"), 0o600))
		require.NoError(t, os.MkdirAll(filepath.Join(root, "sample"), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(root, "sample", "sample.go"), []byte(`package sample

func CountUpTo(limit int) int {
	total := 0

	for i := 0; i < limit; i++ {
		total += i
	}

	return total
}
`), 0o600))

		// Act
		candidates, err := gomut.DiscoverCandidates(root, []string{"./sample"}, result.Target{
			Mode:  result.TargetModePackage,
			Value: "./sample",
		}, nil)

		// Assert
		require.NoError(t, err)

		candidate := findCandidateByKindAndOriginal(candidates, result.MutationKindControlFlow, "i < limit")
		require.NotNil(t, candidate)
		assert.Contains(t, candidate.File, filepath.ToSlash(filepath.Join("sample", "sample.go")))
		assert.Equal(t, result.MutationKindControlFlow, candidate.Kind)
		assert.Equal(t, "i < limit", candidate.Original)
		assert.Equal(t, "!(i < limit)", candidate.Replacement)
		assert.Positive(t, candidate.Line)
	})
}

func collectMutationKinds(candidates []result.Candidate) map[result.MutationKind]bool {
	kinds := make(map[result.MutationKind]bool, len(candidates))
	for _, candidate := range candidates {
		kinds[candidate.Kind] = true
	}

	return kinds
}

func findCandidateByKindAndOriginal(candidates []result.Candidate, kind result.MutationKind, original string) *result.Candidate {
	for i := range candidates {
		candidate := &candidates[i]
		if candidate.Kind == kind && candidate.Original == original {
			return candidate
		}
	}

	return nil
}
