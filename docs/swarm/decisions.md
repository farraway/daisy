# The swarm's decisions

Each file in [decisions/](decisions/) records one choice the swarm's contract, [docs/swarm.md](../swarm.md), made, and the alternative it passed over. The files are numbered in the order the choices were taken; numbers 1–139 were the items of the contract's former section 14 until 2026-11-16 and keep those numbers, so "item N" in older text is decision N. A decision is in force unless a later one amends or supersedes it; the table below says which. To add one, take the next number, as docs/swarm.md's "Changing this document" describes.

Status: *in force* is a decision no later one changes; *amended by* names the later decisions that change part of it, the rest standing; *superseded* means a later decision replaced it; *amends* marks a decision whose change to earlier ones is itself the record in force for that point.

| N | Decision | Status |
|---|---|---|
| 1 | [Why build, and the one merging configuration](decisions/0001-why-build-and-the-one-merging-configuration.md) | in force |
| 2 | [Two conversations, one per surface](decisions/0002-two-conversations-one-per-surface.md) | in force |
| 3 | [Several pull requests per issue, one per slice](decisions/0003-several-pull-requests-per-issue-one-per-slice.md) | in force |
| 4 | [Configurable gates](decisions/0004-configurable-gates.md) | in force |
| 5 | [`budget`](decisions/0005-budget.md) | amended by [170](decisions/0170-capacity.md) |
| 6 | [Additions to `swarm.json`](decisions/0006-additions-to-swarm-json.md) | in force |
| 7 | [Every declared repository is `<owner>`'s, at its `origin`](decisions/0007-every-declared-repository-is-owners-at-its-origin.md) | in force |
| 8 | [Additions to `<state>`](decisions/0008-additions-to-state.md) | in force |
| 9 | [Eight labels: `swarm:approved`](decisions/0009-eight-labels-swarm-approved.md) | in force |
| 10 | [The fast lane](decisions/0010-the-fast-lane.md) | in force |
| 11 | [The trigger rule, read per role](decisions/0011-the-trigger-rule-read-per-role.md) | in force |
| 12 | [Trusted logins](decisions/0012-trusted-logins.md) | in force |
| 13 | [The `reconciler` marker role](decisions/0013-the-reconciler-marker-role.md) | in force |
| 14 | [Sequential reviewers, each blind to the other on the head](decisions/0014-sequential-reviewers-each-blind-to-the-other-on-the-head.md) | amended by [78](decisions/0078-the-pass-does-not-wait-the-pair-in-one-pass.md), [163](decisions/0163-the-sympathetic-reviewer-after-the-adversary-approves.md) |
| 15 | [Severity per finding](decisions/0015-severity-per-finding.md) | amended by [168](decisions/0168-a-delta-review.md), [171](decisions/0171-review-by-risk-with-an-end.md), [172](decisions/0172-an-approval-accounts-for-its-slice.md) |
| 16 | [The plan's form](decisions/0016-the-plans-form.md) | in force |
| 17 | [Recently closed issues in the batch prompt](decisions/0017-recently-closed-issues-in-the-batch-prompt.md) | in force |
| 18 | [Output conventions](decisions/0018-output-conventions.md) | in force |
| 19 | [Host-side git works in a bare mirror under `<state>`](decisions/0019-host-side-git-works-in-a-bare-mirror-under-state.md) | in force |
| 20 | [No history rewrites; base drift](decisions/0020-no-history-rewrites-base-drift.md) | amended by [81](decisions/0081-conflicts-handled-by-the-swarm.md) |
| 21 | [Protected paths](decisions/0021-protected-paths.md) | in force |
| 22 | [Swarm faults are not failures of the work](decisions/0022-swarm-faults-are-not-failures-of-the-work.md) | in force |
| 23 | [The member image is a base; Daisy runs the product's check](decisions/0023-the-member-image-is-a-base-daisy-runs-the-products-check.md) | in force |
| 24 | [The container](decisions/0024-the-container.md) | amended by [158](decisions/0158-the-jobs-workspace-is-the-memory.md), [159](decisions/0159-one-folder-per-run-and-the-builder-plan.md), [170](decisions/0170-capacity.md) |
| 25 | [An `env` credential reaches the container through `--env-file /dev/stdin`](decisions/0025-an-env-credential-reaches-the-container-through-env-file-dev.md) | in force |
| 26 | [The wall clock is `apply`'s, not `--stop-timeout`'s](decisions/0026-the-wall-clock-is-applys-not-stop-timeouts.md) | amended by [170](decisions/0170-capacity.md) |
| 27 | [Two prompt files](decisions/0027-two-prompt-files.md) | in force |
| 28 | [Measurement](decisions/0028-measurement.md) | in force |
| 29 | [The verdict in the body](decisions/0029-the-verdict-in-the-body.md) | in force |
| 30 | [Adapter additions](decisions/0030-adapter-additions.md) | in force |
| 31 | [`status` runs under a widened `ReadOnly`](decisions/0031-status-runs-under-a-widened-readonly.md) | in force |
| 32 | [The lock is a new `Ops.FS().Lock`](decisions/0032-the-lock-is-a-new-ops-fs-lock.md) | in force |
| 33 | [Paused, `apply` still collects](decisions/0033-paused-apply-still-collects.md) | in force |
| 34 | [The round limit is set by the reviewer's collection](decisions/0034-the-round-limit-is-set-by-the-reviewers-collection.md) | in force |
| 35 | [A timer in `Ops`](decisions/0035-a-timer-in-ops.md) | in force |
| 36 | [Readiness warnings at `init`](decisions/0036-readiness-warnings-at-init.md) | in force |
| 37 | [The docs test admits the five agreed verbs](decisions/0037-the-docs-test-admits-the-five-agreed-verbs.md) | in force |
| 38 | [Limits kept from the plan](decisions/0038-limits-kept-from-the-plan.md) | in force |
| 39 | [Deliberate omissions and small refinements](decisions/0039-deliberate-omissions-and-small-refinements.md) | in force |
| 40 | [Two credential kinds, and login slots](decisions/0040-two-credential-kinds-and-login-slots.md) | in force |
| 41 | [The mount principle and the entrypoint](decisions/0041-the-mount-principle-and-the-entrypoint.md) | in force |
| 42 | [The secret check and the run's credential](decisions/0042-the-secret-check-and-the-runs-credential.md) | in force |
| 43 | [The stage on the pull request too](decisions/0043-the-stage-on-the-pull-request-too.md) | in force |
| 44 | [The prompt files are verified, and nested headings shifted](decisions/0044-the-prompt-files-are-verified-and-nested-headings-shifted.md) | in force |
| 45 | ["Not established:"](decisions/0045-not-established.md) | in force |
| 46 | [Hardening found reviewing revision 3's first half](decisions/0046-hardening-found-reviewing-revision-3s-first-half.md) | in force |
| 47 | [The swarm's own forge account](decisions/0047-the-swarms-own-forge-account.md) | amended by [67](decisions/0067-the-maintainers-verbs.md) |
| 48 | [A board as a view](decisions/0048-a-board-as-a-view.md) | in force |
| 49 | [One job across repositories](decisions/0049-one-job-across-repositories.md) | in force |
| 50 | [Labels across repositories](decisions/0050-labels-across-repositories.md) | in force |
| 51 | [Dependency order and pins](decisions/0051-dependency-order-and-pins.md) | amended by [169](decisions/0169-integration-control.md) |
| 52 | [Every role names its model; the commit's author and co-author are declared](decisions/0052-every-role-names-its-model-the-commits-author-and-co-author.md) | amended by [176](decisions/0176-the-co-author-is-the-models.md) |
| 53 | [The forge seam, as first built](decisions/0053-the-forge-seam-as-first-built.md) | in force |
| 54 | [`init`'s smaller choices, as first built](decisions/0054-inits-smaller-choices-as-first-built.md) | in force |
| 55 | [The round limit returns the issue to the architect, then blocks it](decisions/0055-the-round-limit-returns-the-issue-to-the-architect-then.md) | in force |
| 56 | [The architect's plan is a standard Daisy plan](decisions/0056-the-architects-plan-is-a-standard-daisy-plan.md) | in force |
| 57 | [The brief](decisions/0057-the-brief.md) | in force |
| 58 | [The meta loop's data contract](decisions/0058-the-meta-loops-data-contract.md) | in force |
| 59 | [Diagrams](decisions/0059-diagrams.md) | in force |
| 60 | [The forge seam completed, and `status`](decisions/0060-the-forge-seam-completed-and-status.md) | amended by [90](decisions/0090-rounds-briefs-and-the-forge.md) |
| 61 | [The provider and runner seams and `apply`, as first built](decisions/0061-the-provider-and-runner-seams-and-apply-as-first-built.md) | amended by [87](decisions/0087-grok-sees-only-its-working-folder.md), [107](decisions/0107-members-read-pushed-content-as-built.md) |
| 62 | [The lifecycle and the verbs, as first built](decisions/0062-the-lifecycle-and-the-verbs-as-first-built.md) | amended by [170](decisions/0170-capacity.md) |
| 63 | [The adversary's fail-against-base check is bounded](decisions/0063-the-adversarys-fail-against-base-check-is-bounded.md) | amended by [168](decisions/0168-a-delta-review.md), [171](decisions/0171-review-by-risk-with-an-end.md) |
| 64 | [`status` counts the maintainer's corrections](decisions/0064-status-counts-the-maintainers-corrections.md) | in force |
| 65 | [The spec read against the code first built](decisions/0065-the-spec-read-against-the-code-first-built.md) | in force |
| 66 | [Forge milestones mirror the briefs](decisions/0066-forge-milestones-mirror-the-briefs.md) | in force |
| 67 | [The maintainer's verbs](decisions/0067-the-maintainers-verbs.md) | amends [47](decisions/0047-the-swarms-own-forge-account.md) |
| 68 | [Review until a pass finds nothing real](decisions/0068-review-until-a-pass-finds-nothing-real.md) | in force |
| 69 | [The review's second pass](decisions/0069-the-reviews-second-pass.md) | in force |
| 70 | [The review's third pass](decisions/0070-the-reviews-third-pass.md) | in force |
| 71 | [The review's fourth pass](decisions/0071-the-reviews-fourth-pass.md) | in force |
| 72 | [The review's fifth pass](decisions/0072-the-reviews-fifth-pass.md) | in force |
| 73 | [The maintainer's labels](decisions/0073-the-maintainers-labels.md) | in force |
| 74 | [The label vocabulary](decisions/0074-the-label-vocabulary.md) | in force |
| 75 | [A merged pull request is recognised by its title when the forge has deleted its branch](decisions/0075-a-merged-pull-request-is-recognised-by-its-title-when-the.md) | in force |
| 76 | [The gate note, and an answer without a commit](decisions/0076-the-gate-note-and-an-answer-without-a-commit.md) | in force |
| 77 | [The review prompt is compacted](decisions/0077-the-review-prompt-is-compacted.md) | in force |
| 78 | [The pass does not wait; the pair in one pass](decisions/0078-the-pass-does-not-wait-the-pair-in-one-pass.md) | amended by [163](decisions/0163-the-sympathetic-reviewer-after-the-adversary-approves.md) |
| 79 | [The research wiki](decisions/0079-the-research-wiki.md) | in force |
| 80 | [Gates by job class](decisions/0080-gates-by-job-class.md) | in force |
| 81 | [Conflicts handled by the swarm](decisions/0081-conflicts-handled-by-the-swarm.md) | amended by [169](decisions/0169-integration-control.md) |
| 82 | [A third provider: `xai`, the `grok` CLI](decisions/0082-a-third-provider-xai-the-grok-cli.md) | in force |
| 83 | [The swarm's own repository: issues, briefs and notes in `<owner>/swarm-<name>`](decisions/0083-the-swarms-own-repository-issues-briefs-and-notes-in-owner.md) | in force |
| 84 | [The adversary's third rollback exception: behaviour-preserving changes](decisions/0084-the-adversarys-third-rollback-exception-behaviour-preserving.md) | in force |
| 85 | [The `xai` login slot](decisions/0085-the-xai-login-slot.md) | in force |
| 86 | [The collection's kept lines](decisions/0086-the-collections-kept-lines.md) | in force |
| 87 | [`grok` sees only its working folder](decisions/0087-grok-sees-only-its-working-folder.md) | amended by [158](decisions/0158-the-jobs-workspace-is-the-memory.md), [159](decisions/0159-one-folder-per-run-and-the-builder-plan.md) |
| 88 | [The launch and the notes](decisions/0088-the-launch-and-the-notes.md) | in force |
| 89 | [The pass and the gates](decisions/0089-the-pass-and-the-gates.md) | amended by [170](decisions/0170-capacity.md) |
| 90 | [Rounds, briefs and the forge](decisions/0090-rounds-briefs-and-the-forge.md) | amends [60](decisions/0060-the-forge-seam-completed-and-status.md) |
| 91 | [The maintainer's verbs and `status`](decisions/0091-the-maintainers-verbs-and-status.md) | in force |
| 92 | [The configuration](decisions/0092-the-configuration.md) | in force |
| 93 | [The collection and the merge step](decisions/0093-the-collection-and-the-merge-step.md) | amended by [169](decisions/0169-integration-control.md) |
| 94 | [Whose pull requests count, and when the owner proposes](decisions/0094-whose-pull-requests-count-and-when-the-owner-proposes.md) | in force |
| 95 | [The prompts](decisions/0095-the-prompts.md) | in force |
| 96 | [The configuration and the unit](decisions/0096-the-configuration-and-the-unit.md) | in force |
| 97 | [The swarm repository is the swarm's root](decisions/0097-the-swarm-repository-is-the-swarms-root.md) | in force |
| 98 | [Product repositories by forge name](decisions/0098-product-repositories-by-forge-name.md) | in force |
| 99 | [Members read pushed content only](decisions/0099-members-read-pushed-content-only.md) | in force |
| 100 | [The configuration from the clone, and Drift](decisions/0100-the-configuration-from-the-clone-and-drift.md) | in force |
| 101 | [The secrets in `<state>/env`](decisions/0101-the-secrets-in-state-env.md) | in force |
| 102 | [`repos/<name>.md`](decisions/0102-repos-name-md.md) | amended by [167](decisions/0167-the-system-prompt-stable-blocks-first.md) |
| 103 | [`init` creates and seeds the swarm repository](decisions/0103-init-creates-and-seeds-the-swarm-repository.md) | in force |
| 104 | [Moving a swarm by hand](decisions/0104-moving-a-swarm-by-hand.md) | in force |
| 105 | [Finding the swarm and its secrets, as built](decisions/0105-finding-the-swarm-and-its-secrets-as-built.md) | in force |
| 106 | [Product repositories by forge name, as built](decisions/0106-product-repositories-by-forge-name-as-built.md) | in force |
| 107 | [Members read pushed content, as built](decisions/0107-members-read-pushed-content-as-built.md) | amends [61](decisions/0061-the-provider-and-runner-seams-and-apply-as-first-built.md) |
| 108 | [The swarm's notes about each repository, and Drift, as built](decisions/0108-the-swarms-notes-about-each-repository-and-drift-as-built.md) | amended by [167](decisions/0167-the-system-prompt-stable-blocks-first.md) |
| 109 | [`init` creates and seeds the swarm repository](decisions/0109-init-creates-and-seeds-the-swarm-repository.md) | in force |
| 110 | [An unset secret is written commented out](decisions/0110-an-unset-secret-is-written-commented-out.md) | in force |
| 111 | [`init` learns a self-hosted forge's API address](decisions/0111-init-learns-a-self-hosted-forges-api-address.md) | in force |
| 112 | [The workspace layout retired](decisions/0112-the-workspace-layout-retired.md) | in force |
| 113 | [Documentation is a duty of the roles, and the default persona prompts lose their copies of the Task text](decisions/0113-documentation-is-a-duty-of-the-roles-and-the-default-persona.md) | in force |
| 114 | [A path gone from a member's `.git` mid-check is skipped, and a member's clone has no automatic maintenance](decisions/0114-a-path-gone-from-a-members-git-mid-check-is-skipped-and-a.md) | in force |
| 115 | [The architect revising with the pull request open sees its head](decisions/0115-the-architect-revising-with-the-pull-request-open-sees-its.md) | in force |
| 116 | [The architect and the worker read Daisy's praxis and testing skill](decisions/0116-the-architect-and-the-worker-read-daisys-praxis-and-testing.md) | amended by [167](decisions/0167-the-system-prompt-stable-blocks-first.md) |
| 117 | [`swarm prompt build` reseeds the prompts from the defaults](decisions/0117-swarm-prompt-build-reseeds-the-prompts-from-the-defaults.md) | in force |
| 118 | [Each run is recorded: a journal in the swarm repository and a row in a home's metrics CSV](decisions/0118-each-run-is-recorded-a-journal-in-the-swarm-repository-and-a.md) | amended by [125](decisions/0125-backfilling-the-metrics-of-runs-collected-before-item-118.md), [140](decisions/0140-every-providers-input-count-holds-its-cache.md), [152](decisions/0152-every-model-in-use-priced-from-its-providers-page.md) |
| 119 | [Reconcile's loose ends](decisions/0119-reconciles-loose-ends.md) | in force |
| 120 | [Declare, forge and runner loose ends](decisions/0120-declare-forge-and-runner-loose-ends.md) | in force |
| 121 | [A merge reads the head's checks first](decisions/0121-a-merge-reads-the-heads-checks-first.md) | in force |
| 122 | [A dependency step and the swarm's cache](decisions/0122-a-dependency-step-and-the-swarms-cache.md) | amended by [160](decisions/0160-one-declared-check-environment.md) |
| 123 | [The default persona prompts take the general rules](decisions/0123-the-default-persona-prompts-take-the-general-rules.md) | in force |
| 124 | [The reading list comes from `resources`](decisions/0124-the-reading-list-comes-from-resources.md) | in force |
| 125 | [Backfilling the metrics of runs collected before item 118](decisions/0125-backfilling-the-metrics-of-runs-collected-before-item-118.md) | amends [118](decisions/0118-each-run-is-recorded-a-journal-in-the-swarm-repository-and-a.md) |
| 126 | [The pull requests on the issue](decisions/0126-the-pull-requests-on-the-issue.md) | in force |
| 127 | [Notes that conflict are rebased](decisions/0127-notes-that-conflict-are-rebased.md) | in force |
| 128 | [A ruling re-opens a plan](decisions/0128-a-ruling-re-opens-a-plan.md) | in force |
| 129 | [`gpt-6.1-sol` priced, its cached input apart](decisions/0129-gpt-6-1-sol-priced-its-cached-input-apart.md) | amended by [140](decisions/0140-every-providers-input-count-holds-its-cache.md), [152](decisions/0152-every-model-in-use-priced-from-its-providers-page.md) |
| 130 | [`swarm:question`](decisions/0130-swarm-question.md) | in force |
| 131 | [The comment commands](decisions/0131-the-comment-commands.md) | in force |
| 132 | [The maintainer's word](decisions/0132-the-maintainers-word.md) | amended by [191](decisions/0191-a-plans-correction-is-a-numbered-amendment.md) |
| 133 | [The connect's read helpers](decisions/0133-the-connects-read-helpers.md) | in force |
| 134 | [A product's test services beside its check](decisions/0134-a-products-test-services-beside-its-check.md) | amended by [160](decisions/0160-one-declared-check-environment.md) |
| 135 | [The owner's hold released by its issues](decisions/0135-the-owners-hold-released-by-its-issues.md) | amended by [169](decisions/0169-integration-control.md) |
| 136 | [Notify, not poll](decisions/0136-notify-not-poll.md) | in force |
| 137 | [Restart onto a new build when idle](decisions/0137-restart-onto-a-new-build-when-idle.md) | amended by [170](decisions/0170-capacity.md) |
| 138 | [Re-plan on request](decisions/0138-re-plan-on-request.md) | amended by [191](decisions/0191-a-plans-correction-is-a-numbered-amendment.md) |
| 139 | [Written authorities for a connected agent](decisions/0139-written-authorities-for-a-connected-agent.md) | in force |
| 140 | [Every provider's input count holds its cache](decisions/0140-every-providers-input-count-holds-its-cache.md) | amended by [152](decisions/0152-every-model-in-use-priced-from-its-providers-page.md) |
| 141 | [Reverts counted from the mirrors](decisions/0141-reverts-counted-from-the-mirrors.md) | amended by [156](decisions/0156-a-scorecard-per-merged-slice.md) |
| 142 | [A review's effect read from the runs](decisions/0142-a-reviews-effect-read-from-the-runs.md) | in force |
| 143 | [The connect briefing as one report](decisions/0143-the-connect-briefing-as-one-report.md) | in force |
| 144 | [A recurring finding asks for a check](decisions/0144-a-recurring-finding-asks-for-a-check.md) | amended by [171](decisions/0171-review-by-risk-with-an-end.md) |
| 145 | [A merge with no check is warned of](decisions/0145-a-merge-with-no-check-is-warned-of.md) | in force |
| 146 | [The lifecycle is explored](decisions/0146-the-lifecycle-is-explored.md) | in force |
| 147 | [Screenshots reach the pull request and the reviewers](decisions/0147-screenshots-reach-the-pull-request-and-the-reviewers.md) | in force |
| 148 | [A text cut on the forge reaches the member whole](decisions/0148-a-text-cut-on-the-forge-reaches-the-member-whole.md) | amended by [149](decisions/0149-daisy-reads-a-text-it-cut-whole.md), [158](decisions/0158-the-jobs-workspace-is-the-memory.md) |
| 149 | [Daisy reads a text it cut whole](decisions/0149-daisy-reads-a-text-it-cut-whole.md) | amended by [158](decisions/0158-the-jobs-workspace-is-the-memory.md) |
| 150 | [A long text is posted whole](decisions/0150-a-long-text-is-posted-whole.md) | in force |
| 151 | [A QA run after merges](decisions/0151-a-qa-run-after-merges.md) | in force |
| 152 | [Every model in use priced from its provider's page](decisions/0152-every-model-in-use-priced-from-its-providers-page.md) | amends [118](decisions/0118-each-run-is-recorded-a-journal-in-the-swarm-repository-and-a.md), [129](decisions/0129-gpt-6-1-sol-priced-its-cached-input-apart.md), [140](decisions/0140-every-providers-input-count-holds-its-cache.md) |
| 153 | [A cause on every member stop](decisions/0153-a-cause-on-every-member-stop.md) | in force |
| 154 | [Daisy's own stops carry a cause, and `unblock` retags one](decisions/0154-daisys-own-stops-carry-a-cause.md) | in force |
| 155 | [Interventions recorded: `--type` on the maintainer's verbs, and `swarm intervene`](decisions/0155-interventions-recorded.md) | in force |
| 156 | [A scorecard per merged slice, computed when read](decisions/0156-a-scorecard-per-merged-slice.md) | amended by [157](decisions/0157-the-scorecard-window-ends-at-until.md), [165](decisions/0165-a-configuration-hash.md), [171](decisions/0171-review-by-risk-with-an-end.md) |
| 157 | [The scorecard's window ends at `--until`](decisions/0157-the-scorecard-window-ends-at-until.md) | amends [156](decisions/0156-a-scorecard-per-merged-slice.md) |
| 158 | [The job's workspace is the memory](decisions/0158-the-jobs-workspace-is-the-memory.md) | amended by [159](decisions/0159-one-folder-per-run-and-the-builder-plan.md), [191](decisions/0191-a-plans-correction-is-a-numbered-amendment.md) |
| 159 | [One folder per run, `/job`, and the builder plan](decisions/0159-one-folder-per-run-and-the-builder-plan.md) | amended by [160](decisions/0160-one-declared-check-environment.md), [191](decisions/0191-a-plans-correction-is-a-numbered-amendment.md), [200](decisions/0200-the-slice-is-the-runs-plan.md) |
| 160 | [One declared check environment](decisions/0160-one-declared-check-environment.md) | amended by [162](decisions/0162-ci-builds-the-declared-image.md), [166](decisions/0166-the-services-file-protected-and-the-credential-last.md) |
| 161 | [A check failure classified before anyone sees it](decisions/0161-a-check-failure-classified-before-anyone-sees-it.md) | amended by [162](decisions/0162-ci-builds-the-declared-image.md), [166](decisions/0166-the-services-file-protected-and-the-credential-last.md) |
| 162 | [CI builds the declared image, and a touched package's failure is the worker's](decisions/0162-ci-builds-the-declared-image.md) | amended by [166](decisions/0166-the-services-file-protected-and-the-credential-last.md) |
| 163 | [The sympathetic reviewer after the adversary approves](decisions/0163-the-sympathetic-reviewer-after-the-adversary-approves.md) | amended by [168](decisions/0168-a-delta-review.md) |
| 164 | [Prompt parts, added to a role's prompt](decisions/0164-prompt-parts-added-to-a-roles-prompt.md) | amended by [165](decisions/0165-a-configuration-hash.md), [167](decisions/0167-the-system-prompt-stable-blocks-first.md) |
| 165 | [A configuration hash](decisions/0165-a-configuration-hash.md) | amended by [167](decisions/0167-the-system-prompt-stable-blocks-first.md) |
| 166 | [The test services file protected, and the credential last](decisions/0166-the-services-file-protected-and-the-credential-last.md) | amended by [193](decisions/0193-a-declared-variable-over-an-env-credential-refuses-the-file.md) |
| 167 | [The system prompt's stable blocks first](decisions/0167-the-system-prompt-stable-blocks-first.md) | amended by [172](decisions/0172-an-approval-accounts-for-its-slice.md) |
| 168 | [A delta review](decisions/0168-a-delta-review.md) | amended by [171](decisions/0171-review-by-risk-with-an-end.md) |
| 169 | [Integration control: declared dependencies, a merge queue and a red main](decisions/0169-integration-control.md) | amended by [186](decisions/0186-the-merge-check-keyed-on-trees.md), [188](decisions/0188-a-question-keeps-its-jobs-claim.md), [189](decisions/0189-an-overlap-in-docs-holds-nothing.md), [190](decisions/0190-a-pattern-without-a-slash-overlaps-on-its-last-element.md) |
| 170 | [Capacity: fallback models, adopted runs, slots per role, token pacing and the deadline](decisions/0170-capacity.md) | amended by [175](decisions/0175-a-roles-model-by-label.md) |
| 171 | [Review by risk, with an end: a fixed list of what blocks, trust boundaries, agreed probes, convergence, follow-ups and the escaped-defect measure](decisions/0171-review-by-risk-with-an-end.md) | amended by [172](decisions/0172-an-approval-accounts-for-its-slice.md) |
| 172 | [An approval accounts for its slice, and a blocking finding names its kind](decisions/0172-an-approval-accounts-for-its-slice.md) | amends [15](decisions/0015-severity-per-finding.md), [167](decisions/0167-the-system-prompt-stable-blocks-first.md), [171](decisions/0171-review-by-risk-with-an-end.md) |
| 173 | [A batch trigger that cannot launch reads nothing](decisions/0173-a-trigger-that-cannot-launch-reads-nothing.md) | amended by [195](decisions/0195-pull-requests-listed-once-per-read-loop.md) |
| 174 | [A follow-up is titled by its job, and the owner may retitle it by its cause](decisions/0174-the-follow-up-title.md) | in force |
| 175 | [A role's model chosen by the issue's labels](decisions/0175-a-roles-model-by-label.md) | amended by [176](decisions/0176-the-co-author-is-the-models.md) |
| 176 | [The co-author is the model's](decisions/0176-the-co-author-is-the-models.md) | amends [52](decisions/0052-every-role-names-its-model-the-commits-author-and-co-author.md), [175](decisions/0175-a-roles-model-by-label.md) |
| 177 | [The fake forge's file](decisions/0177-the-fake-forges-file.md) | in force |
| 178 | [The maintainer's swarm commits](decisions/0178-the-maintainers-swarm-commits.md) | in force |
| 179 | [The QA after a force-push, and its reproducing test](decisions/0179-the-qa-after-a-force-push.md) | in force |
| 180 | [Three edges of the reconciler](decisions/0180-three-reconcile-edges.md) | in force |
| 181 | [Three gaps in the maintainer's verbs](decisions/0181-the-maintainers-verbs-close-their-gaps.md) | in force |
| 182 | [The check's time counts the dependency step](decisions/0182-the-check-time-counts-the-dependency-step.md) | in force |
| 183 | [A command is a comment's](decisions/0183-a-command-is-a-comments.md) | in force |
| 184 | [The connect's metrics cut at a newer root](decisions/0184-the-connects-metrics-cut-at-a-newer-root.md) | in force |
| 185 | [A word off its stage fails the run](decisions/0185-a-word-off-its-stage-fails.md) | in force |
| 186 | [The merge check keyed on trees, and started with the review](decisions/0186-the-merge-check-keyed-on-trees.md) | amends [169](decisions/0169-integration-control.md) |
| 187 | [The worker run's check as a commit status](decisions/0187-the-worker-check-as-a-commit-status.md) | in force |
| 188 | [A question keeps its job's claim](decisions/0188-a-question-keeps-its-jobs-claim.md) | amends [169](decisions/0169-integration-control.md) |
| 189 | [An overlap in docs/ holds nothing](decisions/0189-an-overlap-in-docs-holds-nothing.md) | amended by [190](decisions/0190-a-pattern-without-a-slash-overlaps-on-its-last-element.md) |
| 190 | [A pattern without `/` overlaps on its last element](decisions/0190-a-pattern-without-a-slash-overlaps-on-its-last-element.md) | amends [169](decisions/0169-integration-control.md), [189](decisions/0189-an-overlap-in-docs-holds-nothing.md) |
| 191 | [A plan's correction is a numbered amendment](decisions/0191-a-plans-correction-is-a-numbered-amendment.md) | amends [132](decisions/0132-the-maintainers-word.md), [138](decisions/0138-re-plan-on-request.md), [158](decisions/0158-the-jobs-workspace-is-the-memory.md), [159](decisions/0159-one-folder-per-run-and-the-builder-plan.md) |
| 192 | [The project and the swarm](decisions/0192-the-project-and-the-swarm.md) | superseded in part by [194](decisions/0194-the-platform-divided-by-max-members.md) |
| 193 | [A declared variable over an env credential refuses the file](decisions/0193-a-declared-variable-over-an-env-credential-refuses-the-file.md) | amends [166](decisions/0166-the-services-file-protected-and-the-credential-last.md) |
| 194 | [The platform divided by max_members](decisions/0194-the-platform-divided-by-max-members.md) | supersedes [192](decisions/0192-the-project-and-the-swarm.md) in part |
| 195 | [Pull requests listed once per read loop](decisions/0195-pull-requests-listed-once-per-read-loop.md) | amends [173](decisions/0173-a-trigger-that-cannot-launch-reads-nothing.md) |
| 196 | [Context measured per run](decisions/0196-context-measured-per-run.md) | in force |
| 197 | [A closed thread read when it changed](decisions/0197-a-closed-thread-read-when-it-changed.md) | follows [195](decisions/0195-pull-requests-listed-once-per-read-loop.md) |
| 198 | [The Task through the instructions channel](decisions/0198-the-task-through-the-instructions-channel.md) | in force |
| 199 | [The worker's own check](decisions/0199-the-workers-own-check.md) | in force |
| 200 | [The slice is the run's plan](decisions/0200-the-slice-is-the-runs-plan.md) | amends [159](decisions/0159-one-folder-per-run-and-the-builder-plan.md) |
| 201 | [claude's usage from modelUsage](decisions/0201-claudes-usage-from-modelusage.md) | in force; amends [140](decisions/0140-every-providers-input-count-holds-its-cache.md) for `claude` |
| 202 | [Throughput measured from the records](decisions/0202-throughput-measured-from-the-records.md) | in force |
| 203 | [The swarm tells its silent stops: health, stray containers, one hold released](decisions/0203-the-swarm-tells-its-silent-stops.md) | in force; amends [194](decisions/0194-the-platform-divided-by-max-members.md) (`--global` read from a sandbox) and [197](decisions/0197-a-closed-thread-read-when-it-changed.md) (its guard on `--global` too) |
| 204 | [Plans and review by class in the scorecard](decisions/0204-plans-and-review-by-class-in-the-scorecard.md) | in force |
| 205 | [Ledger readings in the scorecard](decisions/0205-ledger-readings-in-the-scorecard.md) | in force |
