# Graph Report - gomut (2026-12-14)

## Corpus Check

- 68 files · ~32,573 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 4 file(s) not represented in the graph (top: (none) 4)

## Summary

- 797 nodes · 1620 edges · 52 communities (32 shown, 20 thin omitted)
- Extraction: 92% EXTRACTED · 8% INFERRED · 0% AMBIGUOUS · INFERRED: 126 edges (avg confidence: 0.81)
- Token cost: 0 input · 0 output

## Graph Freshness

- Built from commit: `85c486fa`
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
- discovery.go
- Go Mutation Testing
- html_report.go
- diff_test.go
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

## God Nodes (most connected - your core abstractions)

1. `Candidate` - 50 edges
2. `Target` - 38 edges
3. `enum` - 24 edges
4. `enum` - 24 edges
5. `MutationKind` - 19 edges
6. `Record` - 19 edges
7. `mutationCandidateFromNode()` - 18 edges
8. `RunConfig` - 17 edges
9. `MutationResult` - 15 edges
10. `Summary` - 15 edges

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

## Communities (52 total, 20 thin omitted)

### Community 0 - "sample.go"

Cohesion: 0.06
Nodes (59): AddBonus(), AdvanceCount(), AlwaysDisabled(), AlwaysEnabled(), ApprovalLabel(), CanPublish(), ClampScore(), ClearFlagBits() (+51 more)

### Community 1 - "Candidate"

Cohesion: 0.18
Nodes (31): isImportPathBasicLit(), isLoopBranch(), isNilExpr(), loopControlCandidate(), loopControlReplacement(), mutationAllowedByTarget(), mutationCandidateFromNode(), mutationFromAssignNode() (+23 more)

### Community 2 - "command.go"

Cohesion: 0.08
Nodes (26): main(), run(), normalizedTestArgs, consumeFlagValue(), consumeOptionalStringFlag(), containsHelpFlag(), Command, isDiffInvocation() (+18 more)

### Community 3 - "enum"

Cohesion: 0.05
Nodes (41): $defs, mutationKind, mutationKindOrArray, mutationKindOrEmpty, mutationResult, mutationResultOrEmpty, arithmetic_operator, assignment_arithmetic (+33 more)

### Community 4 - "Record"

Cohesion: 0.15
Nodes (17): candidateOutcome, ExecuteMutationFunc, Executor, ExecutorConfig, PrepareMutationRootFunc, ProgressReporter, buildRecord(), NewExecutor() (+9 more)

### Community 5 - "RunConfig"

Cohesion: 0.13
Nodes (17): candidateOutputs, RunConfig, ApplyMutation(), resolveSourcePath(), buildCandidateOutputs(), chainCleanup(), Runner, isCIEnvironment() (+9 more)

### Community 6 - "config.go"

Cohesion: 0.12
Nodes (20): BaselineConfig, Config, ConfigTarget, IsolationConfig, KindConfig, ProgressMode, testRunInputs, yamlStringList (+12 more)

### Community 7 - "runCommandInDir"

Cohesion: 0.13
Nodes (22): TestCommandRunProgressDisplay(), createConfigFixture(), createNoConfigFixture(), mustReadFile(), TestCommandInitConfig(), TestCommandRunConfig(), writeConfigFixturePackage(), TestCommandRunCoverage() (+14 more)

### Community 8 - "properties"

Cohesion: 0.07
Nodes (32): killed, lived, not_covered, not_viable, timed_out, minimum, type, minimum (+24 more)

### Community 9 - "isolation.go"

Cohesion: 0.19
Nodes (19): copyExcludeMatcher, copyDirectory(), copyExcludeNamePatternMatches(), copyExcludePathPatternMatches(), copyExcludePatternMatches(), copyExcludeTreePatternMatches(), copyFile(), copyRegularFile() (+11 more)

### Community 10 - "MutationKind"

Cohesion: 0.18
Nodes (16): assignMutationSpec, basicLitMutationSpec, binaryMutationSpec, unaryMutationSpec, AllMutationKinds(), allMutationKindStrings(), isKnownMutationKind(), ParseMutationKindFilter() (+8 more)

### Community 11 - "ExclusionFilter"

Cohesion: 0.14
Nodes (13): ExclusionFilter, parsedExclusionFile, candidateNodesAtLine(), commentGroupsContainIgnore(), containsGlob(), directoryBaseMatches(), exclusionPatternMatches(), NewExclusionFilter() (+5 more)

### Community 12 - "enum"

Cohesion: 0.05
Nodes (38): type, arithmetic_operator, assignment_arithmetic, assignment_bitwise, assignment_shift, bitwise_operator, boolean_literal, comparison_operator (+30 more)

### Community 13 - "discovery.go"

Cohesion: 0.11
Nodes (22): ExclusionNotice, appendCoverageBlock(), coveragePath(), discoverCandidates(), DiscoverCandidatesWithExclusions(), discoverFileCandidates(), listPackages(), modulePath() (+14 more)

### Community 15 - "Go Mutation Testing"

Cohesion: 0.11
Nodes (17): Repository Agent Guidance, Gomut Architecture, Mutation Testing Tool Survey, Testing Guidelines, Pull Request Template, Continuous Integration Workflow, Golangci Lint Configuration, Gomut Architecture Layers (+9 more)

### Community 16 - "html_report.go"

Cohesion: 0.20
Nodes (15): buildHTMLReportView(), buildMutationCodeViews(), formatMutationScore(), lineBounds(), loadSource(), mutateLine(), normalizeSourceLines(), renderSourceExcerpt() (+7 more)

### Community 17 - "diff_test.go"

Cohesion: 0.06
Nodes (33): diffHunk, noopProgressReporter, ProgressConfig, TestParseDiffPatch(), DiffFiles(), DiffLineAllowed(), gitRefExists(), NormalizeDiffRange() (+25 more)

### Community 18 - "sarif_report.go"

Cohesion: 0.22
Nodes (16): buildSARIFLog(), buildSARIFMessage(), mutationKindDescription(), sarifLevelForResult(), WriteSARIF(), sarifArtifactLocation, sarifLocation, sarifLog (+8 more)

### Community 20 - "required"

Cohesion: 0.05
Nodes (41): additionalProperties, type, $id, diff, package, enum, type, additionalProperties (+33 more)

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

## Knowledge Gaps

- **87 isolated node(s):** `package`, `diff`, `auto`, `on`, `off` (+82 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 227 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **20 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions

_Questions this graph is uniquely positioned to answer:_

- **Why does `runCommandInDir()` connect `runCommandInDir` to `diff_test.go`, `command.go`, `sarif_output_test.go`?**
  _High betweenness centrality (0.035) - this node is a cross-community bridge._
- **What connects `package`, `diff`, `auto` to the rest of the system?**
  _87 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `sample.go` be split into smaller, more focused modules?**
  _Cohesion score 0.06041986687147977 - nodes in this community are weakly interconnected._
- **Why does `Candidate` connect `Candidate` to `command.go`, `Record`, `RunConfig`, `MutationKind`, `ExclusionFilter`, `discovery.go`, `diff_test.go`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
- **Should `command.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07973421926910298 - nodes in this community are weakly interconnected._
- **Why does `Target` connect `Candidate` to `command.go`, `Record`, `RunConfig`, `config.go`, `discovery.go`, `html_report.go`, `diff_test.go`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._
- **Should `enum` be split into smaller, more focused modules?**
  _Cohesion score 0.04878048780487805 - nodes in this community are weakly interconnected._
