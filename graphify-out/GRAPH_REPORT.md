# Graph Report - gomut (2026-08-09)

## Corpus Check

- 63 files · ~32,070 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary

- 764 nodes · 1512 edges · 49 communities (47 shown, 2 thin omitted)
- Extraction: 91% EXTRACTED · 9% INFERRED · 0% AMBIGUOUS · INFERRED: 133 edges (avg confidence: 0.8)
- Token cost: 0 input · 0 output

## Graph Freshness

- Built from commit: `cf859ce3`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)

- sample.go
- Candidate
- command.go
- enum
- Record
- RunConfig
- config.go
- runCommandInDir
- required
- isolation.go
- MutationKind
- ExclusionFilter
- enum
- discovery.go
- ProgressReporter
- Go Mutation Testing
- html_report.go
- diff.go
- sarif_report.go
- properties
- required
- .initConfig
- properties
- sarif_output_test.go
- baseline
- properties
- properties
- gomut-config.schema.json
- enum
- target
- TestIsAdult
- TestCanPublish
- isolation
- enum
- properties
- enum
- exclude
- type
- TestGoCommandEnv
- jsonl-record.schema.json
- github.com/goropikari/gomut
- target
- required
- not_viable
- timed_out
- total

## God Nodes (most connected - your core abstractions)

1. `Candidate` - 49 edges
2. `Target` - 37 edges
3. `FileCoverage` - 31 edges
4. `enum` - 24 edges
5. `enum` - 24 edges
6. `MutationKind` - 19 edges
7. `Record` - 19 edges
8. `mutationCandidateFromNode()` - 19 edges
9. `RunConfig` - 17 edges
10. `MutationResult` - 15 edges

## Surprising Connections (you probably didn't know these)

- `Golangci Lint Configuration` --conceptually_related_to--> `Mutation Testing CI Pipeline` [INFERRED]
  .golangci.yml → .github/workflows/ci.yml
- `Mutation Testing CI Pipeline` --conceptually_related_to--> `Versioned Quality Contract` [INFERRED]
  .github/workflows/ci.yml → .quality/README.md
- `run()` --calls--> `NewCommand()` [INFERRED]
  cmd/gomut/main.go → internal/gomut/command.go
- `Gomut Mutation Configuration` --references--> `Go Mutation Testing` [EXTRACTED]
  .gomut.yaml → README.md
- `Gomut Japanese README` --references--> `Go Mutation Testing` [EXTRACTED]
  README.ja.md → README.md

## Import Cycles

- None detected.

## Hyperedges (group relationships)

- **Gomut Quality Workflow** — gomut_testing_practices, gomut_quality_contract, gomut_ci_pipeline, github_pull_request_template_document [INFERRED 0.85]

## Communities (49 total, 2 thin omitted)

### Community 0 - "sample.go"

Cohesion: 0.06
Nodes (60): AddBonus(), AdvanceCount(), AlwaysDisabled(), AlwaysEnabled(), ApprovalLabel(), CanPublish(), ClampScore(), ClearFlagBits() (+52 more)

### Community 1 - "Candidate"

Cohesion: 0.18
Nodes (50): AssignStmt, BasicLit, BinaryExpr, BranchStmt, Expr, ExclusionNotice, Ident, IncDecStmt (+42 more)

### Community 2 - "command.go"

Cohesion: 0.08
Nodes (34): Buffer, Context, main(), run(), normalizedTestArgs, consumeFlagValue(), consumeOptionalStringFlag(), containsHelpFlag() (+26 more)

### Community 3 - "enum"

Cohesion: 0.05
Nodes (41): $defs, mutationKind, mutationKindOrArray, mutationKindOrEmpty, mutationResult, mutationResultOrEmpty, arithmetic_operator, assignment_arithmetic (+33 more)

### Community 4 - "Record"

Cohesion: 0.14
Nodes (24): candidateOutcome, ExecuteMutationFunc, Executor, ExecutorConfig, PrepareMutationRootFunc, buildRecord(), Context, Duration (+16 more)

### Community 5 - "RunConfig"

