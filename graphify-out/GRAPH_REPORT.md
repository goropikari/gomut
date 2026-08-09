# Graph Report - . (2026-08-09)

## Corpus Check

- Corpus is ~40,470 words - fits in a single context window. You may not need a graph.

## Summary

- 773 nodes · 1516 edges · 44 communities (42 shown, 2 thin omitted)
- Extraction: 91% EXTRACTED · 9% INFERRED · 0% AMBIGUOUS · INFERRED: 133 edges (avg confidence: 0.8)
- Token cost: 0 input · 0 output

## Community Hubs (Navigation)

- Sample Mutations
- Go AST Model
- CLI Runtime
- Mutation Schema
- Mutation Execution
- Candidate Reporting
- Configuration Defaults
- Command Tests
- Mutation Results
- Workspace Isolation
- Mutation Discovery
- Exclusion Filtering
- Mutation Kinds
- Package Discovery
- Progress Reporting
- Project Documentation
- HTML Reporting
- Git Diff Targeting
- SARIF Reporting
- JSON Schema Types
- Config Schema Enums
- Graphify Concepts
- Schema Output Fields
- SARIF Fixtures
- Schema Properties
- Schema References
- JSONL Record Schema
- Mutation Record Contract
- Config Schema
- Target Schema
- Target Values
- Alpha Sample
- Beta Sample
- Isolation Schema
- Progress Schema
- JSONL Schema
- Report Schema
- Exclude Schema
- Reference Schema
- Utility Tests
- Transcription Reference
- Go Module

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

- **Graphify Extraction and Update Pipeline** — codex_skills_graphify_ast_extraction, codex_skills_graphify_semantic_extraction, codex_skills_graphify_incremental_update, codex_skills_graphify_graphify_knowledge_graph [EXTRACTED 1.00]
- **Gomut Quality Workflow** — gomut_testing_practices, gomut_quality_contract, gomut_ci_pipeline, github_pull_request_template_document [INFERRED 0.85]

## Communities (44 total, 2 thin omitted)

### Community 0 - "Sample Mutations"

Cohesion: 0.06
Nodes (60): AddBonus(), AdvanceCount(), AlwaysDisabled(), AlwaysEnabled(), ApprovalLabel(), CanPublish(), ClampScore(), ClearFlagBits() (+52 more)

### Community 1 - "Go AST Model"

Cohesion: 0.18
Nodes (50): AssignStmt, BasicLit, BinaryExpr, BranchStmt, Expr, ExclusionNotice, Ident, IncDecStmt (+42 more)

### Community 2 - "CLI Runtime"

Cohesion: 0.08
Nodes (33): Buffer, Context, main(), run(), normalizedTestArgs, consumeFlagValue(), consumeOptionalStringFlag(), containsHelpFlag() (+25 more)

### Community 3 - "Mutation Schema"

Cohesion: 0.05
Nodes (41): $defs, mutationKind, mutationKindOrArray, mutationKindOrEmpty, mutationResult, mutationResultOrEmpty, arithmetic_operator, assignment_arithmetic (+33 more)

### Community 4 - "Mutation Execution"

Cohesion: 0.14
Nodes (25): candidateOutcome, ExecuteMutationFunc, Executor, ExecutorConfig, PrepareMutationRootFunc, buildRecord(), Context, Duration (+17 more)

### Community 5 - "Candidate Reporting"

Cohesion: 0.12
Nodes (23): candidateOutputs, RunConfig, ApplyMutation(), resolveSourcePath(), Duration, buildCandidateOutputs(), chainCleanup(), File (+15 more)

### Community 6 - "Configuration Defaults"

Cohesion: 0.13
Nodes (20): BaselineConfig, Config, ConfigTarget, IsolationConfig, KindConfig, testRunInputs, yamlStringList, applyConfigTargetMode() (+12 more)

### Community 7 - "Command Tests"

Cohesion: 0.13
Nodes (27): T, TestCommandRunProgressDisplay(), createConfigFixture(), createNoConfigFixture(), T, mustReadFile(), TestCommandRunConfig(), writeConfigFixturePackage() (+19 more)

