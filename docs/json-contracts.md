# Camp JSON Contracts

This document records the stable JSON surfaces used by agents and scripts.
It resolves the CW0003 review findings `CW0003-uxa-01`, `CW0003-uxa-07`,
and `CW0003-json-01` through `CW0003-json-07`.

## Versioning

Promoted top-level JSON payloads include `schema_version`. CW0003 alpha
surfaces use `<surface>/v1alpha1` unless an older schema is already shipped and
is being preserved for compatibility. Some legacy surfaces in this table only
use the schema string for structured error envelopes while preserving their
existing success payload shape.

Schema versions in this release:

| Command | Schema version | Notes |
| --- | --- | --- |
| `camp commit --json` | `commit/v1alpha1` | Synchronous result with a completed commit hash. |
| `camp commit --auto-write --background --json` | `commit-background/v1alpha1` | Explicit queue receipt with job identity and exclusions. |
| `camp workitem --json` | `workitems/v1alpha14` | Workitem dashboard contract. Items can carry an optional `completion` object with `policy` and `reviewed_run_id`; omitted means default review behavior with no acknowledged run. Each `projects` entry can carry `worktree` and `worktree_missing`, and `projects` can list a project the workitem reaches only through a link. An optional top-level `warnings` array (omitted when empty) holds `{code, value, message, suggestion}` objects; `unknown_group` means a `--group` value names no workitem group, and `suggestion` is `--group-by <value>` when the value is a valid group-by key. The result is still what the filter produced. |
| `camp workitem create --json` | `workitem-create/v1alpha1` | Create response with next-step hint. Additive `workitem.tags` and `workitem.projects` arrays (empty serializes as `[]`). |
| `camp workitem completion --json` | `workitem-completion/v1alpha1` | Emits workitem identity, before/after completion state, and changed/adopted/committed/deferred outcomes. |
| `camp workitem link --json` | `workitem-links/v1alpha1` | Emits one `link`. |
| `camp workitem unlink --json` | `workitem-links/v1alpha1` | Emits `removed`. |
| `camp workitem links --json` | `workitem-links/v1alpha1` | Emits `links`. |
| `camp workitem resolve --json` | `workitem-resolve/v1alpha2` | Emits resolver result and trace, plus `project` and `worktree` when a link tier matched. |
| `camp workitem doctor --json` | `workitem-doctor/v1alpha1` | Emits findings; exits 2 when error findings exist. |
| `camp workitem validate --json` | `workitem-validate/v1alpha1` | Emits structural findings for workflow work item directories with stable finding codes and a `repair_command` per finding; exits 2 when error findings exist. Codes are documented in `docs/workitem-validate-reference.md`. |
| `camp workitem repair --json` | `workitem-repair/v1alpha1` | Emits the repair result: `created_marker`, `changed`, ordered `changes`, and the resulting `workitem` identity. Idempotent and non-destructive; supports `--dry-run`. |
| `camp workitem convert --json` | `workitem-convert/v1alpha1` | Emits the conversion result: `from`/`to` paths, `from_type`/`to_type`, `marker_updated`, `links_updated`, `priority_migrated`, and commit metadata. Moves a workitem across workflow type roots and repairs references the same way rename does. |
| `camp workitem commit --json` | `workitem-commit/v1alpha1` | Emits staging plan and optional commit SHA. |
| `camp workitem commits --json` | `workitem-commits/v1alpha1` | Emits matching commits and per-repo query errors. |
| `camp workitem priority --json` | `workitem-priority/v1alpha1` | Emits `cleared: true` when priority is cleared. |
| `camp concepts --json` | `concepts/v1alpha1` | Emits configured camp concepts with `generated_at`, `campaign_root`, and concept metadata. |
| `camp dungeon explore --json` | `camp-dungeon-explore/v1` | Emits `schema_version`, `campaign_root`, `dungeon_lens`, `status_lens`, and `items` with camp-relative `path`, `dungeon_path`, and `replay`. `warnings` lists directories and files that could not be read, at most 100 of them, and is omitted when empty. Item `title`, `id`, `summary`, and `warning` are cut at 2000, 200, 240, and 400 characters. `status_lens` ends in `/` when it names a status directory that shares a built-in lens name (`all/`). `title` is never empty: a name with nothing printable in it is quoted with its characters escaped. `date_source` is `bucket`, `history`, `filetime`, or `unknown`; an `unknown` item could not be examined, its `done_date` is `""`, it sorts after every dated item, and `--since` and `--until` leave it out. A file or directory name that is not valid UTF-8 cannot be carried in JSON: each such byte is U+FFFD in `path`, `dungeon_path`, `replay`, and `status`, and that path does not resolve under `campaign_root`. `--dungeon` takes a dungeon path with a leading `./` or a trailing slash. A pipe prints the same payload without `--json`. A refused `--status`, `--dungeon`, `--since`, `--until`, or `--images` value uses the JSON error envelope and exits 2. |
| `camp intent list/find/show --json` | `intents/v1alpha1` | `--format json` is a deprecated alias. `list --status notes` adds note items (see `notes list`). |
| `camp intent notes list --json` | `intents/v1alpha1` | Emits note items newest first by `created_at`. Each note item has `status: "notes"` and `folder` relative to `notes/`, `""` for the notes root; lifecycle items omit `folder`. Archived notes appear only with `--folder archived`. |
| `camp intent count --json` | `intents/v1alpha1` | Counts are emitted as status-count objects in `items[]`; `--format json` is a deprecated alias. |
| `camp intent add --json` | `intents/v1alpha1` | Emits created `id` and `path`. |
| `camp intent note --json` | `intents/v1alpha1` | Emits the created note's `id` and `path`, the same shape as `add --json`. |
| `camp clone --json` | `clone/v1alpha1` | Existing clone result shape; setup and validation failures use the JSON error envelope. |
| `camp doctor --json` | `doctor/v1alpha1` | Emits `schema_version` plus the snake_case health result on stdout; discovered error findings also emit a JSON error envelope on stderr with the same exit code. |
| `camp notify --json` | `notify/v1alpha1` | Emits `schema_version`, `campaign_root`, `live`, and `dismissed`. Each `live` entry has `id`, `subject` (what it is about, such as an artifact root; empty for a camp-wide notice), `message`, and `command` (the fix, without the dismiss hint). Each `dismissed` entry has `id`, `subject`, `dismissed_at`, and `summary` (what the id says the notice was about), plus `message` and `command` only while a detector still reports that id. Both arrays are always present. |
| `camp leverage --json` | `leverage/v1alpha1` | Existing leverage result shape; refusals use the JSON error envelope. |
| `camp leverage history --json` | `leverage-history/v1alpha1` | Existing history result shape; refusals use the JSON error envelope. |
| `camp quest list --json` | `quest-list/v1alpha1` | Emits `schema_version`, `campaign_root`, and `items` with camp-relative paths. |
| `camp quest default --json` | `quest-default/v1alpha1` | Resolves the newest open fallback or creates a fresh default with a distinct ID. Emits `campaign_root`, `quest`, and `created`; closed defaults remain unchanged. Renewed default metadata carries additive `default: true` in quest list/show output. |
| `camp quest create --json` (dev) | `quest-create/v1alpha1` | Creates noninteractively, returning quest identity, relative path, binding, commit state, and partial errors. `--open` makes a bounded optional `camp-app` reveal after local success; missing plugin/app never invalidates the created quest. |
| `camp quest show --json` | `quest-show/v1alpha1` | Emits `schema_version`, `campaign_root`, and `quest` with camp-relative paths. |
| `camp quest links --json` | `quest-links/v1alpha1` | Emits `schema_version`, `campaign_root`, and `links` with camp-relative paths. |
| `camp quest workspace show/validate/push --json` (dev) | `quest-workspace/v1alpha1` | Offline layout contract over festival-app version-2 `ui-state.json`. Show emits `document` + `generation`; validate emits `valid`; push appends/replaces agent-owned tabs only (`origin=agent`), with OS `ui-state.lock` and SHA-256 generation CAS. Requires neither app nor camp-app plugin. |
| `camp skills status --json` | `skills-status/v1alpha1` | Existing skill projection status shape; failures use the JSON error envelope. |
| `camp skills update --json` | `skills-update/v1alpha1` | Emits `schema_version`, `bundles`, `links`, and `providers`, the last three arrays and always present, plus `dry_run: true` under `--dry-run` (omitted otherwise). Under a dry run each bundle's `action` is the one a real run would take and its `state` is the state before the run, and `links` lists the results a real run would produce while nothing is created. Each bundle has `slug`, `source` (`camp` or `plugin:<name>`), `action` (`added`, `updated`, `replaced`, `kept`, or `none`), `state` after the run (`current`, `missing`, `outdated`, `modified`, `unknown`, `symlink`, `declined`, `provider-missing`, or `ahead`), plus `provider_version` for a plugin bundle (the plugin version that wrote it), `previous_provider_version` when an `updated` or `replaced` plugin bundle had a different version recorded before the run, and `undo` when there is one; all three are omitted when empty. `links` has one row per tool folder or per linked bundle, with `tool`, `path`, and `result` (`linked`, `already-linked`, `left-to-obey`, `no-folder`, `left-unmanaged`, or `conflict`); it is empty without `--link`. `providers` has one row when a request named a plugin bundle, with `plugin`, `status` (`ok`, `not-installed`, `no-contract`, `invalid`, or `timed-out`), and `version` and `detail` when known. With `--auto`, a provider problem is reported here and never changes the exit status. Refusals use the JSON error envelope; `--auto` with `--force` exits 2. |
| `camp skills decline --json` | `skills-decline/v1alpha1` | Emits `schema_version`, `slug`, `source` (`plugin:<name>`), `removed` (whether the bundle directory existed and was removed), `links_removed` (camp-relative paths, always an array), `undo` (the command that adds the bundle back), and `restore` (the command that restores files a forced decline removed; omitted when none). A bundle camp ships, or a slug that is neither recorded nor offered by camp-app, is refused with the JSON error envelope and exit 2. |
| `camp status all --json` | `status-all/v1alpha1` | Emits `schema_version`, `timestamp`, optional `campaign_root`, and `repos`; an empty camp emits `repos: []`. |
| `camp sync --json` | `sync/v1alpha1` | Existing sync result shape; returned failures use the JSON error envelope. |
| `camp worktrees info --json` | `worktrees-info/v1alpha1` | Deprecated compatibility surface; failures use the JSON error envelope. |
| `camp worktrees list --json` | `worktrees-list/v1alpha1` | Deprecated compatibility surface; failures use the JSON error envelope. |
| `camp workflow create --json` | `workflow/v1` | Workflow collection contract; `category` object reports the planned `category_by_type` mapping. |
| `camp workflow list --json` | `workflow/v1` | Workflow collection contract; each entry includes its `category`. |
| `camp workflow show --json` | `workflow/v1` | Workflow collection contract; includes the collection `category`. |
| `camp workflow shortcut add --json` | `workflow/v1` | Existing workflow collection contract. |
| `camp workflow doctor --json` | `workflow/v1` | Emits findings; exits 2 when error findings exist. |
| `camp workflow sync --json` | `workflow/v1` | Existing workflow repair-plan contract. |
| `camp version --json` | `version/v1alpha1` | Emits version, build metadata, platform, and build profile. Carries `bundle` (the festival suite version) only when the binary shipped inside a festival release; standalone builds omit the key. Uses snake_case keys only; legacy camelCase keys were dropped before public release. |
| `camp version --check --json` | `version-check/v1alpha1` | Compares the festival suite release this camp shipped in against the latest stable `Obedience-Corp/festival` release. Emits `product` (`camp`), `component_version` (camp's own version; the same keys as `fest version --check --json`), `current_version` (the suite version, without a leading `v`; empty for a build outside a suite release), `source`, `update_available`, and `from_cache` (true when the answer came from the cache rather than a refresh); `latest_version`, `latest_tag`, and `checked_at` when a release is known; `refresh_error` when a refresh was needed and failed (unreachable, rate limited, or an unusable release), whether or not a cached release is reported; `upgrade_kind` (`run` or `see`) and `upgrade_command` only when an update is available. A build outside a suite release, or a run whose home directory cannot be resolved, carries `skip_reason` instead and makes no network request. |
| `camp fresh show-workflow --json` | `fresh-workflow/v1` | Emits the same Sync/Settings/Follow-ups sequence the configure TUI shows, plus scopes, stored setting actions, and follow-up payloads. |
| `camp fresh configure set --json` | `fresh-workflow/v1` | Emits `key`, `project`, `action`, `changed`, and `outcome` after writing a fresh.yaml settings key. |

## Scope: contract vs best-effort

Surfaces in this table have a **versioned contract boundary**: promoted success
payloads carry `schema_version`, and legacy success payloads use the listed
schema string for their structured error envelope until their body shape is
promoted.

Rows marked as preserving an existing result shape are formalizing the error
envelope first; their success payload remains the pre-existing JSON object or
array until a future contract bump promotes a `schema_version` field into the
success body.

Surfaces NOT in this table (for example, `camp list --json`,
`camp project list --json`, and `camp __manifest`) are **best-effort**: they
have JSON output but no formal version guarantee until explicitly promoted.

## Path Semantics

All JSON path fields are camp-relative. To resolve a path to an absolute
filesystem path, use the payload root:

```go
abs_path = filepath.Join(campaign_root, relative_path)
```

`campaign_root` is symlink-resolved with `filepath.EvalSymlinks`; on macOS,
this normalizes paths such as `/tmp` to `/private/tmp`. Consumers should use
the `campaign_root` from the payload instead of resolving roots independently.

The `camp status all --json` campaign-root repo entry uses `.` as its relative
path. Quest JSON (`quest list`, `quest show`, `quest links`)
follows the same path rule and carries `campaign_root` in its envelope.

## Field Rules

JSON field names are `snake_case`. Registry structs preserve their YAML tags
for files on disk while using explicit JSON tags for command output.

Empty result sets emit arrays, not `null`. For example,
`camp workitem commits <selector> --json` emits `"commits": []` when no
matching commits are found.

## Error Envelope

When a command supports `--json` and refuses the invocation before producing a
domain result, it writes an error envelope to stderr and exits non-zero:

```json
{
  "schema_version": "workitem-commit/v1alpha1",
  "error": {
    "code": "validation_error",
    "message": "no workitem context resolved from cwd",
    "hint": "camp workitem link <id> <scope>",
    "exit_code": 2
  }
}
```

Validation and not-found refusals exit 2. An argument the flag parser refuses
is a validation refusal: an unknown flag or shorthand, a flag given without
its value, or a value of the wrong type. Unexpected runtime failures exit 1
unless the underlying command already carries a more specific exit code.

Doctor commands are the exception for discovered findings: they emit their
normal findings payload on stdout and exit 2 when error-severity findings are
present. Setup failures before findings are produced use the error envelope.

## Agent Manifest

`agent_allowed=true` means the command has a supported non-interactive mode
for agents. JSON support is required for agent-facing structured output, but
JSON support alone does not make every command agent-allowed. Mutating workflow
repair surfaces remain operator-oriented unless they are explicitly annotated
in the command manifest.

## Background commit receipts

`camp commit --auto-write --background --json` stages and captures the content,
queues the existing commit-tree worker, and returns a receipt before message
writing finishes. `--background` requires `--auto-write` and rejects `--message`
and `--amend`. It also works with `--project` and `--sub` targeting.

This is a separate, opt-in `commit-background/v1alpha1` contract. Existing
`camp commit --auto-write --json` remains synchronous and returns
`commit/v1alpha1` with the completed commit hash.

```json
{
  "schema_version": "commit-background/v1alpha1",
  "outcome": "queued",
  "repo": "/path/to/camp",
  "job_id": "job-20261010T180000Z-ab12",
  "staged": 2,
  "excluded": [],
  "artifact_roots_declared": [],
  "drain_waited_ms": 0
}
```

- `queued` means the job was durably accepted, **not** that a commit landed.
  `job_id` matches the `id` in `camp jobs --json`; the worker starts automatically.
  `staged` counts paths captured for the job. Later worktree edits do not enter
  this snapshot. The receipt intentionally has no `commit` or `ok` field.
- `nothing_to_commit` means no job was needed; `job_id` is empty and `staged`
  is zero. Check `excluded` even on this outcome: guards may have excluded all
  changed content.
- `refused` records a staging-guard refusal with the same exclusion reasons as
  synchronous commit JSON. It carries no job ID and exits nonzero.

Exclusions and automatically declared artifact roots remain visible in the
receipt; human notices and undo commands go to stderr. Empty lists are `[]`.
Preflight/runtime errors use the JSON error envelope on stderr. A guard refusal
also emits its domain receipt on stdout. Explicit background requests never
silently fall back to inline execution: unsupported commit hooks, a missing
writer, `CAMP_NO_DEFER`, or queue write failures return an error. Staging and the
normal wait for earlier queued commits still happen before enqueueing;
`--background` moves message writing and commit creation to the worker.

Inspect outstanding work with `camp jobs --json` and match `job_id`. Pending,
running, and failed jobs remain visible for inspection. Writer exit 75 retains
the existing retry behavior; other writer failures retain Camp's fallback
message behavior. Completed jobs leave the queue; absence alone is not proof of a successful commit (a job can also be dropped).
`camp jobs drain` waits for outstanding work; Git history remains the record of
landed commits. This receipt does not add a completed-job history API.
