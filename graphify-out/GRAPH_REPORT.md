# Graph Report - gomut (2026-12-14)

## Corpus Check

- 70 files · ~33,274 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 4 file(s) not represented in the graph (top: (none) 4)

## Summary

- 838 nodes · 1700 edges · 68 communities (36 shown, 32 thin omitted)
- Extraction: 91% EXTRACTED · 9% INFERRED · 0% AMBIGUOUS · INFERRED: 147 edges (avg confidence: 0.82)
- Token cost: 0 input · 0 output

## Graph Freshness

- Built from commit: `51620b4f`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)

- sample.go
- Candidate
- parallel_test.go
- enum
- Record
- discovery.go
- Command
- runCommandInDir
- properties
- isolation.go
- MutationKind
- ExclusionFilter
- enum
- progress.go
- Go Mutation Testing
- diff.go
- diff_test.go
- sarif_report.go
- steps
- .initConfig
- properties
- sarif_output_test.go
- baseline
- properties
- gomut-config.schema.json
- enum
- target
- TestIsAdult
- TestCanPublish
- isolation
- enum
- exclude
- type
- github.com/goropikari/gomut
- command.go
- config.go
- filter.go
- required
- isolation_test.go
- util_test.go

## God Nodes (most connected - your core abstractions)

1. `Candidate` - 51 edges
2. `enum` - 24 edges
3. `enum` - 24 edges
4. `Command` - 19 edges
5. `RunConfig` - 17 edges
6. `mutationCandidateFromNode()` - 17 edges
7. `repoRel()` - 15 edges
8. `Runner` - 14 edges
9. `testRunInputs` - 14 edges
10. `mutationAllowedByTarget()` - 14 edges

## Surprising Connections (you probably didn't know these)

- `Mutation Testing CI Pipeline` --conceptually_related_to--> `Versioned Quality Contract` [INFERRED]
  .github/workflows/ci.yml → .quality/README.md
- `JSON Lines Output` --conceptually_related_to--> `Mutation Testing CI Pipeline` [INFERRED]
  docs/architecture.md → .github/workflows/ci.yml
- `Pull Request Template` --references--> `Mutation Testing CI Pipeline` [INFERRED]
  .github/pull_request_template.md → .github/workflows/ci.yml
- `Golangci Lint Configuration` --conceptually_related_to--> `Mutation Testing CI Pipeline` [INFERRED]
  .golangci.yml → .github/workflows/ci.yml
- `run()` --calls--> `NewCommand()` [INFERRED]
  cmd/gomut/main.go → internal/gomut/command.go

## Import Cycles

- 2-file cycle: `internal/gomut/diff_test.go -> internal/gomut/discover_test.go -> internal/gomut/diff_test.go`

## Hyperedges (group relationships)

- **Gomut Quality Workflow** — gomut_testing_practices, gomut_quality_contract, gomut_ci_pipeline, github_pull_request_template_document [INFERRED 0.85]

## Communities (68 total, 32 thin omitted)

### Community 0 - "sample.go"

Cohesion: 0.06
Nodes (59): AddBonus(), AdvanceCount(), AlwaysDisabled(), AlwaysEnabled(), ApprovalLabel(), CanPublish(), ClampScore(), ClearFlagBits() (+51 more)

### Community 1 - "Candidate"

Cohesion: 0.19
Nodes (29): isLoopBranch(), isNilExpr(), loopControlCandidate(), loopControlReplacement(), mutationAllowedByTarget(), mutationCandidateFromNode(), mutationFromAssignNode(), mutationFromAssignStmt() (+21 more)

### Community 2 - "parallel_test.go"

Cohesion: 0.17
Nodes (12): main(), run(), NewCommand(), newParallelRunnerFixture(), observeMaxFlight(), parallelCandidates(), parallelMutationResult(), TestBuildTestRunConfigParallel() (+4 more)

### Community 3 - "enum"

Cohesion: 0.05
Nodes (41): $defs, mutationKind, mutationKindOrArray, mutationKindOrEmpty, mutationResult, mutationResultOrEmpty, arithmetic_operator, assignment_arithmetic (+33 more)

### Community 4 - "Record"