### Community 8 - "Mutation Results"

Cohesion: 0.07
Nodes (32): killed, lived, not_covered, not_viable, timed_out, minimum, type, minimum (+24 more)

### Community 9 - "Workspace Isolation"

Cohesion: 0.17
Nodes (24): DirEntry, copyExcludeMatcher, copyDirectory(), copyExcludeNamePatternMatches(), copyExcludePathPatternMatches(), copyExcludePatternMatches(), copyExcludeTreePatternMatches(), copyFile() (+16 more)

### Community 10 - "Mutation Discovery"

Cohesion: 0.14
Nodes (23): assignMutationSpec, basicLitMutationSpec, binaryMutationSpec, unaryMutationSpec, collectMutationKinds(), findCandidateByKindAndOriginal(), T, TestDiscoverCandidates() (+15 more)

### Community 11 - "Exclusion Filtering"

Cohesion: 0.14
Nodes (20): CommentGroup, CommentMap, ExclusionFilter, parsedExclusionFile, candidateNodesAtLine(), commentGroupsContainIgnore(), containsGlob(), directoryBaseMatches() (+12 more)

### Community 12 - "Mutation Kinds"

Cohesion: 0.08
Nodes (24): arithmetic_operator, assignment_arithmetic, assignment_bitwise, assignment_shift, bitwise_operator, boolean_literal, comparison_operator, control_flow (+16 more)

### Community 13 - "Package Discovery"

Cohesion: 0.17
Nodes (21): FileMode, appendCoverageBlock(), baselineCoverProfileHash(), baselineCoverProfilePath(), coveragePath(), Context, listPackages(), modulePath() (+13 more)

### Community 14 - "Progress Reporting"

Cohesion: 0.11
Nodes (13): noopProgressReporter, ProgressConfig, ProgressMode, ProgressReporter, parseProgressMode(), estimateRemaining(), formatProgressLine(), Duration (+5 more)

### Community 15 - "Project Documentation"

Cohesion: 0.11
Nodes (20): Repository Agent Guidance, Gomut Architecture, Mutation Testing Tool Survey, Testing Guidelines, Pull Request Template, Continuous Integration Workflow, Golangci Lint Configuration, Gomut Architecture Layers (+12 more)

### Community 16 - "HTML Reporting"

Cohesion: 0.20
Nodes (17): buildHTMLReportView(), buildMutationCodeViews(), formatMutationScore(), Writer, lineBounds(), loadSource(), mutateLine(), normalizeSourceLines() (+9 more)

### Community 17 - "Git Diff Targeting"

Cohesion: 0.28
Nodes (16): diffHunk, TestParseDiffPatch(), DiffFiles(), DiffLineAllowed(), gitRefExists(), Context, NormalizeDiffRange(), ParseDiffPatch() (+8 more)

### Community 18 - "SARIF Reporting"

Cohesion: 0.22
Nodes (17): buildSARIFLog(), buildSARIFMessage(), Writer, mutationKindDescription(), sarifLevelForResult(), WriteSARIF(), sarifArtifactLocation, sarifLocation (+9 more)

### Community 19 - "JSON Schema Types"

Cohesion: 0.14
Nodes (14): type, type, minimum, type, type, properties, type, file (+6 more)

### Community 20 - "Config Schema Enums"

Cohesion: 0.14
Nodes (14): diff, package, enum, type, mode, target, value, additionalProperties (+6 more)

### Community 21 - "Graphify Concepts"

Cohesion: 0.17
Nodes (13): AST Extraction, Persistent Knowledge Graph, Incremental Graph Update, Graph Query Traversal, Graphify Add and Watch Reference, Graphify Export Reference, Graphify Extraction Specification, Graphify GitHub and Merge Reference (+5 more)

### Community 22 - "Schema Output Fields"

Cohesion: 0.17
Nodes (12): type, type, minimum, type, properties, html, jsonl, parallel (+4 more)

### Community 23 - "SARIF Fixtures"

