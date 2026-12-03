# Camp Settings Files

Camp uses two scopes of configuration:

- Global user preferences in `~/.obey/campaign/`
- Campaign-local files under `.campaign/`

This guide documents the settings and state files users are most likely to
see, what creates them, and whether they are intended for direct editing.

For the full `.campaign/` directory layout, including `quests/`, `skills/`,
`cache/`, and `leverage/`, see
[campaign-directory-reference.md](campaign-directory-reference.md).

## Automatic commit messages

Run `camp settings commit-writer` to configure or change this camp's message
writer. An interactive `camp commit --auto-write` or `camp p commit --auto-write`
opens the same setup when no command is configured, then resumes the commit.

Choose Obey if `ob` is installed, install it with `festival install obey`, or
enter a custom command. Custom commands run in the target repository and print
the commit message to stdout. The setup saves `hooks.commit_message.command`
in `.campaign/campaign.yaml`, preserving other settings. During a commit you
can also enter a one-time manual message without configuring a writer.

Scripts, JSON output, and background commits never open setup. Configure the
command beforehand or supply a manual message with `-m`. A configured writer's
runtime errors remain errors; they do not reopen setup.

```yaml
hooks:
  commit_message:
    command: ob commit --print-session-id
```

## Quick Reference

| File | Scope | Format | Created by | Edit directly? |
| --- | --- | --- | --- | --- |
| `~/.obey/campaign/config.json` | Global | JSON | Auto-created on first load or via `camp settings` | Yes, or via `camp settings` |
| `~/.obey/campaign/registry.json` | Global | JSON | `camp register`, `camp list`, `camp switch` flows | Safe edits via `camp settings` |
| `.campaign/campaign.yaml` | Camp | YAML | `camp init` / `camp init --repair` | Yes, or via `camp settings` |
| `.campaign/settings/jumps.yaml` | Camp | YAML | `camp init`, `camp init --repair`, or auto-created on load if missing | Yes |
| `.campaign/settings/fresh.yaml` | Camp | YAML | `camp init` / `camp init --repair` | Yes |
| `.campaign/settings/pins.json` | Camp | JSON | `camp pin` / `camp unpin` | Usually no |
| `.campaign/settings/allowlist.json` | Camp | JSON | `camp init`, `camp init --repair`, or `camp settings` | Yes, or via `camp settings` |
| `.campaign/settings/local.json` | Camp | JSON | `camp settings` (Local Settings) or `camp settings set local.*` | Usually no |
| `.campaign/watchers.yaml` | Camp | YAML | `camp init`, `camp init --repair`, `fest`, contract writers | No |

## What `camp init` And `camp init --repair` Create

Today, `camp init` and `camp init --repair` reliably scaffold:

- `.campaign/.gitignore`
- `.campaign/campaign.yaml`
- `.campaign/intents/`
- `.campaign/quests/`
- `.campaign/settings/fresh.yaml`
- `.campaign/settings/jumps.yaml`
- `.campaign/settings/allowlist.json`
- `.campaign/skills/`
- `.campaign/watchers.yaml`

They do not currently scaffold:

- `.campaign/settings/pins.json`
- `.campaign/settings/local.json`

Files like `.campaign/settings/pins.json`, `.campaign/settings/local.json`,
and `.campaign/leverage/` are created later when the corresponding feature is
used.

## Typical `.campaign/` Layout

After `camp init`, the hidden camp directory typically looks like this:

```text
.campaign/
├── .gitignore
├── campaign.yaml
├── intents/
├── quests/
├── settings/
│   ├── allowlist.json
│   ├── fresh.yaml
│   └── jumps.yaml
├── skills/
└── watchers.yaml
```

Not everything under `.campaign/` is the same kind of file:

- `campaign.yaml`, `settings/fresh.yaml`, and `settings/jumps.yaml` are normal
  user-editable configuration
- `watchers.yaml`, `pins.json`, `settings/local.json`, and most quest/runtime
  state are tool-managed
- `skills/` is camp content that camp scaffolds and skill-related commands
  consume
- `leverage/` appears later when leverage commands write config or snapshots

## Global Files

### `~/.obey/campaign/config.json`

Global user preferences for camp. This is the file that `camp settings`
actually edits today.

Current fields:

```json
{
  "editor": "nvim",
  "no_color": false,
  "verbose": false,
  "tui": {
    "theme": "adaptive",
    "vim_mode": false
  },
  "campaigns_dir": "~/campaigns/",
  "commit": {
    "sync_project_refs": false,
    "disable_commit_tags": false
  }
}
```