Cohesion: 0.09
Nodes (30): candidateOutcome, ExecuteMutationFunc, Executor, ExecutorConfig, PrepareMutationRootFunc, buildRecord(), NewExecutor(), normalizeParallelWorkerCount() (+22 more)

### Community 5 - "discovery.go"

Cohesion: 0.06
Nodes (43): candidateOutputs, ExclusionNotice, RunConfig, Runner, ApplyMutation(), resolveSourcePath(), appendCoverageBlock(), coveragePath() (+35 more)

### Community 6 - "Command"

Cohesion: 0.22
Nodes (6): Command, testRunInputs, applyConfigTargetMode(), configDiffRange(), removeStringValues(), userConfigPath()

### Community 7 - "runCommandInDir"

Cohesion: 0.12
Nodes (28): initGitRepo(), runGit(), TestDiffFiles(), TestDiscoverCandidatesWithDiffTarget(), TestNormalizeDiffRange(), writeGitFile(), TestCommandRunProgressDisplay(), createConfigFixture() (+20 more)

### Community 8 - "properties"

Cohesion: 0.07
Nodes (32): killed, lived, not_covered, not_viable, timed_out, minimum, type, minimum (+24 more)

### Community 9 - "isolation.go"

Cohesion: 0.21
Nodes (18): copyExcludeMatcher, copyDirectory(), copyExcludeNamePatternMatches(), copyExcludePathPatternMatches(), copyExcludePatternMatches(), copyExcludeTreePatternMatches(), copyFile(), copyRegularFile() (+10 more)

### Community 10 - "MutationKind"

Cohesion: 0.18
Nodes (15): assignMutationSpec, basicLitMutationSpec, binaryMutationSpec, unaryMutationSpec, AllMutationKinds(), allMutationKindStrings(), isKnownMutationKind(), ParseMutationKindFilter() (+7 more)

### Community 11 - "ExclusionFilter"

Cohesion: 0.14
Nodes (13): ExclusionFilter, parsedExclusionFile, candidateNodesAtLine(), commentGroupsContainIgnore(), containsGlob(), directoryBaseMatches(), exclusionPatternMatches(), NewExclusionFilter() (+5 more)

### Community 12 - "enum"

Cohesion: 0.05
Nodes (38): type, arithmetic_operator, assignment_arithmetic, assignment_bitwise, assignment_shift, bitwise_operator, boolean_literal, comparison_operator (+30 more)

### Community 13 - "progress.go"

Cohesion: 0.12
Nodes (9): noopProgressReporter, ProgressConfig, ProgressMode, ProgressReporter, parseProgressMode(), estimateRemaining(), formatProgressLine(), NewProgressReporter() (+1 more)

### Community 15 - "Go Mutation Testing"

Cohesion: 0.11
Nodes (17): Repository Agent Guidance, Gomut Architecture, Mutation Testing Tool Survey, Testing Guidelines, Pull Request Template, Continuous Integration Workflow, Golangci Lint Configuration, Gomut Architecture Layers (+9 more)

### Community 16 - "diff.go"

Cohesion: 0.20
Nodes (14): diffHunk, TestApplyMutation(), TestDiffCommand(), TestNormalizeTestArgs(), TestParseDiffPatch(), TestRecordJSONIncludesMutationReplacementDetails(), TestResolveTarget(), ResolveTarget() (+6 more)

### Community 17 - "diff_test.go"

Cohesion: 0.24
Nodes (4): collectMutationKinds(), findCandidateByKindAndOriginal(), TestDiscoverCandidates(), TestDiscoverCandidatesForCondition()

### Community 18 - "sarif_report.go"

Cohesion: 0.25
Nodes (15): buildSARIFLog(), buildSARIFMessage(), mutationKindDescription(), sarifLevelForResult(), sarifArtifactLocation, sarifLocation, sarifLog, sarifMessage (+7 more)

### Community 20 - "steps"

Cohesion: 0.11
Nodes (18): jobs, lint-and-format, runs-on, steps, name, on, pull_request, push (+10 more)

### Community 22 - "properties"

Cohesion: 0.17
Nodes (12): type, type, minimum, type, properties, html, jsonl, parallel (+4 more)