Cohesion: 0.12
Nodes (23): candidateOutputs, RunConfig, ApplyMutation(), resolveSourcePath(), buildCandidateOutputs(), chainCleanup(), File, Runner (+15 more)

### Community 6 - "config.go"

Cohesion: 0.12
Nodes (21): BaselineConfig, Config, ConfigTarget, IsolationConfig, KindConfig, testRunInputs, yamlStringList, applyConfigTargetMode() (+13 more)

### Community 7 - "runCommandInDir"

Cohesion: 0.13
Nodes (28): T, TestCommandRunProgressDisplay(), createConfigFixture(), createNoConfigFixture(), T, mustReadFile(), TestCommandInitConfig(), TestCommandRunConfig() (+20 more)

### Community 8 - "required"

Cohesion: 0.29
Nodes (10): killed, lived, not_covered, not_viable, timed_out, result, enum, type (+2 more)

### Community 9 - "isolation.go"

Cohesion: 0.17
Nodes (24): DirEntry, copyExcludeMatcher, copyDirectory(), copyExcludeNamePatternMatches(), copyExcludePathPatternMatches(), copyExcludePatternMatches(), copyExcludeTreePatternMatches(), copyFile() (+16 more)

### Community 10 - "MutationKind"

Cohesion: 0.14
Nodes (23): assignMutationSpec, basicLitMutationSpec, binaryMutationSpec, unaryMutationSpec, collectMutationKinds(), findCandidateByKindAndOriginal(), T, TestDiscoverCandidates() (+15 more)

### Community 11 - "ExclusionFilter"

Cohesion: 0.14
Nodes (20): CommentGroup, CommentMap, ExclusionFilter, parsedExclusionFile, candidateNodesAtLine(), commentGroupsContainIgnore(), containsGlob(), directoryBaseMatches() (+12 more)

### Community 12 - "enum"

Cohesion: 0.08
Nodes (24): arithmetic_operator, assignment_arithmetic, assignment_bitwise, assignment_shift, bitwise_operator, boolean_literal, comparison_operator, control_flow (+16 more)

### Community 13 - "discovery.go"

Cohesion: 0.17
Nodes (20): FileMode, appendCoverageBlock(), baselineCoverProfileHash(), baselineCoverProfilePath(), coveragePath(), Context, listPackages(), modulePath() (+12 more)

### Community 14 - "ProgressReporter"

Cohesion: 0.11
Nodes (13): noopProgressReporter, ProgressConfig, ProgressMode, ProgressReporter, parseProgressMode(), estimateRemaining(), formatProgressLine(), Duration (+5 more)

### Community 15 - "Go Mutation Testing"

Cohesion: 0.11
Nodes (20): Repository Agent Guidance, Gomut Architecture, Mutation Testing Tool Survey, Testing Guidelines, Pull Request Template, Continuous Integration Workflow, Golangci Lint Configuration, Gomut Architecture Layers (+12 more)

### Community 16 - "html_report.go"

Cohesion: 0.20
Nodes (17): buildHTMLReportView(), buildMutationCodeViews(), formatMutationScore(), Writer, lineBounds(), loadSource(), mutateLine(), normalizeSourceLines() (+9 more)

### Community 17 - "diff.go"

Cohesion: 0.28
Nodes (16): diffHunk, TestParseDiffPatch(), DiffFiles(), DiffLineAllowed(), gitRefExists(), Context, NormalizeDiffRange(), ParseDiffPatch() (+8 more)

### Community 18 - "sarif_report.go"

Cohesion: 0.21
Nodes (18): buildSARIFLog(), buildSARIFMessage(), Writer, mutationKindDescription(), sarifLevelForResult(), WriteSARIF(), sarifArtifactLocation, sarifLocation (+10 more)

### Community 19 - "properties"

Cohesion: 0.14
Nodes (14): type, type, minimum, type, type, properties, type, file (+6 more)

### Community 20 - "required"

Cohesion: 0.18
Nodes (11): additionalProperties, required, type, mutation, file, kind, line, message (+3 more)