Notes:

- If the file does not exist, camp loads defaults and tries to create it.
- `editor` is only used if `$EDITOR` and `$VISUAL` are not set.
- `commit.sync_project_refs` / `commit.disable_commit_tags` are machine-wide
  defaults for project-ref linking after `camp p commit` and for camp
  subject-tag tracing. Per-camp overrides live in
  `.campaign/settings/local.json` under the same `commit` object.
- `camp settings` currently supports the global settings in this file.

#### `campaigns_dir`

The directory where `camp create` places new camps.

- **Default**: `~/campaigns/` (used when the field is absent or empty).
- **Accepted formats**: absolute path (e.g. `/home/you/work/campaigns`), tilde-prefixed path (e.g. `~/work/campaigns`), or a path relative to `$HOME` (discouraged but allowed).
- **Resolution**: tilde and relative paths are expanded to an absolute path at runtime. The config file always stores the portable, unexpanded form.
- The directory does not need to exist in advance. `camp create` creates it on the first run.
- To discover or change this setting interactively, run `camp settings` and choose Global Settings. The "Camps Dir" row edits this field. Leaving it blank resets to the default `~/campaigns/`.

### `~/.obey/campaign/registry.json`

The registry tracks known camps for commands like `camp list` and
`camp switch`. It is camp-managed state rather than a normal hand-authored
settings file.

You usually should not edit it manually. For the common repair cases,
`camp settings` (Global Settings, then Camp registry) offers safe
per-camp edits - org assignment, display rename, and path repair - written
through the registry API so the format and other entries stay intact. Lifecycle
operations (register, unregister, switch, transfer) remain dedicated commands.

## Camp Files

### `.campaign/campaign.yaml`

The main camp metadata file.

It stores:

- Camp identity: `id`, `name`, `type`
- Human context: `description`, `mission`
- Project entries under `projects`
- Picker concepts under `concepts`
- Workflow categories under `workflows`

Navigation paths and shortcuts do not live here anymore; those live in
`.campaign/settings/jumps.yaml`.

`camp workflow create <type>` adds a concept entry under `concepts:` for
the workflow type. The entry name is the workflow type slug and the path
points to `workflow/<type>/`. Use `--replace` to overwrite a concept entry
that already exists under the same name.

#### `workflows` (categories)

The `workflows` block classifies workflow/workitem types into broad categories
so `camp workitem` can filter and group by kind of work. It is written by
`camp init` and backfilled by `camp init --repair` (repair preserves your edits).

```yaml
workflows:
  categories:
    plan:
      label: Plan
      description: Planning, design, intents, festivals, and structured execution work
    research:
      label: Research
    pipeline:
      label: Pipeline
    review:
      label: Review
  category_by_type:
    intent: plan
    design: plan
    explore: research
    festival: plan
    reviews: review
    code_reviews: review
    pipelines: pipeline
```

- `categories` defines the vocabulary and display metadata. The shipped set is
  `plan`, `research`, `pipeline`, `review`; add your own as needed.
- `category_by_type` maps a workflow/workitem type key to a category key. Any
  slug-safe type may be mapped, even before a matching item exists. Types with
  no mapping resolve to `uncategorized` and still appear in listings.
- `camp workflow create <type> --category <cat>` writes the mapping for you; the
  category must already exist under `categories`.
- Category is derived at read time; it is never stored in `.workitem` files, so
  changing a mapping reclassifies every item of that type at once.

### `.campaign/settings/jumps.yaml`

Camp-local navigation settings.

It contains:

- `paths`: the canonical directory locations camp uses for navigation
- `shortcuts`: custom or overridden `camp go`, `cgo`, and `camp run` entries

Example:

```yaml
paths:
  projects: projects/
  festivals: festivals/
  intents: .campaign/intents/

shortcuts:
  api:
    path: projects/api-service
    description: Jump to the API service

  test:
    command: just test
    workdir: projects/camp
    description: Run camp tests
```

Notes:

- `camp init` writes the default file.
- If `jumps.yaml` is missing, loading camp config will recreate default
  jumps in memory and try to save the file back to disk.
- `camp init --repair` preserves user-defined shortcuts and adds missing
  built-in shortcuts.