### Community 23 - "sarif_output_test.go"

Cohesion: 0.33
Nodes (10): sarifArtifactLocationFixture, sarifLocationFixture, sarifLogFixture, sarifPhysicalLocationFixture, sarifRegionFixture, sarifResultFixture, sarifRunFixture, createSarifFixture() (+2 more)

### Community 24 - "baseline"

Cohesion: 0.25
Nodes (8): additionalProperties, properties, type, type, type, baseline, input, output

### Community 25 - "properties"

Cohesion: 0.25
Nodes (8): $ref, $ref, additionalProperties, properties, type, disable, enable, kind

### Community 28 - "gomut-config.schema.json"

Cohesion: 0.29
Nodes (6): additionalProperties, description, $id, $schema, title, type

### Community 29 - "enum"

Cohesion: 0.29
Nodes (7): diff, package, enum, type, mode, all, standard

### Community 30 - "target"

Cohesion: 0.29
Nodes (7): target, value, additionalProperties, allOf, properties, type, type

### Community 31 - "TestIsAdult"

Cohesion: 0.33
Nodes (3): IsAdult(), TestDouble(), TestIsAdult()

### Community 32 - "TestCanPublish"

Cohesion: 0.38
Nodes (4): CanPublish(), ClampScore(), TestCanPublish(), TestClampScore()

### Community 33 - "isolation"

Cohesion: 0.33
Nodes (6): oneOf, additionalProperties, properties, type, copy_exclude, isolation

### Community 34 - "enum"

Cohesion: 0.33
Nodes (6): enum, type, progress, auto, off, on

### Community 37 - "exclude"

Cohesion: 0.50
Nodes (4): items, type, type, exclude

### Community 38 - "type"

Cohesion: 0.50
Nodes (4): $ref, type, items, type

### Community 54 - "command.go"

Cohesion: 0.16
Nodes (7): normalizedTestArgs, consumeFlagValue(), consumeOptionalStringFlag(), containsHelpFlag(), isDiffInvocation(), isInitInvocation(), NormalizeTestArgs()

### Community 55 - "config.go"

Cohesion: 0.18
Nodes (11): BaselineConfig, Config, ConfigTarget, IsolationConfig, KindConfig, yamlStringList, DefaultConfigPath(), isolationCopyExclude() (+3 more)

### Community 56 - "filter.go"

Cohesion: 0.50
Nodes (3): ParseMutationResultFilter(), parseMutationResultToken(), TestParseMutationResultFilter()

### Community 57 - "required"

Cohesion: 0.05
Nodes (41): additionalProperties, type, $id, diff, package, enum, type, additionalProperties (+33 more)

## Knowledge Gaps

- **87 isolated node(s):** `github.com/goropikari/gomut`, `arithmetic_operator`, `assignment_arithmetic`, `assignment_bitwise`, `assignment_shift` (+82 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 249 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **32 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions

_Questions this graph is uniquely positioned to answer:_

- **Why does `Candidate` connect `Candidate` to `parallel_test.go`, `Record`, `discovery.go`, `MutationKind`, `ExclusionFilter`, `diff_test.go`, `types.go`?**
  _High betweenness centrality (0.032) - this node is a cross-community bridge._
- **What connects `github.com/goropikari/gomut`, `arithmetic_operator`, `assignment_arithmetic` to the rest of the system?**
  _87 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `sample.go` be split into smaller, more focused modules?**
  _Cohesion score 0.06041986687147977 - nodes in this community are weakly interconnected._
- **Why does `runCommandInDir()` connect `runCommandInDir` to `diff_test.go`, `parallel_test.go`, `sarif_output_test.go`?**
  _High betweenness centrality (0.030) - this node is a cross-community bridge._
- **Should `enum` be split into smaller, more focused modules?**
  _Cohesion score 0.04878048780487805 - nodes in this community are weakly interconnected._
- **Why does `TestCommandRunSARIFOutput()` connect `sarif_output_test.go` to `runCommandInDir`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._
- **Should `Record` be split into smaller, more focused modules?**
  _Cohesion score 0.08825248392752776 - nodes in this community are weakly interconnected._