### Community 22 - "properties"

Cohesion: 0.17
Nodes (12): type, type, minimum, type, properties, html, jsonl, parallel (+4 more)

### Community 23 - "sarif_output_test.go"

Cohesion: 0.33
Nodes (11): sarifArtifactLocationFixture, sarifLocationFixture, sarifLogFixture, sarifPhysicalLocationFixture, sarifRegionFixture, sarifResultFixture, sarifRunFixture, createSarifFixture() (+3 more)

### Community 24 - "baseline"

Cohesion: 0.25
Nodes (8): additionalProperties, properties, type, type, type, baseline, input, output

### Community 25 - "properties"

Cohesion: 0.25
Nodes (8): $ref, $ref, additionalProperties, properties, type, disable, enable, kind

### Community 27 - "properties"

Cohesion: 0.20
Nodes (10): minimum, type, minimum, type, minimum, type, killed, lived (+2 more)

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
Nodes (4): IsAdult(), T, TestDouble(), TestIsAdult()

### Community 32 - "TestCanPublish"

Cohesion: 0.38
Nodes (5): CanPublish(), ClampScore(), T, TestCanPublish(), TestClampScore()

### Community 33 - "isolation"

Cohesion: 0.33
Nodes (6): oneOf, additionalProperties, properties, type, copy_exclude, isolation

### Community 34 - "enum"

Cohesion: 0.33
Nodes (6): enum, type, progress, auto, off, on

### Community 35 - "properties"

Cohesion: 0.25
Nodes (8): type, properties, command, started_at, summary, oneOf, additionalProperties, type

### Community 36 - "enum"

Cohesion: 0.25
Nodes (8): diff, package, enum, type, mode, value, properties, type

### Community 37 - "exclude"

Cohesion: 0.50
Nodes (4): items, type, type, exclude

### Community 38 - "type"

Cohesion: 0.50
Nodes (4): $ref, type, items, type

### Community 39 - "TestGoCommandEnv"

Cohesion: 0.67
Nodes (3): envValue(), T, TestGoCommandEnv()

### Community 40 - "jsonl-record.schema.json"

Cohesion: 0.33
Nodes (5): additionalProperties, $id, $schema, title, type

### Community 44 - "target"

Cohesion: 0.33
Nodes (6): target, additionalProperties, required, type, mode, value

### Community 45 - "required"

Cohesion: 0.33
Nodes (6): required, command, mutation, started_at, summary, target

### Community 46 - "not_viable"

Cohesion: 0.67
Nodes (3): minimum, type, not_viable

### Community 47 - "timed_out"

Cohesion: 0.67
Nodes (3): timed_out, minimum, type

### Community 48 - "total"

Cohesion: 0.67
Nodes (3): total, minimum, type

## Knowledge Gaps

- **161 isolated node(s):** `$schema`, `$id`, `title`, `description`, `type` (+156 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **2 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions

_Questions this graph is uniquely positioned to answer:_

- **Why does `Candidate` connect `Candidate` to `command.go`, `Record`, `RunConfig`, `MutationKind`, `ExclusionFilter`?**
  _High betweenness centrality (0.079) - this node is a cross-community bridge._
- **Why does `Target` connect `Candidate` to `command.go`, `Record`, `RunConfig`, `config.go`, `discovery.go`, `html_report.go`, `sarif_report.go`?**
  _High betweenness centrality (0.060) - this node is a cross-community bridge._
- **Why does `Record` connect `Record` to `Candidate`, `sarif_report.go`, `RunConfig`, `runCommandInDir`?**
  _High betweenness centrality (0.054) - this node is a cross-community bridge._
- **What connects `$schema`, `$id`, `title` to the rest of the system?**
  _161 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `sample.go` be split into smaller, more focused modules?**
  _Cohesion score 0.06041986687147977 - nodes in this community are weakly interconnected._
- **Should `command.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07973421926910298 - nodes in this community are weakly interconnected._
- **Should `enum` be split into smaller, more focused modules?**
  _Cohesion score 0.04878048780487805 - nodes in this community are weakly interconnected._
