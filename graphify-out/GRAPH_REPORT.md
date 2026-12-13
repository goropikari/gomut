# Graph Report - gomut (2026-12-14)

## Corpus Check

- 69 files · ~32,937 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 4 file(s) not represented in the graph (top: (none) 4)

## Summary

- 806 nodes · 1630 edges · 65 communities (41 shown, 24 thin omitted)
- Extraction: 92% EXTRACTED · 8% INFERRED · 0% AMBIGUOUS · INFERRED: 128 edges (avg confidence: 0.81)
- Token cost: 0 input · 0 output

## Graph Freshness

- Built from commit: `4c0a1df8`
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
- properties
- isolation.go
- MutationKind
- ExclusionFilter
- enum
- progress.go
- Go Mutation Testing
- discovery.go
- sarif_report.go
- required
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
- .executeMutation
- discovery_scope.go
- properties
- enum
- jsonl-record.schema.json
- target
- required
- filter.go
- isolation_test.go
- util_test.go
- lived
- not_viable

## God Nodes (most connected - your core abstractions)

1. `Candidate` - 50 edges
2. `enum` - 24 edges
3. `enum` - 24 edges
4. `Record` - 19 edges
5. `mutationCandidateFromNode()` - 17 edges
6. `RunConfig` - 17 edges
7. `MutationResult` - 15 edges
8. `Summary` - 15 edges
9. `repoRel()` - 15 edges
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

## Communities (65 total, 24 thin omitted)

### Community 0 - "sample.go"

Cohesion: 0.06
Nodes (59): AddBonus(), AdvanceCount(), AlwaysDisabled(), AlwaysEnabled(), ApprovalLabel(), CanPublish(), ClampScore(), ClearFlagBits() (+51 more)

### Community 1 - "Candidate"

Cohesion: 0.15
Nodes (35): ExclusionNotice, DiscoverCandidates(), discoverCandidates(), DiscoverCandidatesWithExclusions(), discoverFileCandidates(), positionCovered(), isLoopBranch(), isNilExpr() (+27 more)

### Community 2 - "command.go"

Cohesion: 0.08
Nodes (26): main(), run(), normalizedTestArgs, consumeFlagValue(), consumeOptionalStringFlag(), containsHelpFlag(), Command, isDiffInvocation() (+18 more)

### Community 3 - "enum"

Cohesion: 0.05
Nodes (41): $defs, mutationKind, mutationKindOrArray, mutationKindOrEmpty, mutationResult, mutationResultOrEmpty, arithmetic_operator, assignment_arithmetic (+33 more)

### Community 4 - "Record"

Cohesion: 0.08
Nodes (35): candidateOutcome, ExecuteMutationFunc, Executor, ExecutorConfig, PrepareMutationRootFunc, ProgressReporter, buildRecord(), NewExecutor() (+27 more)

### Community 5 - "RunConfig"

Cohesion: 0.18
Nodes (12): candidateOutputs, RunConfig, buildCandidateOutputs(), chainCleanup(), isCIEnvironment(), isInteractiveWriter(), openConfiguredOutput(), openJSONLOutput() (+4 more)

### Community 6 - "config.go"

Cohesion: 0.12
Nodes (20): BaselineConfig, Config, ConfigTarget, IsolationConfig, KindConfig, ProgressMode, testRunInputs, yamlStringList (+12 more)

### Community 7 - "runCommandInDir"

Cohesion: 0.09
Nodes (36): diffHunk, TestParseDiffPatch(), DiffFiles(), DiffLineAllowed(), gitRefExists(), NormalizeDiffRange(), ParseDiffPatch(), parseHunkHeader() (+28 more)

### Community 8 - "properties"

Cohesion: 0.15
Nodes (13): minimum, type, minimum, type, killed, not_covered, timed_out, total (+5 more)

### Community 9 - "isolation.go"

Cohesion: 0.21
Nodes (18): copyExcludeMatcher, copyDirectory(), copyExcludeNamePatternMatches(), copyExcludePathPatternMatches(), copyExcludePatternMatches(), copyExcludeTreePatternMatches(), copyFile(), copyRegularFile() (+10 more)

### Community 10 - "MutationKind"

Cohesion: 0.14
Nodes (19): assignMutationSpec, basicLitMutationSpec, binaryMutationSpec, unaryMutationSpec, collectMutationKinds(), findCandidateByKindAndOriginal(), TestDiscoverCandidates(), TestDiscoverCandidatesForCondition() (+11 more)

### Community 11 - "ExclusionFilter"