- `camp workflow create <type>` adds a shortcut entry under `shortcuts:` for
  the workflow type. The default key is the workflow type slug and the path
  points to `workflow/<type>/`. Use `--shortcut <key>` to override the key
  and `--replace` to overwrite an existing shortcut at the same key.
- `camp workflow shortcut add` and `camp workflow sync` write shortcut
  entries the same way and target the same file.

See [SHORTCUTS.md](SHORTCUTS.md) for shortcut-specific details.

### `.campaign/settings/fresh.yaml`

Optional defaults for `camp fresh`.

Example:

```yaml
branch: lr/develop
push_upstream: true
prune: true
prune_remote: true
projects:
  camp:
    branch: feat/camp
    push_upstream: false
```

Behavior:

- `branch` sets the default branch to create after sync.
- `push_upstream` controls whether the new branch is pushed with
  `--set-upstream`.
- `prune` defaults to `true` when omitted.
- `prune_remote` defaults to `true` when omitted.
- `projects.<name>.branch` overrides the top-level `branch` for one project.
- `projects.<name>.push_upstream` overrides the top-level `push_upstream` for
  one project.
- `camp init` scaffolds this file with commented examples and field guidance.

Workitem completion (`completed_runs` and `merged_workitems`):

```yaml
completed_runs: prompt      # prompt | report | sweep | off
merged_workitems: prompt    # prompt | report | off
```

Both are camp-root scoped, with no per-project override.

`completed_runs` decides what `camp fresh` does about workitems whose workflow
run has completed. It defaults to `prompt`, which asks per workitem on a
terminal and prints a report on a non-TTY, so an agent's `camp fresh` never
moves a directory on its own. `report` always prints; `sweep` promotes
automatically (the behavior that was the default before 2026-08); `off` skips
the check entirely, doing no discovery pass at all.

What a completed run entitles a workitem to depends on its type:

| Type | On run completion |
| --- | --- |
| `bug`, `chore`, `feature`, custom | The loop was the work: promoted to the local `dungeon/completed`. |
| `explore`, `research` | Findings exist and need a home: the prompt offers `docs/<subdir>`, completed, someday, archive, or keep working. Never moved automatically. |
| `design` | Never promoted on its run alone. A design is done when its run completed and its linked work has landed, which the landed pass (`merged_workitems`) checks. |

Two guards apply in every mode and are always reported with their reason:

- A directory with a file modified in the last 10 minutes is left alone,
  because a session is probably still writing in it. The report names
  `camp workitem promote <id> --target completed`, which is a direct
  instruction and is not guarded.
- In `sweep` mode a directory holding a link is left alone rather than moved
  out from under whoever holds it. In `prompt` mode the links appear in the
  question instead, and accepting releases them in the same commit as the move.

`merged_workitems` controls the landed pass, which runs once per `camp fresh`
after tier 1, and after `camp workitem sweep`. It reads local git only (it never
fetches) for every active workitem with `role: primary` links. Each linked
project or worktree is settled when its work is on the default branch: WI-
tagged commits there (including squash bodies that list them), a worktree
branch that is an ancestor of it, or a merge recorded at prune. Only tags
carrying this camp's id count, so another camp sharing a repository cannot
settle an item. A linked directory that exists but is not a checkout of its
repository settles only on a recorded merge. Leftovers of a removed worktree (ignored
files plus a `.git` file whose gitdir no longer exists) read as a removed
worktree instead. When every
primary link is settled the item is inferred done, which never promotes on its
own: `prompt` asks on a TTY and reports otherwise, `report` prints the exact
promote command, `off` reads no git at all.

