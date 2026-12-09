# Testing

Run everything with `make check` (format, vet, tests, audit, plugin validation) or only the tests with `go test ./...`.

## Levels

| Level | Where | What it proves |
|---|---|---|
| Unit | `internal/<package>/*_test.go` | One package behaves as its requirement says |
| Command | `internal/cli/*_test.go` | The commands the agent uses, end to end through `cli.Main`, including a full lifecycle from `init` to `done` |
| Interface | `internal/ui/server_test.go` | The local web interface: network limits, session code, answers, closing, timeouts |
| Conformance | `internal/conformance` | The project itself: its own SyRS and SRS pass the plugin's checks, every SwR has a proof, the launcher and the hook work, manifests and skills are well formed |

The shipped source is also scanned by `internal/audit` (no outgoing connections, no compiled programs) as part of `go test`.

## How a requirement is proved

Every software requirement in [SRS.md](requirements/SRS.md) needs a row in the table below. A proof is either the name of a Go test or `inspection:<file>` for something a person checks by reading a file. The test `TestEverySoftwareRequirementHasAProof` fails when a requirement has no row, when a named test does not exist, or when a row names a requirement that does not exist. A test that proves a requirement carries a `// SwR-NN` comment where it is written.

## Requirement to proof

| Requirement | Proof |
|---|---|
| SwR-01 | TestBackupRecoversDamagedFile, TestResumeKeepsAnswers |
| SwR-02 | TestResumeKeepsAnswers |
| SwR-03 | TestFullLifecycle |
| SwR-04 | TestPhasesCannotBeSkipped |
| SwR-05 | TestApprovalNeedsAwaitingGateAndQuote |
| SwR-06 | TestPendingMarkerFailsTheGate, TestPendingMarkersBlock |
| SwR-07 | TestAttestationRules |
| SwR-08 | TestClassify |
| SwR-09 | TestBudgetCountsQuestionsNotAssumptions, TestFullLifecycle |
| SwR-10 | TestBudgetCountsQuestionsNotAssumptions |
| SwR-11 | TestQuestionValidation, TestParseValue |
| SwR-12 | TestTechnicalQuestionNeedsAnalogy |
| SwR-13 | TestFullLifecycle |
| SwR-14 | TestI18nOverlayReachesTheInterface |
| SwR-15 | TestSkillsCarryTheGuidance |
| SwR-16 | TestSensitiveDataWarning |
| SwR-17 | TestParseBothStyles |
| SwR-18 | TestLintTraceAndAcceptance, TestLevelSkipIsRejected |
| SwR-19 | TestCoverageAndDescendants |
| SwR-20 | TestLintTraceAndAcceptance |
| SwR-21 | TestTemplatesAreEmbeddedAndHaveFields |
| SwR-22 | TestSkillsCarryTheGuidance |
| SwR-23 | TestEveryChecklistLoads |
| SwR-24 | TestListensOnLoopbackOnly |
| SwR-25 | TestRequestsWithoutSessionCodeAreRejected |
| SwR-26 | TestHostAndOriginChecks |
| SwR-27 | TestSecurityHeaders |
| SwR-28 | TestAnswerAndFinish |
| SwR-29 | TestClosingKeepsAnswers |
| SwR-30 | TestPageNeverOpenedIsReported |
| SwR-31 | TestSwitchToChat |
| SwR-32 | TestFullLifecycle |
| SwR-33 | TestInterfaceFilesAreSelfContained |
| SwR-34 | TestAnswerAndFinish, TestSkillsCarryTheGuidance |
| SwR-35 | TestBoardStatusesAndFinished |
| SwR-36 | TestPendingWhenNoTest |
| SwR-37 | TestRecordValidation |
| SwR-38 | TestFullLifecycle |
| SwR-39 | TestSecretIsReportedByPlaceNeverByValue |
| SwR-40 | TestWhatCannotBeCheckedIsPending |
| SwR-41 | TestPlaceholdersAndEnvAreNotIssues, TestEnvNotIgnoredIsIssue |
| SwR-42 | TestFullLifecycle |
| SwR-43 | TestRenderProducesValidSVGAndPNG, TestLongJumpAndLoop, TestParseErrors |
| SwR-44 | TestTopToBottomAndAccents, TestUnsupportedScriptIsReported |
| SwR-45 | TestDOCXContainsDiagramAndIsWellFormed |
| SwR-46 | TestODTMimetypeFirstAndWellFormed, TestNestedListsInODT |
| SwR-47 | TestMarkdownExportRendersDiagramToImage |
| SwR-48 | TestFallbackToMarkdownKeepsContent |
| SwR-49 | TestWebImagesAreNeverDownloaded |
| SwR-50 | TestScanNetworkFlagsOutgoingCalls, TestShippedSourceMakesNoOutgoingConnections |
| SwR-51 | TestBinaryDetection, TestShippedSourceHasNoBinaries |
| SwR-52 | TestChecksumsDetectTampering |
| SwR-53 | TestTransparencyListsWhatIsWritten, TestVerifyReportsNetworkAndBinaries |
| SwR-54 | TestLauncherBuildsOfflineAndCaches |
| SwR-55 | TestLauncherReportsMissingGo |
| SwR-56 | TestDoctorReportsEnvironment |
| SwR-57 | TestVersionMatchesPluginManifest |
| SwR-58 | TestManifestsAndComponentsAreWellFormed, inspection:Makefile |
| SwR-59 | TestSpeedTargets |
| SwR-60 | TestSessionStartHook, TestHookScriptIsSilentOutsideProject |
| SwR-61 | TestUnknownCommandAndHelp |
| SwR-62 | TestSkillsCarryTheGuidance |
| SwR-63 | TestBoardAndSecurityEndpoints |

## Not covered by automated tests

- The Windows launcher `launcher/ae.cmd` is written but was not run on Windows.
- DOCX and ODT files are checked for well-formed structure, not opened in Word or LibreOffice.
- `claude plugin validate .` needs the Claude Code CLI and runs through `make validate`; CI runs it only when the CLI is available.
- The agent's own behaviour (whether it follows the skills) cannot be unit tested; the skills are kept short and the gates in the helper refuse the steps that must not be skipped.