Cohesion: 0.14
Nodes (13): ExclusionFilter, parsedExclusionFile, candidateNodesAtLine(), commentGroupsContainIgnore(), containsGlob(), directoryBaseMatches(), exclusionPatternMatches(), NewExclusionFilter() (+5 more)

### Community 12 - "enum"

Cohesion: 0.05
Nodes (48): type, arithmetic_operator, assignment_arithmetic, assignment_bitwise, assignment_shift, bitwise_operator, boolean_literal, comparison_operator (+40 more)

### Community 13 - "progress.go"

Cohesion: 0.16
Nodes (6): noopProgressReporter, ProgressConfig, estimateRemaining(), formatProgressLine(), NewProgressReporter(), TestNewProgressReporter()

### Community 15 - "Go Mutation Testing"

Cohesion: 0.11
Nodes (17): Repository Agent Guidance, Gomut Architecture, Mutation Testing Tool Survey, Testing Guidelines, Pull Request Template, Continuous Integration Workflow, Golangci Lint Configuration, Gomut Architecture Layers (+9 more)

### Community 16 - "discovery.go"

Cohesion: 0.18
Nodes (10): appendCoverageBlock(), coveragePath(), listPackages(), modulePath(), packageDirsFromFiles(), packageForDir(), parseCoverageBlock(), readCoverage() (+2 more)

### Community 18 - "sarif_report.go"

Cohesion: 0.25
Nodes (15): buildSARIFLog(), buildSARIFMessage(), mutationKindDescription(), sarifLevelForResult(), sarifArtifactLocation, sarifLocation, sarifLog, sarifMessage (+7 more)

### Community 20 - "required"

Cohesion: 0.18
Nodes (11): additionalProperties, required, type, mutation, file, kind, line, message (+3 more)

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

### Community 53 - ".executeMutation"

Cohesion: 0.19
Nodes (10): ApplyMutation(), resolveSourcePath(), packageGoFiles(), looksLikeNotViable(), trimOutput(), goCommandEnv(), hasBuildVCSFlag(), packageForFile() (+2 more)

### Community 54 - "discovery_scope.go"

Cohesion: 0.24
Nodes (4): isLoggingCall(), isLoggingFunction(), loggingImports(), skipMutationSubtree()

### Community 55 - "properties"

Cohesion: 0.25
Nodes (8): type, properties, command, started_at, summary, oneOf, additionalProperties, type

### Community 56 - "enum"

Cohesion: 0.25
Nodes (8): diff, package, enum, type, mode, value, properties, type

### Community 57 - "jsonl-record.schema.json"

Cohesion: 0.33
Nodes (5): additionalProperties, $id, $schema, title, type

### Community 58 - "target"

Cohesion: 0.33
Nodes (6): target, additionalProperties, required, type, mode, value

### Community 59 - "required"

Cohesion: 0.33
Nodes (6): required, command, mutation, started_at, summary, target

### Community 60 - "filter.go"

Cohesion: 0.50
Nodes (3): ParseMutationResultFilter(), parseMutationResultToken(), TestParseMutationResultFilter()

### Community 63 - "lived"

Cohesion: 0.67
Nodes (3): minimum, type, lived

### Community 64 - "not_viable"

Cohesion: 0.67
Nodes (3): minimum, type, not_viable

## Knowledge Gaps

- **87 isolated node(s):** `arithmetic_operator`, `assignment_arithmetic`, `assignment_bitwise`, `assignment_shift`, `bitwise_operator` (+82 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 230 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **24 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions

_Questions this graph is uniquely positioned to answer:_

- **Why does `runCommandInDir()` connect `runCommandInDir` to `diff_test.go`, `command.go`, `sarif_output_test.go`?**
  _High betweenness centrality (0.035) - this node is a cross-community bridge._
- **What connects `arithmetic_operator`, `assignment_arithmetic`, `assignment_bitwise` to the rest of the system?**
  _87 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `sample.go` be split into smaller, more focused modules?**
  _Cohesion score 0.06041986687147977 - nodes in this community are weakly interconnected._
- **Why does `Candidate` connect `Candidate` to `command.go`, `Record`, `RunConfig`, `MutationKind`, `ExclusionFilter`, `.executeMutation`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
- **Should `Candidate` be split into smaller, more focused modules?**
  _Cohesion score 0.1478129713423831 - nodes in this community are weakly interconnected._
- **Why does `RunConfig` connect `RunConfig` to `Candidate`, `MutationKind`, `Record`, `config.go`?**
  _High betweenness centrality (0.017) - this node is a cross-community bridge._
- **Should `command.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07973421926910298 - nodes in this community are weakly interconnected._
