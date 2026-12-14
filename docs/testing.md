# Testing

Run everything with `make check` (format, vet, tests, audit, plugin validation) or only the tests with `go test ./...`.

## Levels

| Level | Where | What it proves |
|---|---|---|
| Unit | `internal/<package>/*_test.go` | One package behaves as its requirement says |
| Command | `internal/cli/*_test.go` | The commands the agent uses, end to end through `cli.Main`, including a full lifecycle from `init` to `done` |
| Conformance | `internal/conformance` | The project itself: its own SyRS and SRS pass the plugin's checks, every SwR has a proof, the launcher and the hook work, manifests and skills are well formed |

The shipped source is also scanned by `internal/audit` (no outgoing connections, no compiled programs) as part of `go test`.

## How a requirement is proved

Every software requirement in [SRS.md](requirements/SRS.md) needs a row in the table below. A proof is either the name of a Go test or `inspection:<file>` for something a person checks by reading a file. The test `TestEverySoftwareRequirementHasAProof` fails when a requirement has no row, when a named test does not exist, or when a row names a requirement that does not exist. A test that proves a requirement carries a `// SwR-NNN` comment where it is written.

## Requirement to proof

| Requirement | Proof |
|---|---|
| SwR-001 | TestCoreDoesNotDependOnThePlatform |
| SwR-002 | TestCheckSourceOnlyScript |
| SwR-003 | TestGoModHasNoDependencies |
| SwR-004 | TestDoctorReportsEnvironment, TestDoctorInstallNeedsApproval |
| SwR-005 | TestDoctorInstallNeedsApproval |
| SwR-006 | TestLanguageComesFirst |
| SwR-007 | inspection:skills/assistantengineer/SKILL.md |
| SwR-008 | TestInitialPhasesAndLockedOpen |
| SwR-009 | TestInitialPhasesAndLockedOpen |
| SwR-010 | TestCheckRecordsGateAndListsFailures, TestAttestationRules |
| SwR-011 | TestCheckRecordsGateAndListsFailures |
| SwR-012 | TestApproveNeedsPassedListAndAskedQuestion, TestApprovalNeedsAwaitingGateAndQuote |
| SwR-013 | TestApproveNeedsPassedListAndAskedQuestion |
| SwR-014 | TestSensitiveDataWarning, TestClassifyCombinations |
| SwR-015 | TestStRSNeedsConfirmedSize |
| SwR-016 | TestLimitReachedKeepsDoubtsAsAssumptions |
| SwR-017 | TestLimitReachedKeepsDoubtsAsAssumptions |
| SwR-018 | TestShortAnswerAtMost200Characters |
| SwR-019 | TestTechnicalQuestionNeedsAnalogy |
| SwR-020 | TestProposalWithoutCrucialMarkBecomesAssumption |
| SwR-021 | TestDelegatedAnswersAndCorrections |
| SwR-022 | TestDelegatedAnswersAndCorrections |
| SwR-023 | TestQuestionValidation, inspection:skills/interview/SKILL.md |
| SwR-024 | TestProgressInAMediumProject |
| SwR-025 | TestBackupRecoversDamagedFile |
| SwR-026 | TestResumeAtTheCurrentQuestion |
| SwR-027 | TestStateSchemaHasTheDocumentedFields |
| SwR-028 | TestDamagedStateIsRestoredFromBackup |
| SwR-029 | TestGenerateNeedsTheApprovedPreviousPhase |
| SwR-030 | TestDecisionNeedsAnOutcomeForEachOption |
| SwR-031 | TestPendingMarkerFailsTheGate |
| SwR-032 | TestCoverageAndDescendants |
| SwR-033 | TestLintTraceAndAcceptance |
| SwR-034 | TestReferenceNeedsPermission |
| SwR-035 | TestLintTraceAndAcceptance |
| SwR-036 | TestPersonalDataIsFlaggedAndWarned |
| SwR-037 | TestPrivacyPointsCannotBeSkippedWithPersonalData |
| SwR-038 | TestContextAndBuildNeedFourApprovals |
| SwR-039 | TestLintTraceAndAcceptance |
| SwR-040 | TestPendingWhenNoTest, TestEverySoftwareRequirementNeedsATest |
| SwR-041 | TestBoardStatusesAndFinished, TestMixedTestsOfOneRequirementFail |
| SwR-042 | TestBoardStatusesAndFinished, TestDoneNamesTheUnmetRequirements |
| SwR-043 | TestRecordValidation, TestFailedResultNeedsAPlainExplanation |
| SwR-044 | TestFullLifecycle |
| SwR-045 | TestSummaryHasOneLinePerNeed, TestBoardSummaryHasOneLinePerNeed |
| SwR-046 | TestExportDefaultsToDocxAndAsksForTheFormat |
| SwR-047 | TestFourDiagramTypes |
| SwR-048 | TestDOCXContainsDiagramAndIsWellFormed, TestODTMimetypeFirstAndWellFormed |
| SwR-049 | TestExportKeepsDiagramsWhateverTheChannel |
| SwR-050 | TestExportFallbackWarnsAndLeavesTheStateAlone |
| SwR-054 | TestShippedSourceMakesNoOutgoingConnections, TestScanNetworkFlagsOutgoingCalls |
| SwR-055 | TestPathsOutsideTheProjectAreRefused |
| SwR-056 | TestTransparencyListsWhatIsWritten, TestTransparencyCreatesNothing |
| SwR-057 | TestVerifyReportsNetworkAndBinaries |
| SwR-058 | TestManifestsAndComponentsAreWellFormed, TestContinuousIntegrationBlocksOnTheSecurityTests |
| SwR-059 | TestSecurityStatementHasItsThreeSections |
| SwR-060 | TestManifestsAndComponentsAreWellFormed, TestPluginManifestDeclaresNoNetwork |
| SwR-061 | TestInternalErrorsAndPanicsExitWithSix |
| SwR-062 | TestTestsJSONMatchesTheProofTable |
| SwR-063 | TestStatePerformance |
| SwR-065 | TestLargeDocumentsAreFast |
| SwR-066 | TestUserMessagesNeverAskForTerminalCommands |
| SwR-073 | TestBoardStatusesAndFinished, TestFullLifecycle |
| SwR-074 | TestWhatCannotBeCheckedIsPending |
| SwR-075 | TestSecretIsReportedByPlaceNeverByValue |
| SwR-076 | TestUnreadableBinaryAndHugeFilesArePendingNeverCovered |
| SwR-078 | TestDoneNeedsALinterOrARecordedRefusal |
| SwR-079 | TestCITemplateHasCacheSlotConcurrencyAndLint |
| SwR-080 | TestReadmeIsWrittenFromTheApprovedDocuments, TestReadmeNeedsApprovedDocuments, TestReadmeTitleAndLinksInConformance |
| SwR-081 | TestQueueAndNextRoundTrip |
| SwR-082 | TestSizeQuestionsDoNotCountAgainstTheBudget, TestContentQuestionsNeedConfirmedSize, TestAnswerBeforeSizeIsNotABudgetError, TestOnlyTheSixSizingIDsAreFree, TestOldProjectBlockedByTheBugIsReleasedButNotBeyond, TestConfirmSizeRecordsWhen |
| SwR-083 | TestRefusalsCarryFix |
| SwR-084 | TestFolderName, TestInitCreatesSnakeCaseFolder |
| SwR-085 | TestStatusListsProjectsInSubfolders |
| SwR-086 | TestOnlyStartIsExposed |
| SwR-087 | TestGuidanceCarriesTheNewRules |
| SwR-088 | TestTemplatesHaveNoApprovalFields, TestLintRejectsToBeApproved |
| SwR-089 | TestRequestDoesNotSendTheUserToTheFile |
| SwR-090 | TestCodexManifestsAreWellFormed |
| SwR-091 | TestGuidanceIsHostNeutral, TestSessionStartHookNamesTheLauncher |
| SwR-092 | TestLauncherBuildsInsideTheProject |
| SwR-093 | TestCodexHookFileAndScript |
| SwR-094 | TestParseCompactFormatIsShorterThanJSON, TestParseReportsEveryProblem |
| SwR-095 | TestQuestionsAddListShowUpdateArchive |
| SwR-096 | TestStoreWritesAtomicallyAndKeepsABackup, TestStoreRecoversFromDamage, TestReadingTheStoreChangesNothing, TestQuestionsRepairCommand |
| SwR-097 | TestFollowupRoundsDoNotCountAgainstTheLimit, TestQueueCommandIsRetired, TestQuestionsAddRefusesAndCountsAttempts |
| SwR-098 | TestEveryQuestionTypeHasATemplate |
| SwR-099 | TestPageShellHasNoInlineCodeAndTextsAreSafe |
| SwR-100 | TestOnlyTheUIPackageMayListenOnTheLoopback, TestUIPackageStillCannotReachOut, TestListensOnLoopbackAndWritesAPrivateInfoFile |
| SwR-101 | TestTokenIsOneTimeAndBecomesACookie, TestRequestChecks |
| SwR-102 | TestAnswerAndSubmitFlow, TestPublishWithAPageReturnsTheLink |
| SwR-103 | TestThemeIsKeptInTheProject |
| SwR-104 | TestStopsWhenIdleOrFinished |
| SwR-105 | TestTextsAreValidated, TestUITexts |
| SwR-106 | TestAnswerLines, TestPublishAnswersAndRead |
| SwR-107 | TestStopHook, TestPublishOneRoundAtATime |
| SwR-108 | TestChannelNoticeIsFixedAndSentOnce |

## Not covered by automated tests

- The Windows launcher `launcher/ae.cmd` is written but was not run on Windows.
- DOCX and ODT files are checked for well-formed structure, not opened in Word or LibreOffice.
- `claude plugin validate .` needs the Claude Code CLI and runs through `make validate`; CI runs it only when the CLI is available.
- The agent's own behaviour (whether it follows the skills) cannot be unit tested; the skills are kept short and the gates in the helper refuse the steps that must not be skipped.