- Skip remembers the evidence in `completion_reviewed_evidence` (the
  `.workitem` marker, or the intent's frontmatter). The item is asked about
  again only when newer work lands.
- An item with some links settled and others open is listed as held, with the
  reason and the command to promote it anyway. An item with nothing landed is
  ordinary work in progress and is not listed.
- Only items with a `role: primary` link (`camp workitem link`) are checked.
  Tagged commits alone do not say which repositories hold an item's work, so
  an unlinked item is not evaluated.
- A design whose run completed with no primary link is listed with
  `link a project or promote`; one whose linked work has not landed anywhere is
  listed as `design_awaits_implementation` with each link's reason.
- A live worktree is judged by its checkout: unmerged is open, and a branch
  already on the default branch counts only once the item's tagged commits
  landed there. Workitem-tagged commits still unmerged on a local branch or on
  `origin` hold the item.
- Items with an active run, or whose latest run did not complete, are skipped;
  so is `completion_policy: recurring`.

Prune records a merged branch it deletes on the worktree link for that branch,
as a `merged:` block in `.campaign/workitems/links.yaml`, whatever
`merged_workitems` says, when the deletion proves work merged: a squash or
patch-id match, a merged pull request head, the item's tagged commits on the
default branch, a tip that arrived with this run's pull, or a tip committed
at or after the link was created (whole seconds, so a commit in the link's
second counts) that reached the default branch through a merge rather than on
its first-parent chain. The last two also require that no other branch
shares or builds on the tip, so a branch cut at another branch's tip claims
none of its work. A branch that is only an ancestor of the default
branch (for example one that never had a commit) records nothing, and neither
does a worktree linked after its untagged commits or an untagged local
fast-forward merge: those are held as unknown with the command to promote
them. The fact counts only once the worktree is gone, and not while
the branch, locally or on `origin`, still holds commits off the default
branch. Recording a fact is not a decision; `camp fresh` prints
`recorded merge of <branch> on link <id>`, and `--dry-run` writes nothing.

`camp workitem sweep` performs the same tier-1 work and landed pass outside a
fresh cycle. It promotes completed runs automatically by default (which is what
a script wants) and takes `--prompt` to ask instead; landed items are only
listed unless `--prompt` asks about them. `--json` adds them under `landed`.

Branch resolution order:

1. `camp fresh --no-branch`
2. `camp fresh --branch ...`
3. `projects.<name>.branch`
4. Top-level `branch`
5. No branch creation

Current limitations:

- The branch name is literal text. There is no templating from git user name
  or initials yet.
- Camp only creates the branch if it does not already exist locally.

### `.campaign/settings/pins.json`

Camp stores navigation pins here.

Example:

```json
[
  {
    "name": "camp",
    "path": "projects/camp",
    "created_at": "2026-03-18T18:24:31Z"
  }
]
```

Notes:

- This file is created on first save, usually by `camp pin`.
- Camp migrates legacy `.campaign/pins.json` data into this location.
- Relative paths inside the camp are preferred and may be normalized on
  load/save flows.

### `.campaign/settings/allowlist.json`

Optional **daemon/agent** command allowlist overrides for a specific camp.
This is not a camp CLI gate — `camp` itself never consults this file. It is for
obey-daemon / agent runners that honor camp tool permissions.

Example:

```json
{
  "version": 1,
  "inherit_defaults": true,
  "commands": {
    "camp": {
      "allowed": true,
      "description": "Camp CLI"
    },
    "just": {
      "allowed": true,
      "description": "Task runner"
    }
  }
}
```

Notes:

- `camp init` scaffolds a starter allowlist file with the current default
  command set.
- If the file is missing, callers are expected to use default allowlist
  behavior.
- `inherit_defaults: true` means the camp file extends the daemon defaults.
- `inherit_defaults: false` means only commands listed in this file are
  explicitly allowed.
- `camp settings` (Local Settings, then Daemon command allowlist) edits this
  file: toggle `allowed` per command, add, and remove commands.
  `inherit_defaults` is shown there but only changed by hand-editing.

### `.campaign/settings/local.json`

Camp-local settings managed by `camp settings`.

Example:

```json
{
  "theme_override": "dark",
  "commit": {
    "sync_project_refs": false,
    "disable_commit_tags": false
  }
}
```

Notes:

- `theme_override` forces a color theme for this camp: one of `adaptive`,
  `light`, `dark`, or `high-contrast`. When absent or empty, the camp
  inherits the global theme from `~/.obey/campaign/config.json`.
- `commit` (optional) fully overrides machine-global commit prefs for this
  camp when present (pointer full-replace: both fields are taken from the
  local block; global is ignored while the block exists):
  - `sync_project_refs` — when true, `camp project commit` updates the
    camp-root submodule pointer after a project commit (same as `--sync`).
    Default is false. Use `--no-sync` on a single invocation to force off.
  - `disable_commit_tags` — when true, skips `[campaign:id-…]` subject prefixes
    on camp-managed commits. Default is false (tags enabled).
  - An empty `"commit": {}` still counts as an explicit override that pins both
    defaults for this camp.
  - Unset local commit (no `commit` key) is reported by `camp settings get
    local.commit.*` as `inherit`, not `false`. Clear with
    `camp settings set local.commit.sync_project_refs inherit` (or
    `local.commit.disable_commit_tags inherit`) — either clears the whole
    local commit block so both fields inherit global again.
- The file is created on first save by `camp settings` (Local Settings) or
  `camp settings set local.*`. Clearing the last setting deletes the file.
- Prefer the `camp settings` commands over hand-editing; writes are atomic and
  lock-protected.

### `.campaign/watchers.yaml`

The camp watcher contract. This is camp/fest-owned machine-readable state
used by the daemon to know which files and directories to watch.

It contains entries such as:

- `.campaign/campaign.yaml`
- `.campaign/settings/jumps.yaml`
- `.campaign/settings/pins.json`
- `.campaign/settings/allowlist.json`
- `.campaign/intents/*` status directories

Important:

- This file is merge-safe across tools because entries are owner-scoped.
- `camp init --repair` can regenerate camp-owned entries.
- Users generally should not hand-edit it unless they are debugging contract
  behavior.

## `camp settings` Scope

`camp settings` is a catalog-driven, path-transparent editor for both
configuration scopes. It presents one row per settings file and, on every
screen, shows the exact file it edits: camp-root-relative for local files
(for example `.campaign/campaign.yaml`) and tilde-based for global files (for
example `~/.obey/campaign/registry.json`). Editing through the TUI is a guided,
safer version of hand-editing the same files.

### What it edits

Local (under `.campaign/`):

- `campaign.yaml` - identity, mission, and type via a structured form; the
  `intents.tags` list via a one-per-line editor; and the nested `concepts`
  taxonomy via an in-TUI YAML editor (validated all-or-nothing so an invalid
  edit never touches the file).
- `settings/local.json` - the camp theme override and optional commit
  behavior overrides (project-ref sync, disable commit tags).
- `settings/allowlist.json` - daemon/agent tool allowlist (not camp CLI):
  toggle `allowed` per command, add, and remove commands. `inherit_defaults` is
  shown but not changed here.

Global (under `~/.obey/campaign/`):

- `config.json` - theme, editor, camps dir, verbose, no-color, and commit
  defaults (project-ref sync, disable commit tags).
- `registry.json` - view registered camps and make safe per-camp edits
  (org, display name, and path repair). Path repair only points at an existing
  directory and asks for confirmation. Lifecycle operations (register,
  unregister, switch, transfer) stay in `camp registry` / `camp org`.

Machine-managed files (leverage config, pins, jumps, watcher state, and the
like) are marked hidden in the catalog and never appear in the menu; secrets
such as `~/.obey/.env` are never listed or read. See "Extending the settings
surface" below.

### Non-interactive access

For agents, scripts, and the festival app, the `get`/`set` twin mirrors the TUI
for values that map to a single flat key:

```bash
camp settings get                          # Aggregate view plus the effective theme
camp settings get global.theme             # One value
camp settings get local.campaign.mission   # One campaign.yaml scalar
camp settings get --json                   # Versioned JSON payload
camp settings set global.theme dark
camp settings set local.theme_override light
camp settings set local.theme_override inherit    # Clear the override
camp settings set local.campaign.type research
camp settings set global.commit.disable_commit_tags true
camp settings set local.commit.sync_project_refs true
camp settings set local.commit.sync_project_refs inherit  # Clear local commit block
```

Keys: `global.theme`, `global.editor`, `global.campaigns_dir`,
`global.verbose`, `global.no_color`, `global.commit.sync_project_refs`,
`global.commit.disable_commit_tags`, `local.theme_override`,
`local.commit.sync_project_refs`, `local.commit.disable_commit_tags`,
`local.campaign.name`, `local.campaign.description`, `local.campaign.mission`,
`local.campaign.type`, and `local.campaign.commit_hook`. The `local.*` keys
require running inside a camp. The campaign.yaml list and tree fields
(`intents.tags`, `concepts`) and the registry per-camp edits have no flat
key and are edited only through the interactive TUI.

Other camp-local files (`jumps.yaml`, `fresh.yaml`) remain file-based; edit
the relevant file directly when you need to customize them.

### Extending the settings surface

The settings menu is generated from an in-code catalog (`internal/settings`),
so adding a file is data, not menu code:

- A **structured** entry needs one catalog line plus a hand-authored form; that
  form is the irreducible part.
- A **read-only** or **hidden** entry needs only a catalog line, and no
  `settings.go` change.
- The **hidden** set is derived from the watcher contract
  (`internal/contract`), so any newly-watched camp-managed file is excluded
  from the menu automatically.
- **Secret** files are hard-coded as never listed and never read.