Cohesion: 0.33
Nodes (11): sarifArtifactLocationFixture, sarifLocationFixture, sarifLogFixture, sarifPhysicalLocationFixture, sarifRegionFixture, sarifResultFixture, sarifRunFixture, createSarifFixture() (+3 more)

### Community 24 - "Schema Properties"

Cohesion: 0.25
Nodes (8): additionalProperties, properties, type, type, type, baseline, input, output

### Community 25 - "Schema References"

Cohesion: 0.25
Nodes (8): $ref, $ref, additionalProperties, properties, type, disable, enable, kind

### Community 26 - "JSONL Record Schema"

Cohesion: 0.25
Nodes (8): type, additionalProperties, type, properties, command, mutation, started_at, oneOf

### Community 27 - "Mutation Record Contract"

Cohesion: 0.25
Nodes (8): required, file, kind, line, message, original, replacement, result

### Community 28 - "Config Schema"

Cohesion: 0.29
Nodes (6): additionalProperties, description, $id, $schema, title, type

### Community 29 - "Target Schema"

Cohesion: 0.29
Nodes (7): diff, package, enum, type, mode, all, standard

### Community 30 - "Target Values"

Cohesion: 0.29
Nodes (7): target, value, additionalProperties, allOf, properties, type, type

### Community 31 - "Alpha Sample"

Cohesion: 0.33
Nodes (4): IsAdult(), T, TestDouble(), TestIsAdult()

### Community 32 - "Beta Sample"

Cohesion: 0.38
Nodes (5): CanPublish(), ClampScore(), T, TestCanPublish(), TestClampScore()

### Community 33 - "Isolation Schema"

Cohesion: 0.33
Nodes (6): oneOf, additionalProperties, properties, type, copy_exclude, isolation

### Community 34 - "Progress Schema"

Cohesion: 0.33
Nodes (6): enum, type, progress, auto, off, on

### Community 35 - "JSONL Schema"

Cohesion: 0.33
Nodes (5): additionalProperties, $id, $schema, title, type

### Community 36 - "Report Schema"

Cohesion: 0.33
Nodes (6): required, command, mutation, started_at, summary, target

### Community 37 - "Exclude Schema"

Cohesion: 0.50
Nodes (4): items, type, type, exclude

### Community 38 - "Reference Schema"

Cohesion: 0.50
Nodes (4): $ref, type, items, type

### Community 39 - "Utility Tests"

Cohesion: 0.67
Nodes (3): envValue(), T, TestGoCommandEnv()

## Knowledge Gaps

- **169 isolated node(s):** `$schema`, `$id`, `title`, `description`, `type` (+164 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **2 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions

_Questions this graph is uniquely positioned to answer:_

- **Why does `Candidate` connect `Go AST Model` to `CLI Runtime`, `Mutation Execution`, `Candidate Reporting`, `Mutation Discovery`, `Exclusion Filtering`?**
  _High betweenness centrality (0.077) - this node is a cross-community bridge._
- **Why does `Target` connect `Go AST Model` to `CLI Runtime`, `Mutation Execution`, `Candidate Reporting`, `Configuration Defaults`, `Package Discovery`, `HTML Reporting`?**
  _High betweenness centrality (0.061) - this node is a cross-community bridge._
- **Why does `Record` connect `Mutation Execution` to `Go AST Model`, `Candidate Reporting`, `Command Tests`?**
  _High betweenness centrality (0.061) - this node is a cross-community bridge._
- **What connects `$schema`, `$id`, `title` to the rest of the system?**
  _169 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Sample Mutations` be split into smaller, more focused modules?**
  _Cohesion score 0.06041986687147977 - nodes in this community are weakly interconnected._
- **Should `CLI Runtime` be split into smaller, more focused modules?**
  _Cohesion score 0.08130081300813008 - nodes in this community are weakly interconnected._
- **Should `Mutation Schema` be split into smaller, more focused modules?**
  _Cohesion score 0.04878048780487805 - nodes in this community are weakly interconnected._
