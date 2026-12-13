---
title: "camp CLI Reference"
weight: 1
---

# camp CLI Reference

---

## camp

Manage your camps and the projects and festivals inside them

### Synopsis

Camp manages your camps.

A camp is one context in your life: your job, a side project, your taxes. Each
camp holds the projects you work on and hosts the festivals you run in them.
Camp creates camps, manages git submodules as projects, and gives you
lightning-fast navigation through category shortcuts and TUI fuzzy finding.

Camp stores each camp's state in the .campaign/ directory. That name is
stable, so do not rename it. The separate .camp file is an attachment marker
for linked external directories, not a replacement for .campaign/.

GETTING STARTED:
  camp init               Initialize a new camp in the current directory
  camp project list       List all projects in the camp
  camp list               Show all registered camps

NAVIGATION (using cgo shell function):
  cgo                     Navigate to camp root
  cgo p                   Navigate to projects directory
  cgo f                   Navigate to festivals directory
  cgo <name>              Fuzzy find and navigate to any target

COMMON WORKFLOWS:
  camp project add <url>  Add a git repo as a project submodule
  camp run <command>      Run command from camp root directory
  camp shortcuts          View all available navigation shortcuts

Run 'camp shell-init' to enable the cgo navigation function.

```
camp [flags]
```

### Options

```
  -h, --help       help for camp
      --no-color   disable colored output
```
---

## camp approvals

See what in this camp is waiting on your approval

### Synopsis

List everything in this camp that is waiting on a human to approve.

Agents stop for a human in several places: a festival workflow checkpoint, a
phase gate, a checkpoint in a standalone WORKFLOW.md. Each one records a request
in the camp's approvals ledger when it starts waiting and a resolution when it
stops, so this is the one place to look.

Run bare to browse the list, read what each request asks, and approve or reject
it. Approving hands your terminal to the source's own command, run from the
source's directory and pinned to the step you were shown; camp never records an
approval itself. Agents can read this list with --json. They cannot approve
through it: the source's command requires a person at a terminal.

The ledger lives in .campaign/approvals and is committed, so a request made on
one machine shows up on your others after a push and pull. Recording an event
does not commit it: events are committed with the camp's next ordinary commit,
and listing commits any still outstanding (pass --no-commit to skip that;
--json never commits). A request
whose source is not on this machine, or has moved on, is still listed and
marked as not actionable here.

Examples:
  camp approvals                   # interactive browser in a TTY; table otherwise
  camp approvals --plain           # always print the table
  camp approvals --json            # the same, for scripts and agents
  camp approvals show <id>         # one request in full
  camp approvals path <id>         # the source directory, to cd into
  camp approvals withdraw <id> --reason "..."   # clear a request whose source is gone
  camp approvals withdraw --stale               # clear every request whose source moved past it

```
camp approvals [flags]
```

### Options

```
  -h, --help          help for approvals
  -i, --interactive   Open the interactive approvals browser (prints the table when stdout is not a terminal)
      --json          Emit a structured JSON result
      --no-commit     Do not commit uncommitted approval events
      --plain         Print the table even when stdout is a terminal
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp approvals commit

Commit approval events that are not committed yet

### Synopsis

Commit .campaign/approvals and nothing else.

Approval events are written uncommitted and picked up by the camp's next
ordinary commit or by listing approvals. This does only the commit, for a
script or before a push, so a request made on this machine is not left behind.

```
camp approvals commit [flags]
```

### Options

```
  -h, --help   help for commit
```

### Options inherited from parent commands

```
      --json       Emit a structured JSON result
      --no-color   disable colored output
```
---

## camp approvals path

Print the directory of a request's source

### Synopsis

Print the absolute directory a request's source lives in, and nothing else,
so a shell can use it:

  cd "$(camp approvals path <id>)"

It fails when the directory is not on this machine or is not inside this camp.

```
camp approvals path <id> [flags]
```

### Options

```
  -h, --help   help for path
```

### Options inherited from parent commands

```
      --json       Emit a structured JSON result
      --no-color   disable colored output
```
---

## camp approvals show

Show one approval request in full

### Synopsis

Print everything a request says: what is asked, which step is waiting, where
its source lives, who asked, and whether it can be acted on from this machine.

<id> is the short id from 'camp approvals', or an unambiguous prefix of it.

```
camp approvals show <id> [flags]
```

### Options

```
  -h, --help   help for show
```

### Options inherited from parent commands

```
      --json       Emit a structured JSON result
      --no-color   disable colored output
```
---

## camp approvals withdraw

Clear a request whose source is no longer waiting

### Synopsis

Record that a request is no longer waiting, without approving or rejecting
anything.

Use it for a request that outlived its source: the workflow was deleted, the
worktree is gone, or the request was recorded by mistake. Withdrawing only
removes the request from this list. It does not unblock anything, because the
ledger never grants an approval: if the source is in fact still waiting, it
reports itself again the next time it is advanced.

--stale withdraws, without naming them, every request that can no longer be
decided: its source is on this machine and has finished, or is already past the
recorded step. Everything else is left alone. A source that is behind the
recorded step usually means this checkout has not caught up after a pull, and a
request whose source cannot be read here may be waiting on another machine; a
withdrawal is recorded in the shared ledger, so it would clear the request
there too.

Withdrawing clears that one request. Another request from the same source
stays pending.

Examples:
  camp approvals withdraw ap-1b9b5140 --reason "workflow deleted"
  camp approvals withdraw --stale

```
camp approvals withdraw [id] [flags]
```

### Options

```
  -h, --help            help for withdraw
      --reason string   Why the request is being withdrawn (required with an id)
      --stale           Withdraw every request whose source reports it is no longer waiting
```

### Options inherited from parent commands

```
      --json       Emit a structured JSON result
      --no-color   disable colored output
```
---

## camp artifacts

Explore artifact files and manage declared roots

### Synopsis

Open the artifact explorer: search files, open them with Enter, copy paths
with y, or go to their folder with g (requires camp shell-init).
The explorer lists files outside git in declared roots, including ignored
files. Tracked files are excluded. --plain and --json work without a terminal.

Manage the camp's declared artifact roots: directories of heavy non-git
payloads (media, renders, datasets) that 'camp sync --from <machine>' moves
between your machines with rsync instead of git.

The declaration file (.campaign/artifacts.yaml) is committed, so every
machine knows what belongs to the camp. Declared roots should be
gitignored: a root that is also git-tracked would make the same bytes both
git content and artifact content. Manifests and per-peer sync snapshots are
machine-local derived state under .campaign/cache (gitignored).

```
camp artifacts [flags]
```

### Examples

```
  camp artifacts              # interactive explorer
  camp artifacts --plain      # file list
  camp artifacts --json       # file inventory for scripts
  camp artifacts list         # declared roots
  camp artifacts add media/renders
  camp artifacts add datasets --policy on-demand
  camp artifacts remove media/renders
  camp artifacts manifest media/renders
```

### Options

```
  -h, --help    help for artifacts
      --json    Print artifact files as JSON
      --plain   Print artifact files instead of opening the explorer
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp artifacts add

Declare an artifact root

### Synopsis

Declare a camp-relative directory as an artifact root.

Policy 'always' (default) syncs the root on every 'camp sync --from
<machine>'; 'on-demand' syncs it only when artifacts are requested
explicitly (--artifacts-only).

```
camp artifacts add <path> [flags]
```

### Options

```
      --dry-run         Report what declaring this root would cover; write nothing
  -h, --help            help for add
      --no-gitignore    Declare the root without adding its .gitignore rule
      --policy string   Sync policy: always (every peer sync) or on-demand (--artifacts-only) (default "always")
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp artifacts list

List declared artifact roots

```
camp artifacts list [flags]
```

### Options

```
  -h, --help   help for list
      --json   Output as JSON for scripting
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp artifacts manifest

Print a declared root's manifest as JSON

### Synopsis

Walk a declared artifact root and print its manifest (relative path, size,
mtime per file) as JSON. This is the same shape sync snapshots use, so it is
useful for scripting and for comparing roots across machines.

```
camp artifacts manifest <path> [flags]
```

### Options

```
  -h, --help   help for manifest
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp artifacts remove

Remove an artifact root declaration

### Synopsis

Remove a declared artifact root. Files on disk are not touched.

```
camp artifacts remove <path> [flags]
```

### Options

```
  -h, --help   help for remove
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp artifacts resolve

Resolve an artifact conflict kept by no-clobber protection

### Synopsis

Resolve one reported artifact conflict.

A sync never overwrites a local file whose bytes differ from the last state
agreed with a peer, and that protection is sticky: it survives every later
sync. This is how you clear it deliberately, instead of deleting the local
file to make the protection go away.

  --list          show the open conflicts with a peer (changes nothing)
  --take-local    keep your copy; that path is then pinned local for this
                  peer, so later peer changes to it will not arrive on their
                  own. Run resolve --take-peer if you want them.
  --take-peer     fetch the peer's copy of that one path, install it, and
                  record it as agreed

There is no --all: resolving in bulk is exactly what the sticky conflict
exists to prevent. Loop the per-path form if you really mean it.

On Windows, --list and --take-local use local snapshots and remain available;
--take-peer requires a remote transfer and is unavailable in this release.

```
camp artifacts resolve [path] [flags]
```

### Options

```
      --from string   Machine id the conflict is with (required; conflicts are per peer)
  -h, --help          help for resolve
      --json          Output as JSON
      --list          List open conflicts with the peer and change nothing
      --take-local    Keep your copy; pins that path local for this peer
      --take-peer     Fetch the peer's copy of that path and record it as agreed
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp attach

Attach an external directory to a camp

### Synopsis

Attach a non-project directory to a camp by writing a .camp marker.

The user manages the symlink (if any). camp attach only writes the marker at
the resolved target so commands run from inside that directory can recover
camp context. Attachment markers may be shared by multiple camps;
running attach again from another camp adds that camp to the marker.

If the target is reached through a symlink, camp follows it once and writes
the marker at the final directory.

When several camps share one attachment, which camp a command resolves
depends on how the directory is reached: entering through a camp-local
symlink resolves that camp, while a bare cd into the shared target itself
resolves to the first camp it was attached to.

Camp selection:
  - inside a camp, omit --campaign to attach to the current camp
  - outside a camp in an interactive terminal, omit --campaign to pick
  - use a bare --campaign to force the picker even inside a camp
  - use --campaign <name-or-id> for scripts or to skip the picker

Examples:
  camp attach docs/examples/external-repo
  camp attach ~/scratch/notes-link
  camp attach ~/scratch/notes-link --campaign
  camp attach /abs/path/to/dir --campaign platform

```
camp attach <path> [flags]
```

### Options

```
  -c, --campaign string   Target camp by name or ID; omit value to pick interactively
      --force             Rewrite an existing attachment marker
  -h, --help              help for attach
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp cache

Manage the navigation index cache

### Synopsis

Manage the navigation index cache used for fast project lookups.

```
camp cache [flags]
```

### Options

```
  -h, --help   help for cache
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp cache clear

Delete the navigation cache

### Synopsis

Delete the cached navigation index. It will be rebuilt on next navigation.

```
camp cache clear [flags]
```

### Options

```
  -h, --help   help for clear
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp cache info

Show cache status and metadata

### Synopsis

Show information about the navigation index cache including path, size, age, and staleness.

```
camp cache info [flags]
```

### Options

```
  -h, --help   help for info
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp cache rebuild

Force rebuild the navigation cache

### Synopsis

Force rebuild the navigation index cache, regardless of staleness.

```
camp cache rebuild [flags]
```

### Options

```
  -h, --help   help for rebuild
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp clone

Clone a camp with full submodule setup

### Synopsis

Clone a camp repository and initialize all submodules.

This command provides a single-step setup for new devices:

  1. CLONE REPOSITORY
     Clones the camp repository, then initializes submodules.

  2. SYNCHRONIZE URLs
     Copies URLs from .gitmodules to .git/config, ensuring
     URL consistency across all submodules.

  3. UPDATE SUBMODULES
     Selects each submodule's declared branch (or remote default)
     before discovering children in that checkout.

  4. VALIDATE SETUP
     Verifies declared submodules are initialized and checks URLs
     and recorded gitlinks against the selected checkouts.
     Reports declarations without gitlinks and gitlinks without
     declarations separately for each owning repository.

  5. REGISTER CAMP
     If .campaign/campaign.yaml exists, registers the camp
     in the global registry for navigation and discovery.

JSON results include a nested child tree and attempted/skipped/initialized
counts when recursive submodules are declared. Validation keeps its boolean
checks and adds checkStates (passed, failed, skipped, or unavailable).
With --no-submodules, validation reports skipped checks.
The initialized count is verified top-level checkouts; succeeded counts
complete top-level subtrees, and failed excludes cancelled skips.
Normal output shows each failed module and its original Git error.
--no-validate skips checks but still reports failed initialization and exits 3
when the root clone is usable. --no-submodules intentionally skips setup.
A partial clone with a usable root remains registered. From that directory,
run 'camp sync --dry-run', repair the reported cause, then retry the affected
path with 'camp sync projects/<path>' and finish with 'camp sync'.
See docs/guides/clone-sync-recovery.md for the safe recovery sequence.

EXIT CODES:
  0  Success
  1  Runtime failure (clone failed before usable camp)
  2  Usage error (bad flags or args)
  3  Partial success or validation failed

EXAMPLES:
  # Clone a camp (default: SSH)
  camp clone git@github.com:Obedience-Corp/obey-campaign.git

  # Clone with HTTPS
  camp clone https://github.com/Obedience-Corp/obey-campaign.git

  # Clone to a specific directory
  camp clone git@github.com:org/repo.git my-camp

  # Clone a specific branch
  camp clone git@github.com:org/repo.git --branch develop

  # Shallow clone (latest commit only)
  camp clone git@github.com:org/repo.git --depth 1

  # Clone without submodules
  camp clone git@github.com:org/repo.git --no-submodules

  # Clone without validation
  camp clone git@github.com:org/repo.git --no-validate

  # Clone without auto-registration
  camp clone git@github.com:org/repo.git --no-register

  # JSON output for scripting
  camp clone git@github.com:org/repo.git --json

  # Seed from a peer machine in ~/.obey/machines.yaml: root repo and
  # submodules clone from that machine's copy (LAN/tailnet), then origin is
  # re-pointed to the URL above and the delta fetched. The result is an
  # origin replica that arrived over the fast path; peer failures fall back
  # to plain origin cloning.
  camp clone git@github.com:org/repo.git --from studio-mac

On Windows, --from peer seeding is unavailable in this release. Omit --from
to clone directly from origin.

```
camp clone <url> [directory] [flags]
```

### Options

```
  -b, --branch string   Clone specific branch (default: repository default branch)
      --depth int       Shallow clone depth (0 = full history)
      --from string     Seed git objects from this machine (id from ~/.obey/machines.yaml), then fetch the delta from origin
  -h, --help            help for clone
      --json            Output results as JSON for scripting
      --no-register     Skip auto-registration in global camp registry
      --no-submodules   Skip submodule initialization
      --no-validate     Skip post-clone validation
  -p, --parallel int    Maximum initialization workers; operations sharing a superproject are serialized to avoid Git config/index contention (default 4)
  -v, --verbose         Show detailed output for each operation
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp commit

Commit changes in the camp root

### Synopsis

Commit changes in the camp root directory.

Automatically stages all changes and creates a commit. Handles
stale lock files from crashed processes.

At the camp root, submodule ref changes (projects/*) are excluded
from staging by default to prevent accidental ref conflicts across
machines. Use --include-refs to stage them explicitly.

Use --auto-write --background to require a queued commit. Add --json to return
a job receipt immediately after staging and snapshotting. Without --background,
--json continues to wait for a completed commit hash.

Use --sub to commit in the submodule detected from your current directory.
Use -p/--project to commit in a specific project (e.g., -p projects/camp).

Commit tags use explicit --workitem or context from the current path
(workitem directory, primary project/festival link).

Examples:
  camp commit -m "Add new feature"
  camp commit --auto-write --background --json
  camp commit --amend -m "Fix typo"
  camp commit -a -m "Stage and commit all"
  camp commit --include-refs -m "Sync all submodule refs"
  camp commit --sub -m "Commit in current submodule"
  camp commit -p projects/camp -m "Commit in camp project"

```
camp commit [flags]
```

### Options

```
  -a, --all                   Stage all changes before committing (default true)
      --amend                 Amend the previous commit
      --auto-write            Run configured commit message writer
      --background            Queue an auto-write commit; with --json return a job receipt instead of a commit hash
      --commit-large          Commit over-threshold files instead of keeping them out of git
      --commit-nested         Commit undeclared nested git repositories as gitlinks instead of keeping them out of git
  -h, --help                  help for commit
      --include-refs          Include submodule ref changes when staging at camp root
      --json                  Emit a JSON result on stdout; human output goes to stderr
  -m, --message stringArray   Commit message (repeatable; multiple -m are joined git-style into subject + body; required unless --auto-write)
      --no-drain              Do not wait for camp's queued commits first
      --no-edit               Amend without editing the commit message (requires --amend)
  -p, --project string        Operate on a specific project/submodule path
      --sub                   Operate on the submodule detected from current directory
      --workitem string       explicit workitem selector for the commit tag (overrides cwd-based resolution)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp completion

Generate the autocompletion script for the specified shell

### Synopsis

Generate the autocompletion script for camp for the specified shell.
See each sub-command's help for details on how to use the generated script.


### Options

```
  -h, --help   help for completion
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp completion bash

Generate the autocompletion script for bash

### Synopsis

Generate the autocompletion script for the bash shell.

This script depends on the 'bash-completion' package.
If it is not installed already, you can install it via your OS's package manager.

To load completions in your current shell session:

	source <(camp completion bash)

To load completions for every new session, execute once:

#### Linux:

	camp completion bash > /etc/bash_completion.d/camp

#### macOS:

	camp completion bash > $(brew --prefix)/etc/bash_completion.d/camp

You will need to start a new shell for this setup to take effect.


```
camp completion bash
```

### Options

```
  -h, --help              help for bash
      --no-descriptions   disable completion descriptions
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp completion fish

Generate the autocompletion script for fish

### Synopsis

Generate the autocompletion script for the fish shell.

To load completions in your current shell session:

	camp completion fish | source

To load completions for every new session, execute once:

	camp completion fish > ~/.config/fish/completions/camp.fish

You will need to start a new shell for this setup to take effect.


```
camp completion fish [flags]
```

### Options

```
  -h, --help              help for fish
      --no-descriptions   disable completion descriptions
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp completion powershell

Generate the autocompletion script for powershell

### Synopsis

Generate the autocompletion script for powershell.

To load completions in your current shell session:

	camp completion powershell | Out-String | Invoke-Expression

To load completions for every new session, add the output of the above command
to your powershell profile.


```
camp completion powershell [flags]
```

### Options

```
  -h, --help              help for powershell
      --no-descriptions   disable completion descriptions
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp completion zsh

Generate the autocompletion script for zsh

### Synopsis

Generate the autocompletion script for the zsh shell.

If shell completion is not already enabled in your environment you will need
to enable it.  You can execute the following once:

	echo "autoload -U compinit; compinit" >> ~/.zshrc

To load completions in your current shell session:

	source <(camp completion zsh)

To load completions for every new session, execute once:

#### Linux:

	camp completion zsh > "${fpath[1]}/_camp"

#### macOS:

	camp completion zsh > $(brew --prefix)/share/zsh/site-functions/_camp

You will need to start a new shell for this setup to take effect.


```
camp completion zsh [flags]
```

### Options

```
  -h, --help              help for zsh
      --no-descriptions   disable completion descriptions
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp concepts

List configured concepts

```
camp concepts [flags]
```

### Options

```
  -h, --help   help for concepts
      --json   emit a structured JSON result
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp copy

Copy a file or directory within the camp

### Synopsis

Copy a file or directory within the current camp.

Paths are resolved relative to the current directory, matching standard
'cp' behavior and tab completion.

Use @ prefix for camp shortcuts (e.g., @p/fest, @f/active/).
Available shortcuts are defined in camp config.

If the destination is an existing directory or ends with '/', the source
is placed inside it with the same basename. Directories are copied
recursively.

```
camp copy <src> <dest> [flags]
```

### Examples

```
  camp copy myfile.md ../docs/
  camp cp @f/active/my-fest/OVERVIEW.md @d/
  camp cp @w/design/active/ @w/explore/backup/
```

### Options

```
  -f, --force   Overwrite destination without prompting
  -h, --help    help for copy
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp create

Create a new camp at the default camps directory

### Synopsis

Create a new camp at <campaigns_dir>/<name>/, using the same scaffolding as 'camp init', and records the scaffold as the workspace's first commit. The default camps directory is ~/campaigns/ and can be configured via 'camp settings' or by editing the campaigns_dir field in ~/.obey/campaign/config.json.

```
camp create <name> [flags]
```

### Examples

```
  camp create my-project
  camp create my-project -d "Description" -m "Mission"
  camp create my-project --path ~/Dev/sandbox
  camp create my-project --dry-run
```

### Options

```
  -d, --description string   Camp description
      --dry-run              Show what would be done without creating anything
  -h, --help                 help for create
  -m, --mission string       Camp mission statement
  -n, --name string          Camp display name (defaults to <name> positional)
      --no-git               Skip git repository initialization
      --no-skills            Skip linking camp skills into .claude/skills and .agents/skills
      --org string           Assign the new camp to this org (created if new; defaults to the fallback org)
      --path string          Override the base camps directory (camp created at <path>/<name>/)
  -t, --type string          Camp type (product, research, tools, personal) (default "product")
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp date

Append date suffix to file or directory name

### Synopsis

Append a date suffix to a file or directory name.

Renames a file or directory by appending a date to its name.
Shows a preview of the rename and asks for confirmation.

Date source (in priority order):
  --mtime    Use the file's last modified date
  --ago N    Use today minus N days
  (default)  Use today's date

Examples:
  camp date old-project              # old-project -> old-project-2026-01-27
  camp date ./docs/archive.md        # archive.md -> archive-2026-01-27.md
  camp date old-project --yes        # Skip confirmation
  camp date old-project --ago 3      # Use date from 3 days ago
  camp date old-project --mtime      # Use file's last modified date
  camp date old-project -f 20060102  # Use different date format

```
camp date <path> [flags]
```

### Options

```
  -a, --ago int         Use date from N days ago
      --dry-run         Show what would be done without making changes
  -f, --format string   Date format (Go time format) (default "2006-01-02")
  -h, --help            help for date
  -m, --mtime           Use file's last modified date
  -y, --yes             Skip confirmation prompt
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp detach

Remove the current camp's attachment binding

### Synopsis

Remove the current camp's binding from the .camp attachment marker.

Refuses on linked-project markers; use 'camp project unlink' for those.
The user-managed symlink (if any) is not modified. If run outside any camp,
the entire attachment marker is removed.

On an attachment shared by several camps this removes only the current
camp's binding; the others keep resolving. Detaching the camp that a
bare cd into the shared target resolved to shifts that fallback to the next
remaining camp.

Examples:
  camp detach docs/examples/external-repo
  camp detach ~/scratch/notes-link

```
camp detach <path> [flags]
```

### Options

```
  -h, --help   help for detach
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp doctor

Diagnose and fix camp health issues

### Synopsis

Check camp for common issues and optionally fix them.

CHECKS PERFORMED:
  orphan      Orphaned gitlinks in index (no .gitmodules entry)
  url         URL consistency between .gitmodules and .git/config
  integrity   Submodule integrity (empty/broken directories)
  head        HEAD states (detached with local work)
  working     Working directory cleanliness
  commits     Parent-submodule commit alignment
  lock        Stale git index.lock files
  jobs        Failed, stuck, or lost deferred commits

EXIT CODES:
  0  All checks passed (no warnings or errors)
  1  Warnings or errors found
  2  Usage error (bad flags or args)
  3  Fix attempted but some issues remain

EXAMPLES:
  # Run all checks
  camp doctor

  # Attempt automatic fixes
  camp doctor --fix

  # Run URL check only
  camp doctor -c url

  # Detailed output
  camp doctor --verbose

  # JSON output for scripting
  camp doctor --json

```
camp doctor [flags]
```

### Options

```
  -c, --check strings     Run specific check(s) only (orphan, url, integrity, head, working, commits, lock, artifacts, jobs, bigfiles)
  -f, --fix               Attempt automatic fixes for detected issues
  -h, --help              help for doctor
      --json              Output results as JSON
      --no-drain          Do not wait for camp's queued commits first
      --submodules-only   Only check submodule health
  -v, --verbose           Show detailed information for each check
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp dungeon

Manage the camp dungeon

### Synopsis

Manage the camp dungeon - a holding area for uncertain work.

The dungeon is where you put work you're unsure about or want out of the way.
It keeps items visible without them competing for your attention.

Commands:
  add     Initialize dungeon structure with documentation
  crawl   Interactive review and archival of dungeon contents
  explore Browse finished work across every dungeon
  list    List dungeon items (agent-friendly)
  move    Move items between dungeon statuses (agent-friendly)

Examples:
  camp dungeon add                        Initialize the dungeon
  camp dungeon explore                    Browse finished work in every dungeon
  camp dungeon crawl                      Review and archive dungeon items
  camp dungeon list                       List dungeon root items
  camp dungeon list --triage              List parent items eligible for triage
  camp dungeon move old-feature archived  Move item to archived status

```
camp dungeon [flags]
```

### Options

```
  -h, --help   help for dungeon
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp dungeon add

Initialize dungeon structure

### Synopsis

Initialize the dungeon directory with documentation and structure.

Creates the dungeon directory with:
  - OBEY.md: Documentation explaining the dungeon's purpose
  - completed/: Successfully finished work
  - archived/: Preserved for history, truly done
  - someday/: Low priority, might revisit

Initialize the dungeon directory structure directly, without requiring
workflow setup (no .workflow.yaml, active/, or ready/ directories).
Useful when you only need a dungeon for idea capture or temporary holding.

This operation is idempotent - running it multiple times is safe.
Use --force to overwrite existing files.

```
camp dungeon add [flags]
```

### Examples

```
  camp dungeon add          Initialize dungeon (skip existing files)
  camp dungeon add --force  Overwrite existing documentation
```

### Options

```
  -f, --force   Overwrite existing files
  -h, --help    help for add
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp dungeon crawl

Interactive dungeon review

### Synopsis

Interactively review and archive dungeon contents.

Without flags, auto-detects what to crawl:
  - Parent items exist → triage mode (move items into dungeon)
  - Dungeon items exist → inner mode (keep/archive dungeon items)
  - Both exist → runs triage first, then inner

Use --triage or --inner to force a specific mode.

For each item, you'll be prompted to decide its fate.
Triage mode includes a route-to-docs action for existing camp-root docs/<subdirectory>.
Statistics are gathered when available (requires scc or fest).
All decisions are logged to crawl.jsonl for history.

Examples:
  camp dungeon crawl            Auto-detect mode
  camp dungeon crawl --triage   Force triage mode only
  camp dungeon crawl --inner    Force inner mode only

```
camp dungeon crawl [flags]
```

### Options

```
  -h, --help     help for crawl
      --inner    Force inner mode (review dungeon items)
      --triage   Force triage mode (review parent items)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp dungeon explore

Browse finished work across every dungeon

### Synopsis

Browse finished work across every dungeon in this camp.

The feed is newest day first. Each row shows the work, the day it was put in
the dungeon, and which dungeon it came from. Festivals with a replay show that
replay on the focused row. The opening lens is finished work: completed and
done.

Keys in the feed:

  j/k, up/down      move
  ctrl+u/d          move half a page
  enter             read the item
  g                 jump the shell to the item; needs shell integration
  [ ], left/right   previous or next dungeon
  s                 next status lens
  /                 filter by text; enter applies, esc cancels
  space             play or pause the replay
  y                 copy the item path
  r                 rescan the camp
  ?                 show or close the full key list
  q, esc, ctrl+c    quit

Keys in the reader:

  j/k, up/down      scroll, or move through a listing
  ctrl+u/d          scroll half a page
  enter             open the selected document
  g                 jump the shell to the item
  y                 copy the document path
  esc, q            back to the feed

Replays draw in Kitty, Ghostty, WezTerm, and iTerm. The automatic choice is
off inside an editor's terminal (Neovim, Vim, Emacs) and in any terminal it
does not recognize; --images kitty or --images iterm forces a protocol there.
Inside tmux, screen, or zellij no replay is drawn, whatever --images says:
an image written there does not reach the terminal. With NO_COLOR set or
--no-color given, output is plain and no replay is drawn, whatever --images
says.

  camp dungeon explore
  camp dungeon explore --status archived
  camp dungeon explore --dungeon Festivals --query FA0024
  camp dungeon explore --json --since 2026-09-01

A pipe, or --json, prints the same index and does not open the feed.

--status takes a lens or the name of a status directory. A directory named
like a lens that means something else (finished, all) is selected with a
trailing slash: --status all/.

```
camp dungeon explore [flags]
```

### Options

```
      --dungeon string   Dungeon lens: all, a label, or a camp-relative dungeon path (default "all")
  -h, --help             help for explore
      --images string    Replay rendering: auto, kitty, iterm, or off; always off with NO_COLOR or --no-color, and inside tmux, screen, or zellij (default "auto")
      --json             Print the feed as JSON
      --no-media         Do not draw replays
      --query string     Case-insensitive substring matched against title, id, summary, dungeon, and path
      --since string     Include items put in the dungeon on or after this YYYY-MM-DD date
      --status string    Status lens: finished, completed, done, archived, someday, killed, holding, all, or a status directory name; a trailing slash (all/) always means the directory (default "finished")
      --until string     Include items put in the dungeon on or before this YYYY-MM-DD date
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp dungeon list

List dungeon items

### Synopsis

List items in the dungeon or parent items eligible for triage.

By default, lists items at the dungeon root (items already in the dungeon).
Use --triage to list parent directory items that could be moved into the dungeon.
The command resolves dungeon context by walking from the current directory up to
camp root and using the nearest available dungeon.

OUTPUT FORMATS:
  table (default)   Human-readable table with columns
  simple            Names only, one per line (for scripting)
  json              Full metadata in JSON format

Examples:
  camp dungeon list                  List dungeon root items
  camp dungeon list --triage         List parent items eligible for triage
  cd workflow/design/subdir && camp dungeon list  Uses nearest dungeon context from nested path
  camp dungeon list --json           JSON output for scripting
  camp dungeon list -f json          JSON output for scripting
  camp dungeon list -f simple        Names only, pipe to other commands

```
camp dungeon list [flags]
```

### Options

```
  -f, --format string   Output format: table, simple, json (default "table")
  -h, --help            help for list
      --json            Output as JSON (shorthand for --format json)
      --triage          List parent items eligible for triage into dungeon
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp dungeon migrate

Convert every camp dungeon to the hidden .dungeon spelling

### Synopsis

Convert every dungeon in this camp from "dungeon" to ".dungeon".

New camps hide the dungeon so it stops being the first thing newcomers ask
about. This converts a camp made before that change. A camp uses one
spelling throughout, so the sweep covers every dungeon at once: the camp
root, festivals/, .campaign/intents/, .campaign/quests/, and each workflow
type. Dungeons are discovered on disk, so locations added since this command
was written are included too.

The move goes through git, so history and rename detection survive, and lands
as a single commit you can revert.

projects/ is never touched. Projects own their own trees, and a source
directory named "dungeon" inside one is not a camp dungeon.

Release ordering matters when a camp contains festivals/: this command
also renames festivals/dungeon. Do not run it against a camp used by a
fest build that does not understand .dungeon. Land fest#274 and ship a fest
release with the matching support before making this migration available to
users.

Nothing is moved unless everything can be: if any location holds both
spellings, or a .dungeon is already in the way, the command reports it and
exits without changing anything.

```
camp dungeon migrate [flags]
```

### Examples

```
  camp dungeon migrate            Convert and commit
  camp dungeon migrate --dry-run  Show what would move, change nothing
  camp dungeon migrate --no-commit  Convert, leave the changes staged
```

### Options

```
      --dry-run     Show what would move without changing anything
  -h, --help        help for migrate
      --no-commit   Move the directories but do not commit
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp dungeon move

Move dungeon items between statuses

### Synopsis

Move items within the dungeon or from the parent directory into the dungeon.

By default, moves an item already in the dungeon root to a status directory.
When the item exists in the parent directory and not in the dungeon root, the
command automatically treats it as triage work and moves it into the dungeon.
Use --triage to force a parent-directory move.
With --triage and --to-docs, routes items to an existing camp-root docs/<subdirectory>.
With --workitem, resolves a camp workitem from anywhere and moves its directory
into the workitem type's local dungeon.
Moves are always auto-committed so dungeon history remains auditable.

Statuses: completed, archived, someday

Batch: pass several items followed by one shared status to move them together
(default, --triage, and --to-docs modes). Every item is validated before any
move is applied, so an invalid item aborts the whole sweep. --workitem accepts a
single item per invocation.

Dry run: --dry-run resolves and validates exactly as a real move would, prints
the source -> destination for each item, and exits without touching the
filesystem or creating a commit. Add --json for a machine-readable plan.

Examples:
  camp dungeon move old-feature archived         Move dungeon item to archived
  camp dungeon move stale-doc completed          Move dungeon item to completed
  camp dungeon move a b c archived               Move three items to archived (batch)
  camp dungeon move a b c completed --dry-run    Preview the sweep, change nothing
  camp dungeon move old-project --triage         Move parent item into dungeon root
  camp dungeon move old-project archived --triage Move parent item directly to archived
  camp dungeon move stale-note.md --triage --to-docs architecture/api Route to docs subdirectory
  camp dungeon move feature-slug archived --workitem Move workitem directory to its local archive

```
camp dungeon move <item>... [status] [flags]
```

### Options

```
      --dry-run          Preview the move(s) without touching the filesystem or creating a commit
  -h, --help             help for move
      --json             Emit the dry-run plan as JSON (requires --dry-run)
      --to-docs string   Route triage item into an existing camp-root docs/<subdir> (requires --triage)
      --triage           Move from parent directory (not from dungeon root)
      --workitem         Resolve item as a camp workitem and move its directory to the local dungeon
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp festivals

List festivals across camps, filtered by org/tag

### Synopsis

Aggregate festivals across camps, filtered by camp org/tag.

Selects camps from the registry by --org and --tag (AND), then composes
'fest list --json' in each matching camp and aggregates the result. The
camp set defaults to active camps; --all-campaigns includes inactive and
reference camps. Festival-level flags (--status, --all, --since, --until,
--sort) are passed through to each underlying 'fest list'.

Runs one 'fest list' per matching camp (sequentially); camps without a
festivals/ workspace contribute nothing. Read-only.

```
camp festivals [flags]
```

### Examples

```
  camp festivals --org obey
  camp festivals --org obey --status active
  camp festivals --tag paid-work --all-campaigns --json
```

### Options

```
      --all             Include completed/dungeon festivals, passed to fest list
      --all-campaigns   Include inactive/reference camps (default: active only)
  -h, --help            help for festivals
  -i, --interactive     Open the interactive festivals browser
      --json            Output as JSON
      --org string      Only camps in this org
      --since string    Festivals created on or after this date, passed to fest list
      --sort string     Festival sort, passed to fest list
      --status string   Festival status filter, passed to fest list
      --tag strings     Only camps carrying this tag (repeat for AND)
      --until string    Festivals created on or before this date, passed to fest list
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp fresh

Post-merge branch cycling: sync to default branch and optionally create a new working branch

### Synopsis

Reset one or more projects to a fresh state after merging a PR.

Performs the post-merge cycle: checkout the default branch, fetch origin,
sync to the remote default while preserving local-only commits, prune merged
branches, and optionally create a new working branch.

Auto-detects the current project from your working directory, or accepts a
single project name. Use --list to cycle a specific set of projects in one
run, or 'camp fresh all' to cycle every project submodule in the camp.

OUTSIDE A CAMP

Run with no project name inside a git repository that is not part of a camp,
and camp fresh links that repository into a camp as a project, says so in one
line, and runs the normal cycle. The repository stays where it is: the link is
a shortcut at projects/<name> in the camp and a .camp attachment marker in the
repository, kept out of git status. 'camp project unlink' reverses it.

The repository is linked into the camp named festival. With no registered
camps, that starter camp is created first, the way 'camp setup' creates it.
With registered camps and none named festival, camp fresh stops and asks for
--campaign rather than guessing. From a secondary git worktree, the main
checkout is the project that gets linked.

--dry-run never links and never creates a camp: it prints what would be
linked, then the plan. --no-link turns linking off, so an unlinked repository
is an error.

Without configuration, syncs to the default branch and prunes.
Configure .campaign/settings/fresh.yaml to set a default working branch, or
follow-up command workflows (install, build, bootstrap, ...) to run once the
cycle succeeds. Manage those with 'camp fresh configure'. Inspect the resolved
sequence with 'camp fresh show-workflow [project-name]'.

WORKITEM COMPLETION

Two fresh.yaml settings decide what happens to workitems whose work looks done:

  completed_runs     Tier 1, once per run, camp-root scoped. "prompt"
                     (default) asks per workitem on a TTY and reports otherwise,
                     "report" prints a read-only banner and the reason for every
                     non-move, "sweep" promotes automatically (the pre-2026-08
                     behavior), "off" skips it. This is the same work
                     'camp workitem sweep' performs.
  merged_workitems   The landed pass, once per run after tier 1. A workitem
                     whose primary links' work is on their default branches
                     (merged worktree branches, or WI- tagged commits landed
                     directly) is inferred evidence, so it never auto-promotes:
                     "prompt" asks on a TTY and reports otherwise, "report"
                     prints the exact promote commands, "off" reads no git.
                     Skip is remembered until newer work lands. Only items
                     with a primary link are checked ('camp workitem link'):
                     tagged commits alone do not say which repositories hold
                     an item's work. Items whose workflow run is active, or
                     whose latest run has not completed, are skipped: their
                     own loop says they are still in progress.

When prune deletes a linked worktree's branch and the deletion proves work
merged, camp records the merge on that link, whatever merged_workitems says:
that is a fact, not a decision. Proof is a squash or patch-id match, a merged
pull request head, the item's tagged commits on the default branch, a tip
that arrived with this run's pull, or a tip committed at or after the link
was created that reached the default branch through a merge; for those two,
no other branch may share or build on the tip. A branch with no commits of
its own, a worktree linked after its commits, or an untagged local
fast-forward is not proof; such items are held with the promote command. Only tags carrying this
camp's id count.

completed_runs asks rather than sweeps because a completed workflow run is not
the same claim for every kind of work. For a bug or a chore the loop was the
work. For explore and research it means findings now exist and need a home, so
the prompt offers to route them into docs/ instead of burying them. For a design
it means a specification exists that nobody has built yet, so a completed run
never promotes one on its own: the landed pass asks once its linked work has
landed, and lists a design with no linked project so you can link or promote it.

Both settings are configured in fresh.yaml, not by flags. See
'camp fresh configure'.

Examples:
  camp fresh                            # Sync current project (checkout default, fetch, prune)
  camp fresh --branch develop           # Sync and create develop branch
  camp fresh camp -b feat/new-thing     # Sync camp project, create feature branch
  camp fresh --list camp,fest,festival  # Sync a specific set of projects
  camp fresh --no-prune                 # Sync without pruning
  camp fresh --no-follow-up             # Sync without running configured follow-ups
  camp fresh --dry-run                  # Preview what would happen (follow-ups listed, not run)
  camp fresh --campaign work            # In an unlinked repository: link it into the camp named work, then sync
  camp fresh --no-link                  # In an unlinked repository: fail instead of linking

  camp fresh --branch feat/aggregate-CW0003 --cleanup-stack
                                        # Switch to an existing aggregate branch and
                                        # remove child worktrees merged into it
                                        # (ancestry or squash/patch-id). Refuses
                                        # main/master unless --allow-default-target.
                                        # Worktrees whose branches also landed on
                                        # the default branch are skipped (not stack
                                        # children). The default-branch prune still
                                        # runs first; pass --no-prune to skip it.
  camp fresh --branch feat/aggregate-CW0003 --cleanup-stack --dry-run
                                        # Preview the stack cleanup plan without removing anything

```
camp fresh [project-name] [flags]
```

### Options

```
      --allow-default-target   Permit --cleanup-stack against the default branch (main/master). Without this, cleanup-stack refuses default-branch targets because every merged feature worktree would look like a stack child
  -b, --branch string          Branch to create after syncing (overrides config)
  -c, --campaign string        Camp to link an unlinked repository into, by name or ID (ignored when already linked or inside a camp)
      --cleanup-stack          Target an existing aggregate branch and remove child worktrees merged into it by ancestry or squash (requires --branch; refuses the default branch unless --allow-default-target)
  -n, --dry-run                Preview without making changes
  -h, --help                   help for fresh
      --interaction-json       Stream Fresh output and native UI questions as NDJSON; read answers from stdin
      --list strings           Comma-separated set of projects to cycle in one run
      --no-branch              Skip branch creation even if configured
      --no-drain               Do not wait for camp's queued commits first
      --no-follow-up           Skip configured follow-up command workflows
      --no-link                Never link an unlinked repository into a camp; fail with 'not in a camp' instead
      --no-prune               Skip pruning merged branches
      --no-push                Skip pushing the new branch upstream
  -p, --project string         Project name (auto-detected from cwd)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp fresh all

Run fresh across all project submodules

### Synopsis

Run the fresh cycle (fetch and safely sync default, prune, optional branch)
across every project submodule in the camp.

Examples:
  camp fresh all                     # Sync all projects
  camp fresh all --branch develop    # Sync all and create develop branch
  camp fresh all --dry-run           # Preview across all projects
  camp fresh all --no-prune          # Sync without pruning

```
camp fresh all [flags]
```

### Options

```
  -h, --help               help for all
      --interaction-json   Stream Fresh output and native UI questions as NDJSON; read answers from stdin
      --no-drain           Do not wait for camp's queued commits first
```

### Options inherited from parent commands

```
      --allow-default-target   Permit --cleanup-stack against the default branch (main/master). Without this, cleanup-stack refuses default-branch targets because every merged feature worktree would look like a stack child
  -b, --branch string          Branch to create after syncing (overrides config)
      --cleanup-stack          Target an existing aggregate branch and remove child worktrees merged into it by ancestry or squash (requires --branch; refuses the default branch unless --allow-default-target)
  -n, --dry-run                Preview without making changes
      --no-branch              Skip branch creation even if configured
      --no-color               disable colored output
      --no-follow-up           Skip configured follow-up command workflows
      --no-prune               Skip pruning merged branches
      --no-push                Skip pushing the new branch upstream
```
---

## camp fresh configure

Configure the camp fresh workflow

### Synopsis

Configure what camp fresh does after a merge. Configuration lives in
.campaign/settings/fresh.yaml, as camp-wide defaults plus optional
per-project overrides.

Run without a subcommand to open the interactive setup for humans, which
groups the fresh sequence by what you can change about each step:

  Sync        checkout, fetch, and safe default-branch realignment; always runs
  Settings    branch, push_upstream, prune, and prune_remote
  Follow-ups  your own commands, run after a successful cycle

Press enter on a settings step to change it, and a/e/d/K/J on a follow-up to
add, edit, delete, or reorder it. prune and prune_remote are camp-wide,
so they are changed under Global defaults rather than under a project.

The subcommands cover follow-ups and settings for scripts, agents, and the
Festival app. prune and prune_remote stay camp-wide: configure set refuses
a project scope for those keys the same way the TUI redirects them to Global
defaults.

The interactive setup opens on the project you are standing in, resolved the
same way camp fresh picks its target, so the overrides you edit are the ones
that run. Pass --project to open on a different project, and edit the global
defaults by selecting them in the left pane.

Examples:
  camp fresh configure
  camp fresh configure --project camp
  camp fresh show-workflow camp
  camp fresh show-workflow camp --json
  camp fresh configure show
  camp fresh configure set prune --action off
  camp fresh configure set branch --action branch --value feat/next --project camp
  camp fresh configure add install --run "npm install"
  camp fresh configure edit install --run "npm ci"
  camp fresh configure add build --run "go build ./..." --project camp --dir cmd/camp
  camp fresh configure move build --up --project camp
  camp fresh configure remove install
  camp fresh configure remove build --project camp

```
camp fresh configure [flags]
```

### Options

```
  -h, --help             help for configure
      --project string   Open the setup on a project scope (default: detected from the current directory)
```

### Options inherited from parent commands

```
      --allow-default-target   Permit --cleanup-stack against the default branch (main/master). Without this, cleanup-stack refuses default-branch targets because every merged feature worktree would look like a stack child
  -b, --branch string          Branch to create after syncing (overrides config)
      --cleanup-stack          Target an existing aggregate branch and remove child worktrees merged into it by ancestry or squash (requires --branch; refuses the default branch unless --allow-default-target)
  -n, --dry-run                Preview without making changes
      --no-branch              Skip branch creation even if configured
      --no-color               disable colored output
      --no-follow-up           Skip configured follow-up command workflows
      --no-prune               Skip pruning merged branches
      --no-push                Skip pushing the new branch upstream
```
---

## camp fresh configure add

Add a follow-up command workflow step

```
camp fresh configure add <name> [flags]
```

### Options

```
      --continue-on-error   Keep running later follow-ups if this step fails
      --dir string          Directory relative to the project root to run the command in
  -h, --help                help for add
      --project string      Scope this follow-up to a single project (default: global)
      --run string          Command to run for this follow-up step (required)
```

### Options inherited from parent commands

```
      --allow-default-target   Permit --cleanup-stack against the default branch (main/master). Without this, cleanup-stack refuses default-branch targets because every merged feature worktree would look like a stack child
  -b, --branch string          Branch to create after syncing (overrides config)
      --cleanup-stack          Target an existing aggregate branch and remove child worktrees merged into it by ancestry or squash (requires --branch; refuses the default branch unless --allow-default-target)
  -n, --dry-run                Preview without making changes
      --no-branch              Skip branch creation even if configured
      --no-color               disable colored output
      --no-follow-up           Skip configured follow-up command workflows
      --no-prune               Skip pruning merged branches
      --no-push                Skip pushing the new branch upstream
```
---

## camp fresh configure edit

Edit a follow-up command workflow step

### Synopsis

Update a follow-up in place, keeping its position in the sequence.

On a project that still inherits the global list, editing forks that list
into a project override the same way the interactive setup does.

Pass --name to rename the step. --run is required so the command being
saved is explicit rather than inferred from a previous value.

```
camp fresh configure edit <name> [flags]
```

### Options

```
      --continue-on-error   Keep running later follow-ups if this step fails
      --dir string          Directory relative to the project root to run the command in
  -h, --help                help for edit
      --name string         Rename the follow-up
      --project string      Scope this follow-up to a single project (default: global)
      --run string          Command to run for this follow-up step (required)
```

### Options inherited from parent commands

```
      --allow-default-target   Permit --cleanup-stack against the default branch (main/master). Without this, cleanup-stack refuses default-branch targets because every merged feature worktree would look like a stack child
  -b, --branch string          Branch to create after syncing (overrides config)
      --cleanup-stack          Target an existing aggregate branch and remove child worktrees merged into it by ancestry or squash (requires --branch; refuses the default branch unless --allow-default-target)
  -n, --dry-run                Preview without making changes
      --no-branch              Skip branch creation even if configured
      --no-color               disable colored output
      --no-follow-up           Skip configured follow-up command workflows
      --no-prune               Skip pruning merged branches
      --no-push                Skip pushing the new branch upstream
```
---

## camp fresh configure move

Move a follow-up command workflow step

```
camp fresh configure move <name> [flags]
```

### Options

```
      --down             Move the step later in the workflow
  -h, --help             help for move
      --project string   Scope the move to a single project (default: global)
      --up               Move the step earlier in the workflow
```

### Options inherited from parent commands

```
      --allow-default-target   Permit --cleanup-stack against the default branch (main/master). Without this, cleanup-stack refuses default-branch targets because every merged feature worktree would look like a stack child
  -b, --branch string          Branch to create after syncing (overrides config)
      --cleanup-stack          Target an existing aggregate branch and remove child worktrees merged into it by ancestry or squash (requires --branch; refuses the default branch unless --allow-default-target)
  -n, --dry-run                Preview without making changes
      --no-branch              Skip branch creation even if configured
      --no-color               disable colored output
      --no-follow-up           Skip configured follow-up command workflows
      --no-prune               Skip pruning merged branches
      --no-push                Skip pushing the new branch upstream
```
---

## camp fresh configure remove

Remove a follow-up command workflow step

```
camp fresh configure remove <name> [flags]
```

### Options

```
  -h, --help             help for remove
      --project string   Scope removal to a single project (default: global)
```

### Options inherited from parent commands

```
      --allow-default-target   Permit --cleanup-stack against the default branch (main/master). Without this, cleanup-stack refuses default-branch targets because every merged feature worktree would look like a stack child
  -b, --branch string          Branch to create after syncing (overrides config)
      --cleanup-stack          Target an existing aggregate branch and remove child worktrees merged into it by ancestry or squash (requires --branch; refuses the default branch unless --allow-default-target)
  -n, --dry-run                Preview without making changes
      --no-branch              Skip branch creation even if configured
      --no-color               disable colored output
      --no-follow-up           Skip configured follow-up command workflows
      --no-prune               Skip pruning merged branches
      --no-push                Skip pushing the new branch upstream
```
---

## camp fresh configure set

Set a camp fresh workflow setting

### Synopsis

Change a fresh.yaml settings key without opening the interactive TUI.

Keys:
  branch          working branch created after sync
  push_upstream   push the working branch with --set-upstream
  prune           prune merged branches (camp-wide)
  prune_remote    prune stale remote tracking refs (camp-wide)

Actions:
  inherit     clear the key (project inherits global; global restores the built-in)
  on / off    write an explicit bool
  no-branch   stay on the default branch
  branch      create a working branch; requires --value

prune and prune_remote are camp-wide. Pass them without --project.

Examples:
  camp fresh configure set prune --action off
  camp fresh configure set branch --action branch --value feat/next --project camp
  camp fresh configure set push_upstream --action inherit --project camp
  camp fresh configure set branch --action no-branch

```
camp fresh configure set <key> [flags]
```

### Options

```
      --action string    inherit, on, off, no-branch, or branch (required)
  -h, --help             help for set
      --json             emit a structured JSON result
      --project string   Project scope (default: global)
      --value string     Branch name when --action branch
```

### Options inherited from parent commands

```
      --allow-default-target   Permit --cleanup-stack against the default branch (main/master). Without this, cleanup-stack refuses default-branch targets because every merged feature worktree would look like a stack child
  -b, --branch string          Branch to create after syncing (overrides config)
      --cleanup-stack          Target an existing aggregate branch and remove child worktrees merged into it by ancestry or squash (requires --branch; refuses the default branch unless --allow-default-target)
  -n, --dry-run                Preview without making changes
      --no-branch              Skip branch creation even if configured
      --no-color               disable colored output
      --no-follow-up           Skip configured follow-up command workflows
      --no-prune               Skip pruning merged branches
      --no-push                Skip pushing the new branch upstream
```
---

## camp fresh configure show

Show configured follow-up workflows

```
camp fresh configure show [flags]
```

### Options

```
  -h, --help   help for show
```

### Options inherited from parent commands

```
      --allow-default-target   Permit --cleanup-stack against the default branch (main/master). Without this, cleanup-stack refuses default-branch targets because every merged feature worktree would look like a stack child
  -b, --branch string          Branch to create after syncing (overrides config)
      --cleanup-stack          Target an existing aggregate branch and remove child worktrees merged into it by ancestry or squash (requires --branch; refuses the default branch unless --allow-default-target)
  -n, --dry-run                Preview without making changes
      --no-branch              Skip branch creation even if configured
      --no-color               disable colored output
      --no-follow-up           Skip configured follow-up command workflows
      --no-prune               Skip pruning merged branches
      --no-push                Skip pushing the new branch upstream
```
---

## camp fresh show-workflow

Show the fresh cycle and configured follow-up steps

### Synopsis

Show the ordered steps camp fresh will use, including disabled steps
and the follow-up commands resolved for a project.

With no project name, the global defaults are shown. Pass a project name to
include its branch, pruning, and follow-up overrides. Use --json for the
stable machine-readable contract the Festival app and scripts share with
the configure TUI.

```
camp fresh show-workflow [project-name] [flags]
```

### Options

```
  -h, --help   help for show-workflow
      --json   emit a structured JSON result
```

### Options inherited from parent commands

```
      --allow-default-target   Permit --cleanup-stack against the default branch (main/master). Without this, cleanup-stack refuses default-branch targets because every merged feature worktree would look like a stack child
  -b, --branch string          Branch to create after syncing (overrides config)
      --cleanup-stack          Target an existing aggregate branch and remove child worktrees merged into it by ancestry or squash (requires --branch; refuses the default branch unless --allow-default-target)
  -n, --dry-run                Preview without making changes
      --no-branch              Skip branch creation even if configured
      --no-color               disable colored output
      --no-follow-up           Skip configured follow-up command workflows
      --no-prune               Skip pruning merged branches
      --no-push                Skip pushing the new branch upstream
```
---

## camp gather

Gather related work into unified items

### Synopsis

Gather related work into unified items.

Available sources:
  feedback    Import feedback observations from festivals into intents
  design      Combine selected design workitems into one gathered package
  explore     Combine selected explore workitems into one gathered package

For gathering intents by tag, hashtag, or similarity, see 'camp intent gather'.

```
camp gather [flags]
```

### Options

```
  -h, --help   help for gather
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp gather design

Combine selected design workitems into one gathered package

### Synopsis

Combine selected design workitems into one gathered package.

Sources are always chosen explicitly: pass 2 or more selectors (stable id,
key, path, or directory slug), or run with no arguments in a terminal for an
interactive picker. There is no automatic discovery mode.

The gather process:
  1. Create workflow/design/<slug>/ with a fresh .workitem and a
     generated README.md indexing the gathered packages
  2. Move each source directory inside the new package (git history follows
     the rename)
  3. Stamp gathered_into/gathered_at on each source .workitem
  4. Migrate manual priority state and re-home workitem links
  5. Rewrite camp markdown and quest links that pointed at the sources
  6. Commit the move (unless --no-commit)

Moved sources stop appearing as separate workitems because discovery only
scans the top level of workflow/design/.

Examples:
  camp gather design pkg-one pkg-two --title "Unified topic"
  camp gather design pkg-one pkg-two pkg-three -t "Unified topic" --slug unified-topic
  camp gather design                # interactive picker (TTY only)
  camp gather design pkg-one pkg-two -t "Unified topic" --dry-run

```
camp gather design [selectors...] [flags]
```

### Options

```
      --dry-run        Print the planned gather, change nothing
      --force          Gather sources even when one has an active workflow run
  -h, --help           help for design
      --json           Output result as a single JSON object
      --no-commit      Skip the auto-commit
      --slug string    Directory slug override (default: derived from title)
  -t, --title string   Title for the gathered workitem (required unless prompted interactively)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp gather explore

Combine selected explore workitems into one gathered package

### Synopsis

Combine selected explore workitems into one gathered package.

Sources are always chosen explicitly: pass 2 or more selectors (stable id,
key, path, or directory slug), or run with no arguments in a terminal for an
interactive picker. There is no automatic discovery mode.

The gather process:
  1. Create workflow/explore/<slug>/ with a fresh .workitem and a
     generated README.md indexing the gathered packages
  2. Move each source directory inside the new package (git history follows
     the rename)
  3. Stamp gathered_into/gathered_at on each source .workitem
  4. Migrate manual priority state and re-home workitem links
  5. Rewrite camp markdown and quest links that pointed at the sources
  6. Commit the move (unless --no-commit)

Moved sources stop appearing as separate workitems because discovery only
scans the top level of workflow/explore/.

Examples:
  camp gather explore pkg-one pkg-two --title "Unified topic"
  camp gather explore pkg-one pkg-two pkg-three -t "Unified topic" --slug unified-topic
  camp gather explore                # interactive picker (TTY only)
  camp gather explore pkg-one pkg-two -t "Unified topic" --dry-run

```
camp gather explore [selectors...] [flags]
```

### Options

```
      --dry-run        Print the planned gather, change nothing
      --force          Gather sources even when one has an active workflow run
  -h, --help           help for explore
      --json           Output result as a single JSON object
      --no-commit      Skip the auto-commit
      --slug string    Directory slug override (default: derived from title)
  -t, --title string   Title for the gathered workitem (required unless prompted interactively)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp gather feedback

Gather feedback observations from festivals into intents

### Synopsis

Scan festival directories for feedback observations and create
trackable FEEDBACK intent files with checkboxes.

Each festival with feedback observations gets a FEEDBACK_<fest_id>.md intent
in .campaign/intents/inbox/. Observations are grouped by criteria with
checkboxes for tracking addressed status.

Deduplication tracking ensures observations are only gathered once.
Re-running the command appends only new observations to existing intents,
preserving any checkbox state from previous runs.

Examples:
  # Gather all feedback from all festivals
  camp gather feedback

  # Preview what would be gathered
  camp gather feedback --dry-run

  # Gather from a specific festival
  camp gather feedback --festival-id CC0004

  # Only gather from completed festivals
  camp gather feedback --status completed

  # Filter by severity
  camp gather feedback --severity high

  # Re-gather everything (ignore tracking)
  camp gather feedback --force

```
camp gather feedback [flags]
```

### Options

```
      --dry-run              Preview without creating intents
      --festival-id string   Only gather from a specific festival
      --force                Re-gather all, ignoring tracking
  -h, --help                 help for feedback
      --no-commit            Skip git commit
      --severity string      Filter by observation severity (low, medium, high)
      --status string        Festival status dirs to scan (comma-separated) (default "completed,active,planned")
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp go

Navigate to camp directories

### Synopsis

Navigate within the camp using shortcuts.

Usage patterns:
  camp go           Toggle between camp root and last location
  camp go --root    Jump to camp root (ignore toggle)
  camp go t         Jump to last visited location (cd - equivalent)
  camp go p         Jump to projects/
  camp go f         Jump to festivals/
  camp go design    Jump to an exact pin name
  camp go p api     Fuzzy search projects/ for "api"
  camp go WI-a1b2c3 Jump to a workitem by ref (a single-file workitem
                    jumps to the directory holding its file)

Toggle behavior (no args):
  - From anywhere: jump to camp root, save current location
  - From camp root: jump back to saved location

Toggle keyword (t / toggle):
  - Jump to the last visited location regardless of where you are
  - Repeated calls alternate between two locations (like cd -)

Pins:
  - Create a named pin with 'camp pin <name> [path]'
  - Jump to an exact pin with 'camp go <name>' or 'cgo <name>'
  - Pin jumps save your current location first, so 'camp go t' or 'cgo t'
    can bounce back to where you came from

The --print flag outputs just the path for shell integration:
  cd "$(camp go p --print)"

The -c flag runs a command from the directory without changing to it:
  camp go p -c ls           List contents of projects/
  camp go f -c fest status  Run fest status from festivals/

Or use the cgo shell function for instant navigation:
  cgo               Toggle between root and last location
  cgo p             Equivalent to: cd "$(camp go p --print)"
  cgo p -c ls       Run ls in projects/ without changing directory

```
camp go [shortcut] [query...] [flags]
```

### Examples

```
  camp go               # Toggle: root ↔ last location
  camp go --root        # Force jump to camp root
  camp go t             # Jump to last visited location (cd -)
  camp go p             # Jump to projects/
  camp go design        # Jump to exact pin "design"
  camp go p api         # Fuzzy find "api" in projects/
  cgo WI-a1b2c3         # Jump to workitem WI-a1b2c3 from anywhere in the camp
  camp go p --print     # Print path (for shell scripts)
  cgo design            # Shell jump to exact pin "design"
  cgo t                 # Jump back after a pin jump
  camp go f -c ls       # List festivals/ without cd
```

### Options

```
  -c, --command stringArray   Run command from directory (can be repeated for args)
  -h, --help                  help for go
  -l, --list                  List available sub-shortcuts for a project
      --print                 Print path only (for shell integration)
      --root                  Jump to camp root (ignore last location)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp id

Print the current camp ID

### Synopsis

Print the current camp ID from .campaign/campaign.yaml.

```
camp id [flags]
```

### Examples

```
  camp id
```

### Options

```
  -h, --help   help for id
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea

Manage camp ideas

### Synopsis

Manage ideas for features and improvements not yet ready for full planning.

Ideas capture thoughts, bugs, features, and research topics that depend on work
not yet completed. They serve as structured storage for ideas that aren't ready
to become Festivals but need to be tracked.

CAPTURE MODES:
  Fast (default)    Quick capture with minimal fields
  Deep (--edit)     Open in editor for full context

IDEA LIFECYCLE:
  inbox  → Captured, not yet reviewed
  ready  → Reviewed/enriched, ready for promotion
  active → Promoted to festival/design doc, work in progress
  dungeon/* → Terminal statuses (done, killed, archived, someday)

"camp intent" (the original name) keeps working as an alias for every
command below; the storage path is .campaign/intents/ either way.

Examples:
  camp idea add "Add dark mode toggle"         Fast capture to inbox
  camp idea add -e "Refactor auth system"      Deep capture with editor
  camp idea add "Fix login" --type bug --priority high --body "Returns 500"
                                               Complete idea in one command
  camp idea list                               List all ideas
  camp idea list --status active               List active ideas
  camp idea edit add-dark                      Edit idea (fuzzy match)
  camp idea show 20260119-153412-add-dark      Show idea details
  camp idea move add-dark ready                Mark as ready
  camp idea promote add-dark                   Promote to active via festival
  camp idea archive add-dark                   Archive idea

```
camp idea [flags]
```

### Options

```
  -h, --help   help for idea
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea add

Create a new idea

### Synopsis

Create a new idea with fast or deep capture mode.

CAPTURE MODES:
  Ultra-fast          Title provided as argument → immediate creation
  Fast TUI (default)  Step-through form (title, type, concept)
  Full TUI (--full)   Step-through form including body textarea
  Deep (--edit)       Full template in $EDITOR

Fast capture is optimized for speed - ideas are saved immediately.
Use --full when you want to add a body description in the form.
Use --edit when you need the complete template in your editor.

PROGRAMMATIC (agent) FLAGS:
  --body                Set idea body from a literal string
  --body-file           Read idea body from a file (- for stdin)
  --concept             Set the concept field (e.g., "projects/camp")
  --tag                 Add a tag (repeatable)
  --priority            Set priority (low, medium, high)
  --horizon             Set horizon (now, next, later, someday)
  --blocked-by          Idea or festival ID this is blocked by (repeatable)
  --depends-on          Idea or festival ID this depends on (repeatable)
  --promotion-criteria  What must be true before this can become a festival
  --note                Create a note instead of a lifecycle idea
  --author              Override the default author attribution
  --json                Print the created idea's id and path as JSON

  --body and --body-file are mutually exclusive.
  --full + body flags is a usage error.
  --edit + body flags pre-fills the editor template.

ONE-CALL CAPTURE:
  A title plus flags creates the complete idea in one command. Put a
  multi-line markdown body on stdin with --body-file -:

    camp idea add "Login returns 500 after password reset" \
      --type bug --concept projects/camp --priority high --horizon next \
      --tag auth --body-file - <<'EOF'
    What is wrong or wanted, in a few sentences.

    Where it came from.

    Done when: the observable result that closes it.
    EOF

Examples:
  camp idea add "Add dark mode"        Ultra-fast capture
  camp idea add -c my-camp "Add dark mode"
  camp idea add                        Fast TUI (3-step form)
  camp idea add --campaign             Pick a target camp interactively
  camp idea add --full                 Full TUI (includes body)
  camp idea add --note                 Note TUI (title + body, no type/concept)
  camp idea add --note "Meeting note" --body "Follow up next week"
  camp idea add -e "Complex feature"   Deep capture with editor
  camp idea add -t feature "New API"   Set type explicitly
  camp idea add "Fix login" --body "The login page returns 500"
  camp idea add "Migrate DB" --body-file spec.md --concept projects/camp
  camp idea add "Fix login" --priority high --horizon now --blocked-by <id>
  echo "body" | camp idea add "Idea" --body-file -

```
camp idea add [title] [flags]
```

### Options

```
      --author string               Override the default author attribution
      --blocked-by stringArray      Idea or festival ID this is blocked by (repeatable)
      --body string                 Set idea body as a literal string
      --body-file string            Read idea body from file (- for stdin, 10 MiB cap)
  -c, --campaign string             Target camp by name or ID; omit value to pick interactively
      --concept string              Set the concept field (e.g., projects/camp)
      --depends-on stringArray      Idea or festival ID this depends on (repeatable)
  -e, --edit                        Open in $EDITOR for deep capture
      --full                        Full TUI mode with body textarea
  -h, --help                        help for add
      --horizon string              Set horizon (now, next, later, someday; default later)
      --json                        emit a structured JSON result
      --no-commit                   Don't create a git commit
      --note                        Create a note instead of a lifecycle idea
      --priority string             Set priority (low, medium, high; default medium)
      --promotion-criteria string   What must be true before this can become a festival
      --tag stringArray             Add a tag (repeatable)
  -t, --type string                 Type (idea, feature, bug, research, chore) (default "idea")
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea archive

Archive an idea

### Synopsis

Archive an idea by moving it to dungeon/archived.

This is a convenience command equivalent to:
  camp idea move <id> archived --reason "..."

Dungeon moves require a reason and append a decision record to the idea body.
Use 'camp idea move <id> inbox' to un-archive if needed.

Examples:
  camp idea archive add-dark --reason "superseded by broader initiative"
  camp idea archive 20260119-153412 --reason "preserve as reference"

```
camp idea archive <id> [flags]
```

### Options

```
  -h, --help            help for archive
      --no-commit       Don't create a git commit
      --reason string   Reason for archiving (required)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea claim

Claim an intent for an agent or session

### Synopsis

Assign an intent to an agent so the camp tracks who is working it.

Stamps assigned_to and assigned_at, and merges any --ref values (a PR URL,
branch, or festival path) into work_ref. Calling claim again on an
already-claimed intent re-stamps assigned_at and merges in new refs without
dropping ones already recorded -- this is the expected way to record a PR URL
once one is opened, after an initial claim at the start of work.

Use 'camp intent release' to clear the assignment, and 'camp intent sync' to
auto-close intents once their tracked PR merges.

Examples:
  camp intent claim add-dark --agent claude-code-session-1
  camp intent claim add-dark --agent claude-code-session-1 \
    --ref https://github.com/Obedience-Corp/camp/pull/123

```
camp idea claim <id> [flags]
```

### Options

```
      --agent string      Agent or session name claiming the intent (required)
  -h, --help              help for claim
      --no-commit         Don't create a git commit
      --ref stringArray   Work reference: PR URL, branch, or festival path (repeatable)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea convert

Convert a note into an idea

### Synopsis

Promote a note into the idea lifecycle.

A note lives outside the inbox → ready → active lifecycle. Converting it moves
the note into inbox/ and attaches an idea type, after which it behaves like
any other idea. This is the only bridge from a note into the lifecycle.

Examples:
  camp idea convert check-daemon-socket --type idea
  camp idea convert check-daemon-socket -t feature

```
camp idea convert <id> [flags]
```

### Options

```
  -h, --help          help for convert
      --no-commit     Don't create a git commit
  -t, --type string   Type to attach (idea, feature, bug, research, chore) (default "idea")
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea count

Count ideas by status directory

### Synopsis

Display a count of ideas grouped by status directory.

OUTPUT FORMATS:
  table (default)   Styled summary with counts per status
  json              Machine-readable JSON output

Examples:
  camp idea count              Show counts per status
  camp idea count -f json      JSON output for scripting

```
camp idea count [flags]
```

### Options

```
  -f, --format string   Output format: table, json (default "table")
  -h, --help            help for count
      --json            emit a structured JSON result
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea crawl

Interactive idea triage

### Synopsis

Walk live ideas one at a time and decide their fate.

Default scope is the working set: inbox, ready, and active. Each candidate is
shown with a compact preview. For each one you can keep, move to another
status, skip, or quit. Moves to dungeon statuses require a reason.

Existing dungeon ideas are not crawl candidates. Use 'camp idea move' to
restore them explicitly.

Examples:
  camp idea crawl
  camp idea crawl --status inbox --limit 25
  camp idea crawl --status ready --status active --sort priority
  camp idea crawl --no-commit

```
camp idea crawl [flags]
```

### Options

```
  -h, --help             help for crawl
      --limit int        Stop after N candidates (0 = no limit)
      --no-commit        Apply moves and logs but do not auto-commit
      --sort string      Sort mode: stale, updated, created, priority, title (default "stale")
      --status strings   Restrict to live statuses (repeatable: inbox, ready, active)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea edit

Edit an existing idea

### Synopsis

Edit an idea in your preferred editor or programmatically via flags.

If no programmatic flags are given, opens the idea in $EDITOR.
If any programmatic flag is present, applies the update directly and
emits an audit event; no editor is launched.

PICKER / EDITOR PATH:
  If ID is provided, opens the idea directly (supports partial matching).
  If no ID is provided, shows a fuzzy picker to select an idea.

PROGRAMMATIC FLAGS (skip $EDITOR):
  --title               Set a new title
  --body                Replace the body with a literal string
  --body-file           Replace the body from a file (- for stdin)
  --append-body         Append text to the existing body
  --append-body-file    Append text from a file (- for stdin)
  --set-type            Change the idea type
  --set-status          Change the idea status
  --set-concept         Change the concept field
  --priority            Change priority (low, medium, high)
  --horizon             Change horizon (now, next, later, someday)
  --blocked-by          Replace the blocked-by list (repeatable; "" clears it)
  --depends-on          Replace the depends-on list (repeatable; "" clears it)
  --promotion-criteria  Replace the promotion criteria
  --author              Override the author attribution

MUTUAL EXCLUSIVITY:
  --body vs --body-file
  --append-body vs --append-body-file
  --body/--body-file vs --append-body/--append-body-file (replace vs append)

FILTER FLAGS (for picker only, not update targets):
  -s/--status        Filter picker by status
  -t/--type          Filter picker by type
  -p/--project       Filter picker by project/concept

Examples:
  camp idea edit                                Interactive picker + $EDITOR
  camp idea edit retry-logic                    Direct edit by partial ID
  camp idea edit --status active                Picker filtered by status
  camp idea edit retry --title "Retry with backoff"
  camp idea edit retry --body "New description"
  camp idea edit retry --append-body "Additional note"
  camp idea edit retry --set-type feature --priority high
  echo "details" | camp idea edit retry --body-file -

```
camp idea edit [id] [flags]
```

### Options

```
      --append-body string          Append text to the existing body
      --append-body-file string     Append text from file (- for stdin, 10 MiB cap)
      --author string               Override the author attribution
      --blocked-by stringArray      Replace the blocked-by list with idea or festival IDs (repeatable; "" clears it)
      --body string                 Replace the idea body
      --body-file string            Replace body from file (- for stdin, 10 MiB cap)
      --depends-on stringArray      Replace the depends-on list with idea or festival IDs (repeatable; "" clears it)
  -h, --help                        help for edit
      --horizon string              Change horizon (now, next, later, someday)
      --no-commit                   Don't create a git commit
      --priority string             Change priority (low, medium, high)
  -p, --project string              Filter picker by project
      --promotion-criteria string   Replace the promotion criteria
      --set-concept string          Change the concept field
      --set-status string           Change the idea status
      --set-type string             Change the type (idea, feature, bug, research, chore)
  -s, --status string               Filter picker by status
      --tag stringArray             Replace the idea's tags (repeatable)
      --title string                Set a new title
  -t, --type string                 Filter picker by type
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea explore

Interactive idea explorer

### Synopsis

Launch the interactive Idea Explorer TUI.

The explorer provides a full-screen interface for browsing,
filtering, and managing ideas with keyboard shortcuts.

NAVIGATION
  j/↓           Move down
  k/↑           Move up
  g             Go to top (preview)
  G             Go to bottom (preview)
  Enter/Space   Select/expand group
  Tab           Switch focus (list/preview)

ACTIONS
  e             Edit in $EDITOR
  o             Open with system handler
  O             Reveal in file manager
  y             Copy id to clipboard
  n             New idea
  p             Promote to next status
  a             Archive idea
  d             Delete idea
  m             Move idea to status

GATHER (Multi-Select)
  Space         Toggle selection / enter gather mode
  ga            Gather selected ideas
  Escape        Exit multi-select mode

FILTERS
  /             Search ideas (fuzzy)
  t             Filter by type
  s             Filter by status
  c             Filter by concept
  C             Clear concept filter
  Escape        Clear filter/cancel

VIEW
  v             Toggle preview pane
  ?             Show help overlay
  q             Quit explorer

Examples:
  camp idea explore          Launch the idea explorer

```
camp idea explore [flags]
```

### Options

```
  -h, --help   help for explore
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea find

Search for ideas by title or content

### Synopsis

Search for ideas across all statuses by title, content, or ID.

The search is case-insensitive and matches partial strings.
Without a query, returns all ideas.

OUTPUT FORMATS:
  table (default)   Human-readable table with columns
  simple            IDs only, one per line (for scripting)
  json              Full metadata in JSON format

Examples:
  camp idea find                   List all ideas
  camp idea find dark              Find ideas containing "dark"
  camp idea find "bug fix"         Find ideas with "bug fix"
  camp idea find -f simple auth    Get IDs of auth-related ideas

```
camp idea find [query] [flags]
```

### Options

```
  -f, --format string   Output format: table, simple, json (default "table")
  -h, --help            help for find
      --json            emit a structured JSON result
  -n, --limit int       Limit results (0 = no limit)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea gather

Gather related ideas into a unified document

### Synopsis

Gather multiple related ideas into a single unified document.

DISCOVERY MODES:
  By IDs      Explicitly specify idea IDs to gather
  --tag       Find ideas with a specific frontmatter tag
  --hashtag   Find ideas containing a specific #hashtag
  --similar   Find ideas similar to a given ID (TF-IDF)

The gather process:
  1. Find related ideas using the specified discovery method
  2. Merge their content with full metadata preservation
  3. Create a new unified idea in inbox status
  4. Archive source ideas (unless --no-archive)

Source ideas are preserved with a 'gathered_into' reference.

Examples:
  # Gather by explicit IDs
  camp idea gather id1 id2 id3 --title "Auth System"

  # Find and gather by tag
  camp idea gather --tag auth --title "Auth System"

  # Find and gather by hashtag
  camp idea gather --hashtag login --title "Login System"

  # Find similar ideas and gather
  camp idea gather --similar auth-feature --title "Auth Unified"

  # Gather without archiving sources
  camp idea gather id1 id2 --title "Combined" --no-archive

  # Dry run to preview what would be gathered
  camp idea gather --tag auth --title "Auth System" --dry-run

```
camp idea gather [ids...] [flags]
```

### Options

```
      --concept string    Override concept path
      --dry-run           Preview gather without making changes
      --hashtag string    Find ideas by content hashtag
  -h, --help              help for gather
      --horizon string    Override horizon (now, next, later, someday)
      --min-score float   Minimum similarity score (0.0-1.0) (default 0.1)
      --no-archive        Don't archive source ideas
      --no-commit         Don't create a git commit
      --priority string   Override priority (low, medium, high)
      --similar string    Find ideas similar to this ID
      --tag string        Find ideas by frontmatter tag
  -t, --title string      Title for the gathered idea (required)
      --type string       Override type (idea, feature, bug, research)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea list

List ideas in the camp

### Synopsis

List ideas with filtering, sorting, and output format options.

By default, lists ideas in inbox, ready, and active status.
Use --all to include dungeon ideas.
Use --status notes to list notes from every note folder except archived, the
same notes "camp idea notes list" returns. Notes have no type, project, or
claim, so --type, --project, and --stale leave them out.

OUTPUT FORMATS:
  table (default)   Human-readable table with columns
  simple            IDs only, one per line (for scripting)
  json              Full metadata in JSON format

Examples:
  camp idea list                         List active ideas
  camp idea ls --status inbox            List inbox only
  camp idea list --status notes --json   Notes as JSON items
  camp idea list -f json                 JSON output
  camp idea list -f simple | xargs ...   Pipe IDs to commands
  camp idea list --all                   Include archived
  camp idea list --stale                 Claimed ideas with no update in 7 days
  camp idea list --stale --days 3        Same, with a 3 day threshold

```
camp idea list [flags]
```

### Options

```
  -a, --all              Include dungeon ideas
      --days int         Staleness threshold in days, used with --stale (default 7)
  -f, --format string    Output format: table, simple, json (default "table")
  -h, --help             help for list
      --horizon string   Filter by horizon
      --json             emit a structured JSON result
  -n, --limit int        Limit results (0 = no limit)
  -p, --project string   Filter by project
  -S, --sort string      Sort by: updated, created, priority, title (default "updated")
      --stale            Only show claimed ideas with no update in --days (default 7)
  -s, --status strings   Filter by status (repeatable); notes lists notes
  -t, --type strings     Filter by type (repeatable)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea move

Move idea to a different status

### Synopsis

Transition an idea between lifecycle statuses.

VALID STATUSES:
  inbox      Captured, not yet reviewed
  ready      Reviewed/enriched, ready to be promoted
  active     Promoted to festival/design, work in progress
  done       Resolved (dungeon)
  killed     Abandoned (dungeon)
  archived   Preserved but inactive (dungeon)
  someday    Deferred (dungeon)

PIPELINE ORDER:
  inbox → ready → active → dungeon/done

Move is an escape hatch that allows any-to-any transitions.
Dungeon moves require a --reason flag.
You can use short dungeon names (done) or canonical paths (dungeon/done).

Examples:
  camp idea move add-dark ready                         Mark as ready
  camp idea move add-dark done --reason "completed"     Mark as done
  camp idea move add-dark killed --reason "superseded"  Kill idea

```
camp idea move <id> <status> [flags]
```

### Options

```
  -h, --help            help for move
      --no-commit       Don't create a git commit
      --reason string   Reason for the move (required for dungeon targets)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea note

Capture a quick note

### Synopsis

Capture a freeform note. Notes are a separate category from ideas: they
are stored in .campaign/intents/notes/ and do not flow through the
inbox → ready → active lifecycle. A note carries no type or concept; tags
organize them.

Fast capture skips the TUI. Interactive capture uses the same title/body/tag
flow as idea add, but skips the type wheel and concept picker.

Examples:
  camp idea note "check the daemon socket path"   Capture a note immediately
  camp idea note "follow up" --body "details..."  Note with a longer body
  echo "body" | camp idea note "idea" --body-file -
  camp idea note "standup" --json                 Print the new note's id and path as JSON
  camp idea note                                  Note TUI (title + body)

```
camp idea note [text] [flags]
```

### Options

```
      --author string      Override the default author attribution
      --body string        Set note body as a literal string
      --body-file string   Read note body from file (- for stdin, 10 MiB cap)
      --create-folder      Create --folder path if missing
      --folder string      Note folder under notes/ (must exist unless --create-folder)
  -h, --help               help for note
      --json               emit a structured JSON result
      --no-commit          Don't create a git commit
  -t, --tag stringArray    Add a tag (repeatable)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea notes

Manage the note store (list, folders, moves, meetings)

### Synopsis

Manage the camp note store under .campaign/intents/notes/.

Use "camp idea note" to capture a note. This command group lists notes and
manages folders and placement of notes already in the store.

Examples:
  camp idea notes list                    List notes, newest first
  camp idea notes list --folder reading   Notes in one folder
  camp idea notes list --json             Machine-readable note list
  camp idea notes folders                 List note folders
  camp idea notes folders --json          Machine-readable folder list
  camp idea notes folders add reading     Create notes/reading/
  camp idea notes folders rm reading      Remove empty folder
  camp idea notes folders mv a b          Rename folder a → b
  camp idea notes mv <note-id> reading    Move a note into a folder

```
camp idea notes [flags]
```

### Options

```
  -h, --help   help for notes
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea notes folders

List note folders

### Synopsis

List every note folder under .campaign/intents/notes/.

Order: notes root, reserved folders (meetings, archived), then user folders
alphabetically depth-first.

Examples:
  camp idea notes folders
  camp idea notes folders --json

```
camp idea notes folders [flags]
```

### Options

```
  -h, --help   help for folders
      --json   emit a structured JSON result
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea notes folders add

Create a note folder

### Synopsis

Create a note folder under notes/ (parents created as needed).

Folder names must be lowercase kebab-case. Reserved names (archived, meetings)
are rejected at the notes root. A .gitkeep is written so empty folders survive git.

Examples:
  camp idea notes folders add reading
  camp idea notes folders add reading/papers

```
camp idea notes folders add <folder> [flags]
```

### Options

```
  -h, --help   help for add
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea notes folders mv

Rename a note folder

### Synopsis

Rename a note folder via directory move. Contained notes keep their
files; status is derived from location so frontmatter is not rewritten.

Examples:
  camp idea notes folders mv reading readings

```
camp idea notes folders mv <from> <to> [flags]
```

### Options

```
  -h, --help   help for mv
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea notes folders rm

Remove an empty note folder

### Synopsis

Remove a note folder. Refuses when the folder still contains notes or
child directories. Reserved folders cannot be removed.

Examples:
  camp idea notes folders rm reading/papers

```
camp idea notes folders rm <folder> [flags]
```

### Options

```
  -h, --help   help for rm
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea notes import-meeting

Import a meeting bundle into notes/meetings/

### Synopsis

Import a festival-voice (or compatible) meeting bundle as a note under
notes/meetings/ with a transcript sidecar in .transcripts/.

Re-importing the same bundle updates the existing note in place.

Examples:
  camp idea notes import-meeting ~/.obey/agents/voice/.../foo.meeting
  camp idea notes import-meeting ./bundle --summary-file summary.md --json
  camp idea notes import-meeting ./bundle --adopt-intent misfiled-id

```
camp idea notes import-meeting <bundle-path> [flags]
```

### Options

```
      --adopt-intent string      Delete this lifecycle intent after successful import
      --author string            Author attribution
  -h, --help                     help for import-meeting
      --json                     emit a structured JSON result
      --summary string           Literal summary body
      --summary-file string      Path to summary markdown (overrides bundle summary.md)
      --title string             Override note title
      --transcript-file string   Path to transcript file
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea notes list

List notes across folders

### Synopsis

List notes in the note store, newest first by creation time.

Notes in the notes root and every folder, including meetings, are listed.
Archived notes are listed only with --folder archived. --folder matches one
folder exactly, without its subfolders; use "." for the notes root.

"camp idea list --status notes" returns the same notes.

Examples:
  camp idea notes list                          All notes except archived
  camp idea notes list --folder reading         Notes directly in notes/reading/
  camp idea notes list --folder .               Notes in the notes root only
  camp idea notes list --json                   Machine-readable note list

```
camp idea notes list [flags]
```

### Options

```
      --folder string   Only list notes directly in this folder under notes/ ("." for the root)
  -h, --help            help for list
      --json            emit a structured JSON result
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea notes mv

Move a note into a folder

### Synopsis

Move a note into a folder under notes/. Use "" or "." for the notes root.

The destination folder must already exist (create it with folders add first).

Examples:
  camp idea notes mv nested-paper-20260101-000001 reading/papers
  camp idea notes mv nested-paper-20260101-000001 .

```
camp idea notes mv <note-id> <folder> [flags]
```

### Options

```
  -h, --help   help for mv
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea promote

Promote an idea through the pipeline

### Synopsis

Promote an idea to the next pipeline stage.

TARGETS:
  ready      Move from inbox to ready (reviewed/enriched)
  festival   Move from ready or active to active + create festival (default)
  design     Move from ready or active to active + create design doc

The idea stays in or moves to active status when promoted to festival or
design, because work is just beginning. Use --force to bypass status
checks or re-promote an idea that already has promoted_to set.

Examples:
  camp idea promote add-dark                       Promote ready → festival
  camp idea promote add-dark --target design       Promote ready or active → design doc
  camp idea promote add-dark --target ready         Promote inbox → ready
  camp idea promote add-dark --force                Force promote from any status

```
camp idea promote <id> [flags]
```

### Options

```
      --dry-run         Preview promotion without making changes
      --force           Promote even if not in expected status
  -h, --help            help for promote
      --no-commit       Don't create a git commit
      --target string   Promote target: ready, festival, design (default "festival")
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea release

Release an intent's assignment

### Synopsis

Clear an intent's assigned_to and assigned_at, returning it to the
unclaimed pool. Any recorded work_ref entries (PR URLs, branches, festival
paths) are left in place so a later camp intent sync can still resolve them.

Examples:
  camp intent release add-dark

```
camp idea release <id> [flags]
```

### Options

```
  -h, --help        help for release
      --no-commit   Don't create a git commit
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea rename

Rename an idea

### Synopsis

Rename an idea: update its title and regenerate its human-readable
filename. The idea's stable id is preserved, so references and lookups survive
the rename.

Resolution is by exact id (run 'camp idea list' to copy one).

Examples:
  camp idea rename add-dark-mode-20260119-153412 "Add a dark mode toggle"

```
camp idea rename <id> <new title> [flags]
```

### Options

```
  -h, --help        help for rename
      --no-commit   Don't create a git commit
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea show

Show detailed idea information

### Synopsis

Display detailed information about a specific idea.

Supports partial ID matching - you can use:
  - Full ID: 20260119-153412-add-retry-logic
  - Time suffix: 153412-add-retry
  - Slug portion: add-retry

OUTPUT FORMATS:
  text (default)   Human-readable detailed view
  json             Full metadata in JSON format
  yaml             Full metadata in YAML format

Examples:
  camp idea show 20260119-153412...    Show by full ID
  camp idea show retry-logic           Show by partial match
  camp idea show retry -f json         JSON output
  camp idea show retry -f yaml         YAML output

```
camp idea show <id> [flags]
```

### Options

```
  -f, --format string   Output format: text, json, yaml (default "text")
  -h, --help            help for show
      --json            emit a structured JSON result
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp idea sync

Reconcile intents against their tracked GitHub PRs

### Synopsis

For every non-dungeon intent whose work_ref contains a GitHub PR URL,
query the PR's state via the gh CLI. Intents whose PR has merged are moved to
dungeon/done automatically, with a decision record and a ledger event. Intents
whose PR closed without merging are reported but never auto-moved -- resolve
those manually with 'camp intent move' or 'camp intent release'.

Requires the gh CLI (https://cli.github.com) on PATH with an authenticated
'gh auth login' session. Intents with no PR reference in work_ref are skipped
without needing gh at all.

Examples:
  camp intent sync              Reconcile and auto-close merged PRs
  camp intent sync --dry-run    Preview without moving anything

```
camp idea sync [flags]
```

### Options

```
      --dry-run     Preview without moving anything
  -h, --help        help for sync
      --no-commit   Don't create a git commit
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp init

Initialize a new camp

### Synopsis

Initialize a new camp directory structure.

Creates the standard camp directories:
  .campaign/              - Camp configuration and metadata
  .campaign/quests/       - Quest execution contexts
  .campaign/intents/      - System-managed intent state
  projects/               - Project repositories (submodules or worktrees)
  projects/worktrees/     - Git worktrees for parallel development
  festivals/              - Festival methodology workspace (via fest init)
  docs/                   - Human-authored documentation
  dungeon/                - Archived and deprioritized work
  workflow/               - Workflow management
  workflow/reviews/       - Review notes, feedback, and assessments
  workflow/design/        - Design documents

Also creates:
  AGENTS.md     - AI agent instruction file
  CLAUDE.md     - Symlink to AGENTS.md

Initializes a git repository if not already inside one, then records the
scaffold as the workspace's first commit. Inside an existing repository only
the scaffold's own files are staged; unrelated changes are left alone.

Camp metadata lives in the directory named .campaign/. That name is stable and
Camp expects it, so do not rename it. The separate .camp file is an attachment
marker for linked external directories, not a replacement for .campaign/.

Use --no-git to skip git initialization.

```
camp init [path] [flags]
```

### Examples

```
  camp init                      Initialize current directory
  camp init my-camp          Create and initialize new directory
  camp init --name "My Project"  Set custom camp name
  camp init --no-git             Skip git initialization
  camp init --dry-run            Preview without creating anything
```

### Options

```
  -d, --description string   Camp description
      --dry-run              Show what would be done without creating anything
  -f, --force                Initialize in non-empty directory without prompting
  -h, --help                 help for init
  -m, --mission string       Camp mission statement
  -n, --name string          Camp name (defaults to directory name)
      --no-git               Skip git repository initialization
      --no-register          Don't add to global registry
      --no-skills            Skip linking camp skills into .claude/skills and .agents/skills
      --org string           Assign the new camp to this org (created if new; defaults to the fallback org)
      --repair               Add missing files to existing camp
  -t, --type string          Camp type (product, research, tools, personal) (default "product")
  -v, --verbose              Show skipped optional setup details
      --yes                  Skip repair confirmation prompt (for scripting)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp jobs

Inspect and run camp's deferred commit queue

### Synopsis

Inspect and run the deferred commit queue.

Camp defers its own bookkeeping commits so they do not hold your terminal. The
queue lives under .campaign/cache/jobs and is machine-local and disposable:
git is the record, this is only the work still on its way there.

Run bare to see what is queued, running, or failed. Nothing here is required in
normal use: workers start themselves, and every command that touches git
history waits for the queue before it runs.

Examples:
  camp jobs                    # interactive browser in a TTY; table otherwise
  camp jobs --plain            # always print the table
  camp jobs --json             # the same, for scripts and agents
  camp jobs retry all          # requeue everything that failed
  camp jobs drop <id>          # give up on one job, keeping its content
  camp jobs drain              # wait for every lane, then exit

```
camp jobs [flags]
```

### Options

```
  -h, --help          help for jobs
  -i, --interactive   Open the interactive jobs browser (prints the table when stdout is not a terminal)
      --json          Emit a structured JSON result
      --plain         Print the table even when stdout is a terminal
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp jobs drain

Wait until every lane is empty

### Synopsis

Block until no queued commit is outstanding anywhere in the camp.

Commands that touch git history already do this for the repo they act on, so
this is for the cases that are not one command: before archiving a machine,
before a manual git operation camp does not wrap, or to watch the queue finish.

Artifact manifest jobs are exempt here as everywhere: they carry the commit
they describe, so they are correct whenever they land.

```
camp jobs drain [flags]
```

### Options

```
  -h, --help   help for drain
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp jobs drop

Give up on failed jobs, keeping their content

### Synopsis

Discard failed jobs without discarding what they were going to commit.

Only the job file is removed. The intent, manifest, or marker the job was going
to commit stays in your working tree, uncommitted, for the next ordinary commit
to pick up. Dropping a job means "stop trying to commit this for me", never
"throw away my work".

Failed jobs only, unless you pass --running. A running job has a worker on it,
so giving up means stopping that worker: --running sends it SIGTERM, waits for
it to stop, and drops the job. Use it for a job 'camp jobs' reports as stalled,
where a commit message writer has stopped answering and nothing else will end
the wait.

Stopping a worker returns the other jobs it was running to pending, so they are
served again by the next worker. Only the jobs you named are dropped.

Examples:
  camp jobs drop <id>              # a failed job
  camp jobs drop all               # every failed job
  camp jobs drop --running <id>    # a stalled job, and the worker holding it

```
camp jobs drop <id|all> [flags]
```

### Options

```
  -h, --help      help for drop
      --running   Also drop running jobs, stopping the worker on each one's lane
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp jobs retry

Requeue failed jobs

### Synopsis

Move failed jobs back to pending and start a worker for them.

Attempts reset, because a retry is you deciding the cause is gone. Keeping the
count would let a job that failed three times for a reason you have since fixed
be parked again on its first new attempt.

```
camp jobs retry <id|all> [flags]
```

### Options

```
  -h, --help   help for retry
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp jobs run

Serve every lane with pending work, then exit

### Synopsis

Serve every lane with pending work and exit when none is left.

This is both the entrypoint camp spawns detached after enqueuing work, and the
way to run the queue in the foreground when something looks wrong. Running it
by hand is safe at any time: lanes are locked per repo, so a second worker
finds the lanes taken and exits rather than duplicating anything.

It prints nothing on success. Per-job transitions go to
.campaign/cache/jobs/worker.log, which is where a detached worker's story is;
'camp jobs' is the surface for looking at what is still outstanding.

```
camp jobs run [flags]
```

### Options

```
      --campaign string   Camp root to serve (defaults to the detected camp)
  -h, --help              help for run
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp leverage

Compute leverage scores for a repository or camp

### Synopsis

Compute productivity leverage scores by comparing scc COCOMO estimates
against actual development effort.

Leverage score measures how much more output you produce versus what
traditional estimation models predict for the same team and time.

  FullLeverage   = (EstimatedPeople x EstimatedMonths) / (ActualPeople x ElapsedMonths)
  SimpleLeverage = EstimatedPeople / ActualPeople

Pass a repository path for a read-only report without initializing a camp.
The default view is a repository summary; --author selects personal leverage,
and --by-author shows surviving line ownership by contributor. All three views
support --json. Ignore rules used by scc also control contributor attribution.
Uncommitted lines are accounted for separately. Commit spans estimate effort;
they do not measure hours worked or AI use.

Camp-wide aggregate leverage commands commit the data they write under .campaign/leverage so the
score history stays versioned without extra steps. Nothing outside that
directory is staged. Pass --no-commit to skip it once, or run
'camp leverage config --autocommit=false' to turn it off for the camp.

Examples:
  camp leverage                              Show team leverage (auto-detect authors from git)
  camp leverage --author lance@example.com   Show personal leverage
  camp leverage --project camp               Show score for specific project
  camp leverage --json                       Output as JSON
  camp leverage --people 2                   Override team size
  camp leverage --verbose                    Show diagnostic details
  camp leverage .                           Score current directory only
  camp leverage /repo --by-author            Show repository contributors
  camp leverage /repo --author alice@co      Show personal repository leverage
  camp leverage /repo --by-author --author-threshold 0 --json  Export all owners
  camp leverage --dir /path/to/repo          Score a specific directory

```
camp leverage [directory] [flags]
```

### Options

```
      --author string            filter by author email (git substring match: 'alice@co' matches 'alice@co.com')
      --author-threshold float   minimum ownership percentage shown with --by-author (0 shows all) (default 1)
      --by-author                show a read-only per-author leverage breakdown
      --dir string               score a specific directory (skips camp project resolution)
  -h, --help                     help for leverage
      --json                     output as JSON
      --no-commit                skip the automatic commit of .campaign/leverage data
      --no-legend                hide the leverage formula legend
      --people int               override team size (0 = auto-detect from git)
  -p, --project string           filter by project name
  -v, --verbose                  show diagnostic details (config, project resolution, exclusions)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp leverage backfill

Reconstruct historical leverage data from git history

### Synopsis

Backfill analyzes past commits to build leverage-over-time data.

Uses git worktrees to check out weekly snapshots, run scc analysis,
and compute leverage scores at each point in time. Results are stored
as snapshots for later retrieval via 'camp leverage history'.

Backfill is incremental: re-running only processes dates without
existing snapshots.

Examples:
  camp leverage backfill                       Backfill all projects
  camp leverage backfill --project camp        Backfill specific project
  camp leverage backfill --workers 2           Limit concurrency
  camp leverage backfill --since 2025-06-01    Backfill from June 2025

```
camp leverage backfill [flags]
```

### Options

```
  -h, --help             help for backfill
      --no-commit        skip the automatic commit of .campaign/leverage data
  -p, --project string   backfill a single project
      --since string     start date (YYYY-MM-DD), overrides config project_start
  -w, --workers int      number of parallel workers (default 4)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp leverage config

View or update leverage configuration

### Synopsis

View or update leverage score configuration settings.

Without flags, displays the current configuration. With flags, updates
the configuration and saves it to .campaign/leverage/config.json.

Configuration parameters:
  --people       Number of developers on the team
  --start        Project start date (YYYY-MM-DD format)
  --cocomo-type  COCOMO project type (organic, semi-detached, embedded)
  --exclude      Exclude a project from leverage scoring
  --include      Include a previously excluded project
  --autocommit   Commit .campaign/leverage data automatically (default true)

Examples:
  camp leverage config                         Show current config
  camp leverage config --people 3              Set team size to 3
  camp leverage config --start 2025-01-01      Set project start date
  camp leverage config --exclude obey-daemon   Exclude a project
  camp leverage config --include obey-daemon   Re-include a project
  camp leverage config --autocommit=false      Stop auto-committing leverage data

```
camp leverage config [flags]
```

### Options

```
      --author-email string   default author email for personal leverage (empty = team view)
      --autocommit            commit .campaign/leverage data automatically after leverage commands (default true)
      --cocomo-type string    COCOMO project type (organic, semi-detached, embedded)
      --exclude string        exclude a project from leverage scoring
  -h, --help                  help for config
      --include string        include a previously excluded project
      --no-commit             skip the automatic commit of .campaign/leverage data
      --people int            number of developers on the team (0 = auto-detect from git)
      --start string          project start date (YYYY-MM-DD)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp leverage history

Show leverage score history over time

### Synopsis

Display leverage data aggregated over time from stored snapshots.

Shows how leverage has changed week by week. Use --by-author to see
per-contributor leverage breakdown based on git blame attribution.

Requires snapshot data from 'camp leverage backfill' or 'camp leverage snapshot'.

Examples:
  camp leverage history                            Show all history
  camp leverage history --project camp             Filter to one project
  camp leverage history --since 2025-06-01         Start from June 2025
  camp leverage history --json                     Output as JSON
  camp leverage history --by-author                Per-author breakdown

```
camp leverage history [flags]
```

### Options

```
      --by-author        show per-author leverage breakdown
  -h, --help             help for history
      --json             output as JSON
      --period string    aggregation period: weekly or monthly (default "monthly")
  -p, --project string   filter to specific project
      --since string     start date (YYYY-MM-DD)
      --until string     end date (YYYY-MM-DD, default: today)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp leverage reset

Clear all cached leverage data to allow full recomputation

### Synopsis

Reset deletes cached snapshots and blame data so that leverage can
recompute from scratch.

Without flags, all project caches are removed. Use --project to clear
only a single project's data.

Examples:
  camp leverage reset                    Clear all cached data
  camp leverage reset --project camp     Clear only camp's cached data

```
camp leverage reset [flags]
```

### Options

```
  -h, --help             help for reset
      --no-commit        skip the automatic commit of .campaign/leverage data
  -p, --project string   clear snapshots for a single project
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp leverage snapshot

Capture current leverage state as a snapshot

### Synopsis

Capture the current leverage state for all projects (or a specific project)
and save as JSON snapshots for historical tracking.

Each snapshot includes scc metrics, computed leverage scores, and per-author
LOC attribution from git blame.

Snapshots are stored in .campaign/leverage/snapshots/<project>/<date>.json.
Re-running on the same date overwrites the previous snapshot.

Examples:
  camp leverage snapshot                  Snapshot all projects
  camp leverage snapshot --project camp   Snapshot specific project

```
camp leverage snapshot [flags]
```

### Options

```
  -h, --help             help for snapshot
      --no-commit        skip the automatic commit of .campaign/leverage data
  -p, --project string   snapshot a specific project only
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp lifecycle

Manage camp lifecycle status

### Synopsis

Manage a camp's lifecycle status.

The status is one of a fixed set:
  active      in current use (default); shown in 'camp list'
  inactive    paused or shelved; hidden from default 'camp list'
  reference   preserved read-only context; hidden from default views

Setting inactive or reference does not unregister the camp; use
'camp unregister' to remove it from the registry entirely.

This group is 'camp lifecycle', not 'camp status' ('camp status' is the git
status wrapper).

```
camp lifecycle [flags]
```

### Examples

```
  camp lifecycle set old-project reference
  camp lifecycle list
```

### Options

```
  -h, --help   help for lifecycle
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp lifecycle list

List status counts across the registry

```
camp lifecycle list [flags]
```

### Examples

```
  camp lifecycle list
```

### Options

```
  -h, --help   help for list
      --json   Output as JSON
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp lifecycle set

Set a camp's lifecycle status

### Synopsis

Transition a camp to one of: active, inactive, reference.

Any other value is rejected. Setting inactive or reference does not unregister
the camp.

```
camp lifecycle set <camp> <status> [flags]
```

### Examples

```
  camp lifecycle set old-project reference
```

### Options

```
  -h, --help   help for set
      --json   Output as JSON
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp list

List all registered camps

### Synopsis

List all camps registered in the global registry.

Camps are registered when created with 'camp init' or manually
with 'camp register'. The registry lives at ~/.obey/campaign/registry.json.
Verification keeps registrations when their paths or configs are unavailable.
Use 'camp registry prune' or 'camp unregister' to remove unwanted entries.

In a terminal, 'camp list' (with no flags) opens an interactive browser where you
can deactivate/reactivate camps (cycle lifecycle status with 's'), reassign their
org, and copy paths. Press 'o' to list orgs with their camp counts and filter the
browser to one, and '?' to see every key. When machines are configured in
~/.obey/machines.yaml, remote camps load into the browser when it opens; press
'r' to hide or reload them. Pass an org as a positional argument to open the
browser filtered to that org. Piped, with --json/--count, or with any
filter/sort flag it prints the table instead. Home paths display as '~'.

Shell integration (recommended for go/hop from the browser):
  eval "$(camp shell-init zsh)"   # or bash / sh
  camp shell-init fish | source   # fish
  Invoke-Expression (& camp shell-init powershell | Out-String)   # PowerShell
  camp list                       # interactive browser; g hops remote rows

In PowerShell, g navigates local rows. Selecting a remote row reports that
the ssh hop requires a POSIX shell wrapper.

Use the shell you actually run. "sh" covers dash, busybox ash, and any other
Bourne shell that is not bash or zsh; the bash script will not parse there.

Output formats:
  table   - Aligned columns with headers (default)
  simple  - camp names only, one per line
  json    - JSON array for scripting

Sorting options:
  accessed - Most recently accessed first (default)
  name     - Alphabetically by name
  type     - Alphabetically by type
  org      - By org (fallback first, then alphabetical), then by name

Examples:
  camp list                  List all camps
  camp list obey             Browse camps in the obey org
  camp list --json           Output as JSON
  camp list --format json    Output as JSON
  camp list --sort name      Sort by name
  camp list --sort org       Sort by org, then name
  camp list --format simple  Names only for scripting
  camp list --count          Print only the total number of camps
  camp list --remote         Also list camps on machines in ~/.obey/machines.yaml

--remote runs each machine's own 'camp list --json' through that account's
configured login shell ($SHELL -lc) so its login-profile PATH is picked up; when
that PATH has no camp, the far side falls back to camp's usual install
locations (~/.local/bin, $GOBIN, $GOPATH/bin, ~/go/bin, Homebrew) before giving
up. If camp lives somewhere else on a machine, set CAMP_REMOTE_CAMP_PATH to its
exact path there. 'camp machine diagnose' shows which binary a hop would run.

For interactive hop to a remote camp from the picker, use csw after
shell-init (see 'camp switch --help').

```
camp list [org] [flags]
```

### Options

```
      --all              Show all statuses (default hides inactive/reference)
      --count            Print only the total number of camps
  -f, --format string    Output format (table, simple, json) (default "table")
      --group            Force org grouping
  -h, --help             help for list
  -i, --interactive      Open the interactive camp browser (prints the table when stdout is not a terminal)
      --json             Output as JSON (shorthand for --format json)
      --no-group         Suppress org grouping
      --org string       Only camps in this org
      --remote           Also list camps on machines in ~/.obey/machines.yaml (ssh)
  -s, --sort string      Sort by (name, accessed, type, org) (default "accessed")
      --status string    Only camps in this status (active, inactive, reference)
      --tag strings      Only camps carrying this tag (repeat for AND)
      --verify-verbose   Show detailed verification output
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp log

Show git log of the camp

### Synopsis

Show git log of the camp root repository.

Works from anywhere within the camp - always shows the log
of the camp root repository.

Use --sub to show log of the submodule detected from your current directory.
Use --project/-p to show log of a specific project.

Examples:
  camp log              # Full log
  camp log -5           # Last 5 commits
  camp log --oneline    # One line per commit
  camp log --graph      # Show branch graph
  camp log --sub        # Log of current submodule
  camp log -p projects/camp --oneline  # Log of camp project

```
camp log [flags]
```

### Options

```
  -h, --help   help for log
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp machine

Manage remote machines (~/.obey/machines.yaml)

### Synopsis

Manage the fleet of remote machines camp can reach for 'camp switch machine:campaign'
and 'camp list --remote'.

Machines are stored in ~/.obey/machines.yaml. The current machine is always
implicitly available as "local" and is never written to that file.

Network vs login: Tailscale (or LAN) is how you reach the host; SSH auth is how
you log in. Prefer OpenSSH keys/agent (auth_method=ssh-agent) by default;
Tailscale SSH (auth_method=tailscale-ssh) is opt-in identity login. Terminal
hops always use BatchMode (agents never hang on password prompts).

'camp machine diagnose' reports auth mode, a copy-paste ssh probe, and
ControlMaster socket state (and can clear a stale socket with --reset).

The mesh model, in one paragraph: hopping exports CAMP_HOP_ORIGIN into the
remote login shell, a single v1 line naming where the shell came from, which is
what lets 'camp switch -' return without either machine storing state about the
other. A payload does not register anything: if the origin is unknown here,
camp names 'camp machine adopt', which previews and asks, requires a TTY, and
remembers a decline. Reachability need not be symmetric -- a machine you cannot
dial still appears in completion, because visibility travels as a snapshot
pushed during a successful enumerate rather than as a live query. Camp will
never install a key, register a machine unattended, or claim a host is reachable
on the strength of tailnet membership alone.

See docs/machine-mesh.md for the reachability matrix (notably: the Tailscale SSH
server does not run in sandboxed macOS GUI builds, so a mac accepts OpenSSH keys
instead) and docs/transfer.md for the machine-first transfer grammar.

Run without a subcommand in a terminal to manage the fleet interactively: add,
discover, edit, and remove machines, see each one's socket state, and press
enter to pick a camp on the selected machine and hop to it. Hopping needs
the shell wrapper ('eval "$(camp shell-init zsh)"'), because no subprocess can
replace the shell it was run from; without it the screen says so rather than
appearing to work. The subcommands stay the interface for scripts and agents,
and remain what a non-terminal 'camp machine' prints help for.

```
camp machine [flags]
```

### Examples

```
  camp machine
  camp machine list
  camp machine add buildbox --host 10.0.0.12 --auth ssh-agent --user ci
  camp machine add devbox --host devbox.tailnet.ts.net --auth tailscale-ssh
  camp machine add --discover
  camp machine add --discover --auth tailscale-ssh --user lance
  camp machine remove devbox
  camp machine diagnose
  camp machine diagnose devbox --reset
```

### Options

```
  -h, --help   help for machine
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp machine add

Add or update a machine

### Synopsis

Add a machine to ~/.obey/machines.yaml, or update it if the id already exists
(idempotent on id: a second 'add' with the same id replaces the entry rather
than duplicating it).

With --discover, camp runs 'tailscale status --json' and lets you pick a
tailnet device (network identity only). Default auth is OpenSSH keys/agent
(ssh-agent); pass --auth tailscale-ssh for Tailscale identity login. --user and
--identity are honored with --discover. Pass an id positionally with --discover
to select that device by its derived id non-interactively (skips the picker),
or use --yes to take the first discovered device.

```
camp machine add [id] [flags]
```

### Examples

```
  camp machine add buildbox --host 10.0.0.12 --auth ssh-agent --user ci
  camp machine add devbox --host devbox.tailnet.ts.net --auth tailscale-ssh
  camp machine add --discover
  camp machine add --discover --auth tailscale-ssh --user lance
  camp machine add devbox --discover
  camp machine add --discover --yes
```

### Options

```
      --auth string       Auth method: tailscale-ssh, ssh-agent, ssh-password (default "ssh-agent")
      --discover          Discover devices via 'tailscale status --json' and pick one
  -h, --help              help for add
      --host string       SSH host or Tailscale MagicDNS name (required unless --discover)
      --identity string   Path to SSH identity file
      --label string      Human-readable label
      --user string       SSH user
      --yes               With --discover, take the first discovered device non-interactively
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp machine adopt

Register the machine this session was hopped from

### Synopsis

Register the machine this session was hopped from, after showing you exactly
what will be written.

A hop carries its origin in CAMP_HOP_ORIGIN. This reads that value and offers to
add the origin to your machines file so hops and completion work in the other
direction too. The hop itself never registers anything: adopting is an explicit,
interactive act, and there is no flag that skips the confirmation.

Adopting records how to REACH a machine. It does not make that machine reachable:
that depends on its own sshd or tailnet policy. Verify with 'camp machine diagnose'.

Answering No is remembered, so hints stay quiet until you ask again. Esc/cancel
aborts without writing decline memory. Re-running this command always works;
--force only skips the reminder that you declined before.

```
camp machine adopt [flags]
```

### Options

```
      --force   Skip the reminder that you declined this origin before (never skips the confirmation)
  -h, --help    help for adopt
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp machine diagnose

Inspect machine auth, probe line, and ssh ControlMaster sockets

### Synopsis

Report how each configured machine is set up to hop (or one machine if an id
is given):

  auth     OpenSSH (keys/agent) or Tailscale SSH (identity)
  probe    copy-paste BatchMode ssh line to test outside camp
  resolve  whether the host becomes an address at all, checked before any ssh
           is attempted. A MagicDNS name that will not resolve reports
           tailscale's own health text as the reason. When the local tailnet
           peer table still knows the machine's address, camp dials that
           address instead (pinning the host key to the configured name) and
           the line shows which address a hop will actually use; otherwise
           the remote camp version probe is skipped instead of blaming a
           machine that was never addressable. Set CAMP_NO_PEER_FALLBACK=1
           to disable the fallback and fail exactly as ssh would
  socket   ControlMaster multiplex state:
             none   no socket: the next hop opens a fresh master
             live   socket present and the master answers 'ssh -O check'
             stale  socket present but the master no longer answers

A stale socket is what a sleep or network flap can leave behind; until it is
removed (or ControlPersist expires) the next 'camp switch machine:...' or
'camp list --remote' hop to that machine can hang. Pass --reset to tear down
stale sockets so the next hop reconnects cleanly. Live and absent sockets are
left untouched.

```
camp machine diagnose [id] [flags]
```

### Examples

```
  camp machine diagnose
  camp machine diagnose devbox
  camp machine diagnose --reset
  camp machine diagnose devbox --reset --json
```

### Options

```
  -h, --help    help for diagnose
      --json    Output as JSON
      --reset   Tear down stale ControlMaster sockets so the next hop reconnects
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp machine list

List configured machines

### Synopsis

List every machine in ~/.obey/machines.yaml, plus the implicit "local" machine
(this machine, never persisted to the file).

```
camp machine list [flags]
```

### Options

```
  -h, --help   help for list
      --json   Output as JSON
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp machine pair

Exchange ssh keys with a machine so hops work both ways

### Synopsis

Exchange ssh keys with a registered machine so hops work in both directions,
after showing you exactly what will be written on each side.

Run this from the machine that can ALREADY reach the other one. One working
direction is enough to pair both: camp installs this machine's key over there,
reads that machine's key back, and installs it here. That is what makes a GUI
macOS peer reachable afterwards, since it cannot serve Tailscale SSH at all.

Camp creates dedicated ed25519 keys under ~/.obey/keys, one per direction of
one pair, so a pairing can be revoked on its own. It never touches ~/.ssh/id_*,
and it never enables a login service: if the reverse direction needs sshd or
macOS Remote Login turned on, camp tells you and stops.

Pairing is an explicit, interactive act. There is no flag that skips the
confirmation, and it cannot run without a terminal.

```
camp machine pair <machine> [flags]
```

### Examples

```
  camp machine pair mac-studio    # from the machine that can already reach it
```

### Options

```
  -h, --help   help for pair
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp machine remove

Remove a machine

### Synopsis

Remove a machine from ~/.obey/machines.yaml. Removing "local" or an unknown id is an error.

```
camp machine remove <id> [flags]
```

### Options

```
  -h, --help   help for remove
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp move

Move a file or directory within the camp

### Synopsis

Move a file or directory within the current camp.

Paths are resolved relative to the current directory, matching standard
'mv' behavior and tab completion.

Use @ prefix for camp shortcuts (e.g., @p/fest, @f/active/).
Available shortcuts are defined in camp config.

If the destination is an existing directory or ends with '/', the source
is placed inside it with the same basename.

```
camp move <src> <dest> [flags]
```

### Examples

```
  camp move mydir/ ../docs/mydir/
  camp mv @f/active/old-fest @f/completed/
  camp mv draft.md @w/design/
```

### Options

```
  -f, --force   Overwrite destination without prompting
  -h, --help    help for move
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp notify

Review, dismiss, and restore camp state notices

### Synopsis

Review the advisory notices camp surfaces on commands you already run.

Notices describe camp state you may not know is true, such as a declared
artifact root that has never synced. Run bare in a terminal to open the notice
browser: live notices first, then the ones you have dismissed. The selected
notice shows its fix command and id; d dismisses it, r restores a dismissed
one, y copies the fix, and ? lists every key.

Off a terminal, or with --plain, bare camp notify prints the same two lists.
--json emits them for scripts and agents. The dismiss, restore, and list
subcommands act on one id at a time.

Dismissals are stored in .campaign/notices.yaml, which is committed: a
dismissal you make on one machine travels to your others, the same way the
artifact declarations it concerns do.

```
camp notify [flags]
```

### Examples

```
  camp notify                 # browse notices in a terminal; plain list otherwise
  camp notify --plain         # always print the plain list
  camp notify --json          # the same, for scripts and agents
  camp notify dismiss <id>    # dismiss one notice by id
  camp notify restore <id>    # show a dismissed notice again
```

### Options

```
  -h, --help    help for notify
      --json    Emit live and dismissed notices as JSON
      --plain   Print the plain list even when stdout is a terminal
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp notify dismiss

Stop showing a notice

### Synopsis

Dismiss a notice by id.

Dismissal is per signature, not per kind. Dismissing the notice for one
artifact root does not silence a root you declare later: that one has its own
id and notifies on its own terms.

```
camp notify dismiss <notice-id> [flags]
```

### Options

```
  -h, --help   help for dismiss
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp notify list

List dismissed notices

```
camp notify list [flags]
```

### Options

```
  -h, --help   help for list
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp notify restore

Show a dismissed notice again

```
camp notify restore <notice-id> [flags]
```

### Options

```
  -h, --help   help for restore
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp org

Group camps into orgs

### Synopsis

Group related camps into first-class orgs.

Every camp belongs to exactly one org (default "default"). Orgs are first-class:
they persist in the machine-wide registry, can hold zero members, and are deleted
explicitly with 'camp org delete'.

In a terminal, 'camp org' (no arguments) opens an interactive browser of orgs
and their members where you can move, create, rename, and return camps. When
piped or with --json it prints the current camp's org instead; use
'camp org which' to print the org unconditionally.

Commands:
  which   Print the current camp's org
  create  Create an org (optionally --empty) and optionally join camps
  add     Assign camps to an org (also reassigns; single-membership)
  remove  Return camps to the default org
  delete  Delete an org (empty only unless --force)

```
camp org [flags]
```

### Examples

```
  camp org                                       Browse and manage orgs interactively (TTY)
  camp org which                                 Print the current camp's org
  camp org create obey                           Add the current camp to "obey"
  camp org create empty-org --empty              Create an org with no members
  camp org add obey obey-campaign obey-content   Move camps into "obey"
  camp org remove obey-content                   Return a camp to "default"
  camp org delete empty-org                      Delete an empty org
```

### Options

```
  -h, --help          help for org
  -i, --interactive   Open the interactive org browser (prints the org list when stdout is not a terminal)
      --json          Output as JSON
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp org add

Assign camps to an org (reassigns; single-membership)

### Synopsis

Assign one or more camps to <org>.

Membership is single, so this is also the reassign verb: a camp added to a
new org leaves its previous org in the same step. The org is created implicitly.
Adding a camp already in <org> is a no-op for that camp.

```
camp org add <org> <camp>... [flags]
```

### Examples

```
  camp org add obey obey-campaign obey-content
  camp org add client-acme acme-site --json
```

### Options

```
  -h, --help   help for add
      --json   Output as JSON
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp org create

Create an org (optionally empty) and join camps

### Synopsis

Create a first-class org, optionally joining camps to it.

Run inside a camp with no camp arguments to add the current camp:
  camp org create obey

Or name the camps explicitly:
  camp org create obey obey-campaign obey-content

Create an empty org with no members (works outside a camp):
  camp org create obey --empty

Orgs are first-class: they persist in the registry even with zero members.
Joining an org that already has members is allowed; there is no "already exists"
error, and a camp already in the org is reported as unchanged.

```
camp org create <org> [camp...] [flags]
```

### Examples

```
  camp org create obey
  camp org create obey --empty
  camp org create client-acme acme-site other-site
```

### Options

```
      --empty   Create the org with no members (do not join any camp)
  -h, --help    help for create
      --json    Output as JSON
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp org delete

Delete an org (empty only unless --force)

### Synopsis

Delete a first-class org from the registry.

Empty orgs delete without flags. Orgs with members require --force, which
reassigns every member to the fallback org and then deletes the org.

The fallback org cannot be deleted.

```
camp org delete <name> [flags]
```

### Examples

```
  camp org delete empty-org
  camp org delete obey --force
  camp org delete empty-org --json
```

### Options

```
      --force   Reassign members to the fallback org, then delete
  -h, --help    help for delete
      --json    Output as JSON
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp org list

List orgs with member and active counts

```
camp org list [flags]
```

### Examples

```
  camp org list
```

### Options

```
  -h, --help   help for list
      --json   Output as JSON
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp org next

Switch to the next camp in the current camp's org

### Synopsis

Switch to the next camp in the current camp's org.

Members are ordered by name, so the cycle is stable and predictable
(a -> b -> c -> a). By default only active camps are cycled; use --all to
include inactive and reference camps.

Use with the corg shell function for instant navigation:
  corg        # cd to the next camp in this org

The --print flag outputs just the target path for shell integration, and --json
emits the resolved source and target camps.

```
camp org next [flags]
```

### Examples

```
  camp org next            # Print cd to the next org camp
  camp org next --print    # Print the target path only
  camp org next --all      # Include inactive/reference camps
  camp org next --json
```

### Options

```
      --all     Include inactive and reference camps in the cycle
  -h, --help    help for next
      --json    Output the resolved source and target camps as JSON
      --print   Print the target path only (for shell integration)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp org remove

Return camps to the default org

### Synopsis

Return one or more camps to the "default" org.

Since a camp is always in exactly one org, you do not name the org.
Removing a camp already in "default" is a no-op.

```
camp org remove <camp>... [flags]
```

### Examples

```
  camp org remove obey-content
  camp org remove acme-site other-site --json
```

### Options

```
  -h, --help   help for remove
      --json   Output as JSON
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp org rename

Rename an org, reassigning all members atomically

### Synopsis

Rename <old> to <new>, reassigning every member in one atomic write.

Errors if <old> has no members or if <new> already exists (no implicit merge).
Renaming the fallback org ("default" by default) makes <new> the new fallback.

```
camp org rename <old> <new> [flags]
```

### Examples

```
  camp org rename obey obedience
```

### Options

```
  -h, --help   help for rename
      --json   Output as JSON
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp org show

Show an org's member camps

```
camp org show <org> [flags]
```

### Examples

```
  camp org show obey
```

### Options

```
  -h, --help   help for show
      --json   Output as JSON
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp org toggle

Toggle back to the last-visited camp in the current org

### Synopsis

Toggle back to the most recently visited other camp in the current org.

"Most recently visited" is tracked by last-access time, which camp updates on
every 'camp switch' and 'camp org next'/'toggle'. Paired with 'camp org next',
this gives a natural A <-> B toggle within an org. By default only active
camps are considered; use --all to include inactive and reference camps.

Use with the corg shell function for instant navigation:
  corg t      # cd back to the last org camp you were in

```
camp org toggle [flags]
```

### Examples

```
  camp org toggle          # Print cd to the last-visited org camp
  camp org toggle --print  # Print the target path only
  camp org toggle --json
```

### Options

```
      --all     Include inactive and reference camps in the cycle
  -h, --help    help for toggle
      --json    Output the resolved source and target camps as JSON
      --print   Print the target path only (for shell integration)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp org which

Print the current camp's org

```
camp org which [flags]
```

### Examples

```
  camp org which
```

### Options

```
  -h, --help   help for which
      --json   Output as JSON
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp pack

Pack a directory into a portable .festival bundle

### Synopsis

Pack a work-unit directory into a compressed .festival archive using the Festival Bundle format.

```
camp pack [flags]
```

### Options

```
      --creator string   bundle.creator identity (default "camp")
  -h, --help             help for pack
      --json             emit info.json as JSON on stdout
      --kind string      bundle kind (explore, design, intent, note, …); inferred from path when empty
      --name string      human-readable bundle name (default: directory name)
      --no-sent-record   do not write .bundles/sent on the source tree
  -o, --output string    output .festival path (required)
      --strict           fail if out-of-root linked files are missing
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp pin

Pin a directory

### Synopsis

Pin a directory for quick navigation with 'camp go <name>' or 'cgo <name>'.

If path is omitted, the current working directory is used.

```
camp pin <name> [path] [flags]
```

### Examples

```
  camp pin code                        # Pin current directory as "code"
  camp pin design workflow/design/my-project
  camp go code                         # Jump to a pin by name
  cgo design                           # Shell jump to a pin
```

### Options

```
  -h, --help   help for pin
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp pins

List all pinned directories

### Synopsis

List all saved pins. Use 'camp pin' to add and 'camp unpin' to remove.

```
camp pins [flags]
```

### Options

```
  -h, --help   help for pins
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp plugins

List discovered camp plugins on PATH

```
camp plugins [flags]
```

### Options

```
  -h, --help   help for plugins
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp project

Manage camp projects

### Synopsis

Manage git submodules and project repositories in the camp.

A project can be:
  - a git repository tracked as a submodule under projects/
  - a machine-local linked workspace attached via symlink under projects/
  - an ordinary camp-owned directory tracked by the camp repository

Use 'camp project add' for submodules and 'camp project link' / 'camp project unlink'
for linked workspaces. Use 'camp project run' (or the 'cr -p' shell shorthand)
to run a command inside a project from anywhere in the camp.

Examples:
  camp project list                    List all projects
  camp project add git@github.com:org/repo.git  Add a new project
  camp project link                    Paste a path or browse, then confirm
  camp project link ~/code/my-project  Review that folder before linking it
  camp project run -p fest -- just build  Run a command inside a project
  camp project commit -p fest -m "fix"  Commit changes in a project submodule
  camp project rename api-old api        Rename a managed project
  camp project prune                   Delete merged branches in the cwd's project
  camp project worktree add my-branch --project fest  Create a worktree for a project
  camp project remove api-service      Remove a project

```
camp project [flags]
```

### Options

```
  -h, --help   help for project
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp project add

Add a project to camp

### Synopsis

Add a git repository as a project in the camp.

The project is cloned as a git submodule into the projects/ directory.
A worktree directory is also created for future parallel development.
The camp commit is always created so .gitmodules and the submodule pointer land together.

If you're already inside a camp, that camp is used by default.
Outside a camp, use --campaign <name-or-id> or a bare --campaign to
select a registered target camp.

Source can be:
  - SSH URL:   git@github.com:org/repo.git
  - HTTPS URL: https://github.com/org/repo.git
  - Local path (with --local): ./existing-repo

Examples:
  camp project add git@github.com:org/api.git           # Add remote repo
  camp project add https://github.com/org/web.git       # Add via HTTPS
  camp project add --local ./my-repo --name my-project  # Add existing local repo
  camp project add --campaign platform --local ./my-repo # Add outside current camp
  camp project add git@github.com:org/api.git --name backend  # Custom name

```
camp project add [source] [flags]
```

### Options

```
  -c, --campaign string   Target camp by name or ID; omit value to pick interactively
  -h, --help              help for add
  -l, --local string      Add existing local repository instead of cloning
  -n, --name string       Override project name (defaults to repo name)
  -p, --path string       Override destination path (defaults to projects/<name>)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp project commit

Commit changes in a project submodule

### Synopsis

Commit changes within a project submodule.

Auto-detects the current project from your working directory,
or use --project to specify a project by name.

Commit tags are traceability-aware: when the current project or cwd resolves
to an active festival or workitem (via path links, ancestor .workitem
markers, or festival-scoped links), the commit message carries the same
FE-<ref> / WI-<ref> tracking components that `fest commit` would
include. Use --workitem to override cwd-based resolution. When no
festival/workitem context resolves, the tag is the bare camp tag.

Examples:
  # From within a project directory
  cd projects/my-api
  camp project commit -m "Fix bug"

  # Specify project by name
  camp project commit --project my-api -m "Update deps"

```
camp project commit [flags]
```

### Options

```
  -a, --all                   Stage all changes (default true)
      --amend                 Amend the previous commit
      --auto-write            Run configured commit message writer
      --commit-large          Commit over-threshold files instead of keeping them out of git
      --commit-nested         Commit undeclared nested git repositories as gitlinks instead of keeping them out of git
  -h, --help                  help for commit
  -m, --message stringArray   Commit message (repeatable; multiple -m are joined git-style into subject + body; required unless --auto-write)
      --no-drain              Do not wait for camp's queued commits first
      --no-sync               Do not sync submodule ref even if settings enable it
  -p, --project string        Project name (auto-detected from cwd if not specified)
      --sync                  Sync submodule ref at camp root after commit (also enabled by commit.sync_project_refs setting)
      --workitem string       explicit workitem selector for the commit tag (overrides cwd-based resolution)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp project link

Link an existing local project into a camp

### Synopsis

Link an existing local directory into a camp.

The folder stays where it is. Camp adds a shortcut at projects/<name>
and a .camp file in that folder. This is not a git submodule.
For an already tracked but broken local shortcut, use 'camp project repair
<name>' to preview candidates; repair preserves the checkout's existing
.camp owner and requires explicit apply.

In a terminal, paste or type a path, or move through folders.
Enter links the folder. Tab opens a folder. Then name it, choose
the camp, and confirm before anything is written. Pass --yes,
or run the command without a terminal, to link immediately.

Inside a camp, that camp is already selected. Paste or type the
project folder, or move through the list. Outside a camp, the
screen asks which camp to use. --campaign <name-or-id> skips that
choice. A bare --campaign always asks.

Examples:
  camp project link
  camp project link ~/code/my-project
  camp project link ~/code/my-project --yes
  camp project link --campaign platform
  camp project link ~/code/my-project --name backend

```
camp project link [path] [flags]
```

### Options

```
  -c, --campaign string   Target camp by name or ID; defaults to current camp or interactive picker
  -h, --help              help for link
  -i, --interactive       Open the folder screen
  -n, --name string       Override project name (defaults to directory name)
      --no-commit         Skip automatic git commit
      --yes               Link immediately without the folder screen
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp project list

List projects in camp

### Synopsis

List all projects in the current camp.

Projects are discovered from the projects/ directory. They may be regular
git-backed entries or linked external directories.

In a terminal, 'camp project list' (with no flags) opens an interactive
browser. Press / to filter (letters including g type into the query; j/k
move among matches; enter jumps), and from the browse list g or enter jumps
to the selected project when shell integration is loaded:

  eval "$(camp shell-init zsh)"   # or bash / sh
  camp shell-init fish | source   # fish
  Invoke-Expression (& camp shell-init powershell | Out-String)   # PowerShell
  camp project list               # interactive browser; g cds into the project

Piped, with --json/--count, or with a non-table --format it prints that
format instead. -i forces the browser (and still prints the table when stdout
is not a terminal).

Output formats:
  table   - Aligned columns with headers (default)
  simple  - Project names only, one per line
  json    - JSON array for scripting

Examples:
  camp project list               Browse projects (TTY) or print the table
  camp project list --json        Output as JSON
  camp project list --format json Output as JSON
  camp project list --format simple  Names only for scripting
  camp project list --count       Print only the total number of projects

```
camp project list [flags]
```

### Options

```
      --count           Print only the total number of projects
  -f, --format string   Output format (table, simple, json) (default "table")
  -h, --help            help for list
  -i, --interactive     Open the interactive project browser (prints the table when stdout is not a terminal)
      --json            Output as JSON (shorthand for --format json)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp project new

Create a new project in camp

### Synopsis

Create a new local project as a git submodule in the camp.

The project is initialized as a git repository with an initial commit,
then added as a submodule under projects/. No remote repository is required.
The camp commit is always created so .gitmodules and the submodule pointer land together.

You can add a remote later:
  cd projects/<name>
  git remote add origin git@github.com:org/<name>.git

Examples:
  camp project new my-service             # Create new project

```
camp project new <name> [flags]
```

### Options

```
  -h, --help          help for new
  -p, --path string   Override destination path (defaults to projects/<name>)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp project prune

Delete merged branches in a project

### Synopsis

Delete local branches that have been merged into the default branch.

Auto-detects the current project from your working directory,
or accepts a project name as a positional argument.

Protected branches (default branch, current branch) are never deleted.

A merged branch's worktree is removed with it. When that worktree holds
uncommitted edits, they are saved first and the command prints how to restore
them; saved edits are dropped after 90 days. Files git ignores one by one, such
as .env.local, are saved with them. Folders ignored as a whole, such as
node_modules/ or a build folder, are deleted and not saved; the confirmation
and the result name them. The worktree is kept instead when it is locked, was
edited in the last 14 days, has a merge or rebase in progress, holds more than
50 MiB of uncommitted and ignored files, or has changes inside a submodule
that a save could not capture.

A branch whose upstream is gone is treated as merged when its commits match a
commit on the default branch, or when GitHub (through the gh CLI) reports a
merged pull request whose head is the branch's local tip.

Examples:
  camp project prune                     # Prune current project
  camp project prune camp                # Prune by name
  camp project prune -p camp             # Prune by flag
  camp project prune --dry-run           # Preview what would be deleted
	camp project prune --remote            # Also prune stale remote tracking refs
  camp project prune --remote-delete     # Also delete merged branches on origin
  camp project prune --keep-dirty        # Never remove a worktree with uncommitted edits
  camp project prune --saved             # List saved uncommitted edits
  camp project prune --restore my-branch # Recreate a removed worktree with its saved edits
  camp project prune --drop my-branch    # Delete saved edits now

```
camp project prune [project-name] [flags]
```

### Options

```
      --discard-dirty    Remove worktrees with uncommitted changes without saving them (unpushed submodule commits still keep a worktree)
      --drop string      Delete the saved edits for this branch
  -n, --dry-run          Preview without deleting
  -f, --force            Skip local branch deletion confirmation
  -h, --help             help for prune
      --keep-dirty       Keep every worktree that has uncommitted changes
  -p, --project string   Project name (auto-detected from cwd)
      --remote           Also prune stale remote tracking refs
      --remote-delete    Also delete merged branches on origin (destructive)
      --restore string   Recreate the removed worktree for this branch with its saved edits
      --saved            List uncommitted edits saved from removed worktrees
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp project prune all

Delete merged branches across all projects

### Synopsis

Delete local branches that have been merged into the default branch,
across every project submodule in the camp.

Produces a per-project summary showing what was (or would be) pruned.

Examples:
  camp project prune all                 # Prune all projects
  camp project prune all --dry-run       # Preview across all projects
  camp project prune all --force         # Skip confirmation for each project
  camp project prune all --remote        # Also prune stale remote tracking refs

```
camp project prune all [flags]
```

### Options

```
  -h, --help   help for all
```

### Options inherited from parent commands

```
      --discard-dirty   Remove worktrees with uncommitted changes without saving them (unpushed submodule commits still keep a worktree)
  -n, --dry-run         Preview without deleting
  -f, --force           Skip local branch deletion confirmation
      --keep-dirty      Keep every worktree that has uncommitted changes
      --no-color        disable colored output
      --remote          Also prune stale remote tracking refs
      --remote-delete   Also delete merged branches on origin (destructive)
```
---

## camp project remote

Manage remotes for a project

### Synopsis

Manage git remotes for a camp project.

Auto-detects the current project from your working directory, or use --project
to specify explicitly.

Commands:
  list      List remotes (default)
  set-url   Update a remote URL atomically across all locations
  add       Add a new remote
  remove    Remove a remote
  rename    Rename a remote

Examples:
  # From within a project directory
  cd projects/my-api
  camp project remote                          # List remotes
  camp project remote set-url git@github.com:org/new-repo.git
  camp project remote add upstream git@github.com:org/upstream.git
  camp project remote remove upstream
  camp project remote rename upstream fork

  # With explicit project
  camp project remote list --project my-api

```
camp project remote [flags]
```

### Options

```
  -h, --help             help for remote
  -p, --project string   Project name (auto-detected from cwd if not specified)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp project remote add

Add a new remote to the project

### Synopsis

Add a new git remote to the project repository.

This does NOT modify .gitmodules. Use set-url to change the canonical
origin for a submodule. Use this command to add secondary remotes such
as an upstream fork or a mirror.

After adding, a git fetch is performed to verify connectivity and
report how many refs are available.

Examples:
  camp project remote add upstream git@github.com:org/upstream.git
  camp project remote add mirror https://gitlab.com/org/repo.git

```
camp project remote add <name> <url> [flags]
```

### Options

```
  -h, --help   help for add
```

### Options inherited from parent commands

```
      --no-color         disable colored output
  -p, --project string   Project name (auto-detected from cwd if not specified)
```
---

## camp project remote list

List remotes for the project

### Synopsis

List all git remotes configured for the current project.

For submodule projects, also shows whether the origin URL matches
the canonical URL declared in .gitmodules.

Examples:
  camp project remote list
  camp project remote list --project my-api

```
camp project remote list [flags]
```

### Options

```
  -h, --help   help for list
```

### Options inherited from parent commands

```
      --no-color         disable colored output
  -p, --project string   Project name (auto-detected from cwd if not specified)
```
---

## camp project remote remove

Remove a remote from the project

### Synopsis

Remove a git remote from the project repository.

Removing the "origin" remote is blocked by default because it is the
canonical remote for submodule tracking. Use --force to override.

When --force is used to remove origin from a submodule project, the
.gitmodules entry is also cleaned up to keep the camp consistent.

Note: if you want to change the canonical URL instead of removing it,
use "camp project remote set-url".

Examples:
  camp project remote remove upstream
  camp project remote remove origin --force   # also cleans .gitmodules

```
camp project remote remove <name> [flags]
```

### Options

```
  -f, --force   Allow removing the origin remote (dangerous)
  -h, --help    help for remove
```

### Options inherited from parent commands

```
      --no-color         disable colored output
  -p, --project string   Project name (auto-detected from cwd if not specified)
```
---

## camp project remote rename

Rename a remote in the project

### Synopsis

Rename a git remote in the project repository.

Renaming away from "origin" is blocked by default for submodule projects
because submodule tracking depends on the "origin" remote name. A future
"git submodule sync" would recreate origin from .gitmodules, undoing the
rename and leaving the project in a confusing state.

Use --force to override this guard. If you need to change the URL instead,
use "camp project remote set-url".

Renaming TO "origin" is allowed and will update .gitmodules to use the
new remote's URL as the canonical submodule URL.

Examples:
  camp project remote rename upstream fork
  camp project remote rename origin old-origin --force

```
camp project remote rename <old> <new> [flags]
```

### Options

```
  -f, --force   Allow renaming away from origin (submodule tracking may break)
  -h, --help    help for rename
```

### Options inherited from parent commands

```
      --no-color         disable colored output
  -p, --project string   Project name (auto-detected from cwd if not specified)
```
---

## camp project remote set-url

Update a remote URL for the project

### Synopsis

Update a remote URL across all tracked locations with automatic rollback.

For submodule projects, updates three locations in order:
  1. .gitmodules  (canonical, tracked in git)
  2. local git submodule config (.git/config of the camp root)
  3. remote config inside the project repo

If any step fails, previous steps are automatically rolled back to keep
all locations consistent. If rollback also fails, recovery instructions
are printed so you can fix it manually.

For non-submodule projects, only the remote config is updated.

Flags:
  --name      Remote name to update (default: origin)
  --no-verify Skip connectivity check after updating
  --no-stage  Skip auto-staging .gitmodules

Examples:
  camp project remote set-url git@github.com:org/new-name.git
  camp project remote set-url https://github.com/org/repo.git --name upstream
  camp project remote set-url git@github.com:org/repo.git --no-verify

```
camp project remote set-url <url> [flags]
```

### Options

```
  -h, --help          help for set-url
  -n, --name string   Remote name to update (default "origin")
      --no-stage      Skip auto-staging .gitmodules
      --no-verify     Skip connectivity check after updating
```

### Options inherited from parent commands

```
      --no-color         disable colored output
  -p, --project string   Project name (auto-detected from cwd if not specified)
```
---

## camp project remove

Remove a project from camp

### Synopsis

Remove a project from the camp.

By default, this only removes the project from git submodule tracking.
The project directory is removed from the working tree by git rm. Pass --delete
to also remove nonempty worktree directories managed by camp. Empty worktree
directories are cleaned up automatically.

For linked projects, prefer 'camp project unlink'. Linked projects are
machine-local symlinks and are never deleted through this command.

Use --delete to also remove all project files. This is destructive
and requires confirmation unless --force is also specified.

Examples:
  camp project remove api-service           # Unregister submodule only
  camp project remove api-service --delete  # Also delete files (confirms)
  camp project remove api-service --delete --force  # Delete without confirmation
  camp project remove api-service --dry-run # Show what would be done

```
camp project remove <name> [flags]
```

### Options

```
  -d, --delete      Also delete project files (destructive)
      --dry-run     Show what would be done without making changes
  -f, --force       Skip confirmation prompts
  -h, --help        help for remove
      --no-commit   Skip automatic git commit
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp project rename

Rename a managed project

### Synopsis

Rename a managed project and migrate its active Camp references.

Supported projects are declared Git submodules, linked workspace symlinks,
and ordinary camp-owned directories tracked by the camp repository.
Dirty project checkouts and linked worktrees are preserved. Destination
collisions and unmanaged directories are rejected before mutation.

In a terminal, with neither --json nor --yes, the command opens a review
before it writes. Choose the project, type the new name, and confirm the
plan. Pass both names with --yes, or run the command without a terminal,
to apply immediately. --json keeps the scripted plan and result.

Camp never guesses that an upstream repository was renamed. Pass --remote-url
to change origin explicitly as part of the same transaction. Inside the
review, u edits that URL before you confirm.

Examples:
  camp project rename
  camp project rename api-old api
  camp project rename api-old api --yes
  camp project mv api-old api
  camp project rename obey-installer festival-installer \
    --remote-url git@github.com:Obedience-Corp/festival-installer.git
  camp project rename api-old api --dry-run --json

```
camp project rename [current] [new] [flags]
```

### Options

```
  -c, --campaign string     Target camp by name or ID; omit value to pick interactively
      --dry-run             Print the complete plan without writing
  -h, --help                help for rename
  -i, --interactive         Open the review screen
      --json                Output a versioned JSON plan or result
      --no-commit           Apply the rename without a camp commit
      --no-verify           Skip remote connectivity verification
      --remote-url string   Explicitly update the project's origin URL
      --yes                 Apply immediately without the review screen
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp project repair

Preview repair of a broken local project link

### Synopsis

Inspect a broken projects/<name> link and possible local checkouts.

Discovery searches registered camps for checkouts with the same project name.
The preview shows each checkout's origin and existing .camp owner. A matching
folder name is only a discovery hint; select the intended checkout with --path.
Preview never changes the link, checkout, marker, or Git index. --apply
requires --path and replaces only a still-broken link; --undo restores the
saved old target. Repair changes a tracked symlink in the camp working tree
when that link is tracked. Neither action commits or changes checkout ownership.
Undo state is stored beside the local camp registry. The normal 'project link'
command creates a new shortcut and may attach the checkout; repair only
replaces an existing broken shortcut. See docs/guides/clone-sync-recovery.md.

Examples:
  camp project repair obey-voice
  camp project repair obey-voice --path ~/code/obey-voice
  camp project repair obey-voice --path ~/code/obey-voice --apply
  camp project repair obey-voice --undo
  camp project repair obey-voice --campaign obey-campaign --json

```
camp project repair <name> [flags]
```

### Options

```
      --apply             Apply the selected repair without committing
  -c, --campaign string   Target camp by registered name or ID
  -h, --help              help for repair
      --json              Output preview as JSON
      --path string       Inspect an explicit local checkout
      --undo              Restore the saved original link target
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp project run

Run a command inside a project directory, like cr but project-scoped

### Synopsis

Run a command inside a project directory from anywhere in the camp.

This is the project-scoped counterpart to 'camp run' (cr): cr runs from the
camp root, camp project run (cr -p) runs inside a project.

The project is resolved in this order:
  1. --project / -p flag (explicit project name, tab-completes registered projects)
  2. Auto-detect from current working directory
  3. Interactive fuzzy picker (if neither above applies)

Use -- to separate camp flags from the command to execute.

Examples:
  # Interactive project picker, then run command
  camp project run -- ls -la

  # Specify project explicitly
  camp project run -p fest -- just build
  camp project run --project camp -- go test ./...

  # Auto-detect from cwd (inside projects/fest/)
  camp project run -- just test all

  # Simple commands (no -- needed when no flags)
  camp project run make build

  # POSIX/fish shell shorthand (after loading that shell's camp integration)
  cr -p fest -- just build
  cr -p camp go test ./...

On Windows, the command is run directly with literal arguments. For a shell
expression, invoke powershell.exe -Command explicitly. Outside Windows, the
command retains its existing shell-expression behavior.

```
camp project run [--project <name>] [--] <command> [args...] [flags]
```

### Options

```
  -h, --help             help for run
  -p, --project string   Project name (auto-detected from cwd, or interactive picker if omitted)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp project stage

Stage changes in a project submodule

### Synopsis

Stage changes within a project submodule without committing.

Runs the same auto-staging logic as 'camp project commit' (including
stale lock file cleanup) but stops before creating a commit, so you can
use a different commit strategy.

Auto-detects the current project from your working directory,
or use --project to specify a project by name.

Examples:
  # From within a project directory
  cd projects/my-api
  camp project stage

  # Specify project by name
  camp project stage --project my-api

```
camp project stage [flags]
```

### Options

```
  -h, --help             help for stage
  -p, --project string   Project name (auto-detected from cwd if not specified)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp project unlink

Unlink a linked project from a camp

### Synopsis

Remove a linked project symlink from a camp without touching the
external workspace contents.

If name is omitted, the current linked project is inferred from the working
directory.

Use this for linked workspaces added with 'camp project link'. This command
removes the symlink entry from projects/ and cleans up the linked repo's local
.camp marker when it belongs to the selected camp.

If you're already inside a camp, that camp is used by default.
Outside a camp, use --campaign <name-or-id> or a bare --campaign to
pick a registered target camp interactively.

Examples:
  camp project unlink
  camp project unlink my-project
  camp project unlink my-project --campaign platform
  camp project unlink --campaign platform
  camp project unlink my-project --campaign
  camp project unlink my-project --dry-run

```
camp project unlink [name] [flags]
```

### Options

```
  -c, --campaign string   Target camp by name or ID; omit value to pick interactively
      --dry-run           Show what would be done without making changes
  -h, --help              help for unlink
      --no-commit         Skip automatic git commit
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp project worktree

Manage worktrees for a project

### Synopsis

Manage git worktrees for the current project.

Worktrees allow you to have multiple working directories for the same repository,
enabling parallel development on different branches without stashing or switching.

Auto-detects the current project from your working directory, or use --project
to specify explicitly.

All worktrees are created at: projects/worktrees/<project>/<worktree-name>/

Commands:
  add       Create a new worktree
  list      List worktrees for the project
  remove    Remove a worktree

Examples:
  # From within a project directory
  cd projects/my-api
  camp project worktree add feature-auth      # Creates new branch based on current
  camp project worktree add fix --start-point main  # New branch based on main
  camp project worktree list
  camp project worktree remove feature-auth

  # With explicit project
  camp project worktree add feature-xyz --project my-api

```
camp project worktree [flags]
```

### Options

```
  -h, --help   help for worktree
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp project worktree add

Create a new worktree for the project

### Synopsis

Create a new git worktree for the current project.

Auto-detects the project from your current directory, or use --project
to specify explicitly.

The worktree will be created at: projects/worktrees/<project>/<name>/

By default, creates a new branch with the worktree name based on the current branch.
Use --branch to checkout an existing branch instead.

If origin/<name> exists and no local branch does, camp refuses rather than
forking a divergent local branch from HEAD. Use --track origin/<name> (or
--branch <name>) instead.

Examples:
  # Create worktree with new branch based on current branch (default)
  camp project worktree add feature-auth

  # Create worktree with new branch based on main
  camp project worktree add experiment --start-point main

  # Checkout existing branch (instead of creating new)
  camp project worktree add hotfix --branch hotfix-123

  # Track a remote branch
  camp project worktree add pr-review --track origin/feature-xyz

  # Explicit project
  camp project worktree add feature --project my-api

  # Link a design/explore workitem so camp p commit in the worktree tags WI-*
  camp project worktree add fest-list-watch --project fest --workitem WI-2a7950
  camp project worktree add settings-tui --project camp --workitem workflow/design/camp-settings-tui

```
camp project worktree add <name> [flags]
```

### Options

```
  -b, --branch string        Checkout existing branch instead of creating new one
  -h, --help                 help for add
  -p, --project string       Project name (auto-detected from cwd if not specified)
  -s, --start-point string   Base branch/commit for new branch (default: current branch)
  -t, --track string         Remote branch to track (creates new local tracking branch)
      --workitem string      workitem selector (ref, path, or id) to primary-link to this worktree for camp p commit tags
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp project worktree list

List worktrees for the project

### Synopsis

List all worktrees for the current project.

Auto-detects the project from your current directory, or use --project
to specify explicitly.

Examples:
  # From within a project
  cd projects/my-api
  camp project worktree list

  # Explicit project
  camp project worktree list --project my-api

```
camp project worktree list [flags]
```

### Options

```
  -h, --help             help for list
  -p, --project string   Project name (auto-detected from cwd if not specified)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp project worktree remove

Remove a worktree

### Synopsis

Remove a worktree from the current project.

Auto-detects the project from your current directory, or use --project
to specify explicitly.

Examples:
  # From within a project
  cd projects/my-api
  camp project worktree remove feature-auth

  # Force remove (even with uncommitted changes)
  camp project worktree remove experiment --force

  # Explicit project
  camp project worktree remove feature --project my-api

```
camp project worktree remove <name> [flags]
```

### Options

```
  -f, --force            Force removal even with uncommitted changes
  -h, --help             help for remove
  -p, --project string   Project name (auto-detected from cwd if not specified)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp promote

Promote any intent, workitem, or festival (universal front door)

```
camp promote [id] [flags]
```

### Options

```
      --dest string     Destination override (doc/festival targets)
      --dry-run         Preview without making changes
      --force           Skip readiness checks
      --goal string     Festival goal override
  -h, --help            help for promote
      --json            Machine-readable output; implies non-interactive
      --keep            Keep the source (festival/doc targets)
      --no-commit       Skip auto-commit
      --target string   Promote target (kind-specific); required in non-interactive mode
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp pull

Pull latest changes from remote

### Synopsis

Pull latest changes from the remote repository.

Works from anywhere within the camp - always pulls to
the camp root repository.

Use --sub to pull the submodule detected from your current directory.
Use --project to pull a specific project.
Use 'camp pull all' to pull all repos with upstream tracking.

Any git pull flags are passed through (e.g. --rebase, --ff-only).

Examples:
  camp pull                    # Pull current branch (merge)
  camp pull --rebase           # Pull with rebase
  camp pull --ff-only          # Fast-forward only
  camp pull --sub              # Pull current submodule
  camp pull --project=projects/camp  # Pull camp project
  camp pull all                # Pull all repos
  camp pull all --ff-only      # Pull all repos, fast-forward only

```
camp pull [flags] [remote] [branch]
```

### Options

```
  -h, --help   help for pull
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp pull all

Pull latest changes for all repos

### Synopsis

Pull latest changes for all repositories in the camp.

Scans the camp root and all submodules, checks which have a tracking
branch with upstream, and pulls them. Any extra flags are passed through
to git pull for each repo.

Repos in detached HEAD state or without upstream tracking are skipped.
Use --default-branch to auto-checkout each submodule's default branch
before pulling. This is useful when submodules are on stale feature
branches whose remote tracking branch has been deleted.

By default, nested submodules (e.g. inside monorepos) are included.
Use --no-recurse to only pull top-level submodules.

The camp root pulls first, then submodules pull concurrently (8 at a
time by default; set with --parallel N). Results print in .gitmodules
order. In a terminal, a live area below the results shows the repos
pulling right now and overall progress; piped output prints one plain
line per repo.

Examples:
  camp pull all                      # Pull all repos
  camp pull all --rebase             # Pull all repos with rebase
  camp pull all --ff-only            # Fast-forward only for all repos
  camp pull all --no-recurse         # Only top-level submodules
  camp pull all --default-branch     # Checkout default branch first
  camp pull all --parallel 2         # Pull at most 2 submodules at once

```
camp pull all [git pull flags] [flags]
```

### Options

```
  -h, --help   help for all
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp push

Push camp changes to remote

### Synopsis

Push camp changes to the remote repository.

Works from anywhere within the camp - always pushes from
the camp root repository.

Use --sub to push from the submodule detected from your current directory.
Use --project to push from a specific project.
Use 'camp push all' to push all repos that have unpushed commits.

Examples:
  camp push                    # Push current branch
  camp push origin main        # Push to specific remote/branch
  camp push --force            # Force push
  camp push -u origin feature  # Push and set upstream
  camp push --sub              # Push current submodule
  camp push --project=projects/camp  # Push camp project
  camp push all                # Push all repos with unpushed commits
  camp push all --force        # Force push all repos

```
camp push [flags] [remote] [branch]
```

### Options

```
  -h, --help   help for push
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp push all

Push all repos with unpushed commits

### Synopsis

Push all repositories in the camp that have unpushed commits.

Scans all submodules and the camp root, checks which have commits
ahead of their upstream, and pushes them. Any extra flags are passed
through to git push for each repo.

By default, nested submodules (e.g. inside monorepos) are included.
Use --no-recurse to only push top-level submodules.

Examples:
  camp push all              # Push all repos with unpushed commits
  camp push all --force      # Force push all repos
  camp push all -u origin    # Push and set upstream for all
  camp push all --no-recurse # Only top-level submodules

```
camp push all [git push flags] [flags]
```

### Options

```
  -h, --help   help for all
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest

Manage working contexts within a camp

### Synopsis

Manage working contexts within a camp.

A quest is a long-lived working context: a sub-initiative that may span
multiple projects, agent sessions, documents, and festivals over days or
weeks. Think of it as the current "what am I working on" scope, not a
single task or feature ticket.

Quests live under .campaign/quests/ and are orthogonal to planning (which
lives in festivals). A quest groups related activity; a festival plans and
executes specific deliverables within that activity.

Examples:
  camp quest create "q2-reliability" --purpose "harden platform for Q2 launch"
  camp quest create "data-pipeline-rethink" --no-editor
  camp quest list
  camp quest pause q2-reliability
  camp quest complete data-pipeline-rethink

```
camp quest [flags]
```

### Options

```
  -h, --help   help for quest
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest archive

Archive a quest

```
camp quest archive <quest> [flags]
```

### Options

```
  -h, --help        help for archive
      --no-commit   Don't create a git commit
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest checklist

List the checklist for a quest

### Synopsis

List the checklist (workitem-aware todos) owned by a quest.

A checklist is the thin layer between a quest and its workitems: an ordered set
of work units, each optionally linked to a workitem, so an initiative can be
divided across agents and sessions without promoting everything into a festival.

Examples:
  camp quest checklist samantha
  camp quest checklist samantha --open
  camp quest checklist samantha --json

```
camp quest checklist <quest> [flags]
```

### Options

```
  -h, --help   help for checklist
      --json   Emit JSON output
      --open   Show only open items (not done or dropped)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest clear

Clear the current terminal's quest context

### Synopsis

Clear the terminal-local quest context by unsetting CAMP_QUEST.

The shell wrapper installed by 'camp shell-init' evaluates this automatically.
Without the wrapper:

  eval "$(camp quest clear --shell bash)"

```
camp quest clear [flags]
```

### Options

```
  -h, --help           help for clear
      --shell string   Shell dialect: posix (bash/zsh) or fish (default posix)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest complete

Mark a quest completed

```
camp quest complete <quest> [flags]
```

### Options

```
  -h, --help        help for complete
      --no-commit   Don't create a git commit
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest create

Create a new quest

### Synopsis

Create a new working context within a camp.

A quest is a long-lived scope of work: not a single feature or task, but a
broader initiative that may span projects, sessions, and festivals.

CAPTURE MODES:
  TUI (default)         Step-through form (name, purpose, description, tags)
  Non-interactive       Provide --no-editor or --description for agent use
  Deep (--edit)         Full YAML template in $EDITOR

A quest may optionally be bound to a workitem at creation time. Pass
--workitem <selector> to bind non-interactively (the selector accepts a
workitem ref, stable id, key, path, directory slug, or festival id), or pick
one from the optional binding step in the interactive TUI. The binding is
stored exactly as "camp quest link" would store it, so it renders through
"camp quest show" and "camp quest links" with no extra steps.

Examples:
  camp quest create                                    Interactive TUI
  camp quest create q2-reliability                     TUI with name pre-filled
  camp quest create q2-reliability --no-editor --purpose "harden platform"
  camp quest create data-pipeline --description "..."  Non-interactive
  camp quest create -e customer-onboarding             Deep capture with $EDITOR
  camp quest create launch --no-editor --workitem SC0001  Bind a festival workitem
  camp quest create launch --json --no-editor          Structured create result
  camp quest create launch --no-editor --open          Optional bounded app reveal

```
camp quest create [name] [flags]
```

### Options

```
      --description string   Full description
  -e, --edit                 Open in $EDITOR for deep capture
  -h, --help                 help for create
      --json                 Output structured creation result (non-interactive)
      --no-commit            Don't create a git commit
      --no-editor            Skip editor and create directly from flags
      --open                 Optionally reveal the created quest in an already running app
      --purpose string       Short purpose statement
      --tags string          Comma-separated tags
      --workitem string      Bind a workitem by selector (ref, id, key, path, slug, or festival id)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest default

Resolve or create an open default quest

### Synopsis

Return the current open fallback quest, creating a fresh default when
previous defaults are paused, completed, or archived. Existing quests and their
workspaces stay unchanged. The new default has a distinct ID and is reused by
later calls, including concurrent calls. Merely naming a quest "default" does
not make it the fallback.

This command does not commit or open an editor. Read-only callers should use
camp quest list --json --no-scaffold instead.

Examples:
  camp quest default
  camp quest default --json

```
camp quest default [flags]
```

### Options

```
  -h, --help   help for default
      --json   Output the resolved quest and whether it was created
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest edit

Edit an existing quest

### Synopsis

Edit quest metadata in your preferred editor.

This opens a temporary YAML file, validates the edited result, and writes the
updated quest back to its canonical location.

Examples:
  camp quest edit platform-launch

```
camp quest edit <quest> [flags]
```

### Options

```
  -h, --help        help for edit
      --no-commit   Don't create a git commit
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest item

Manage checklist items on a quest

### Synopsis

Manage the ordered checklist items owned by a quest.

Items are the thin unit of work under a quest. Each item may optionally link a
workitem so one design/explore packet can back several slices of work.

Examples:
  camp quest item add samantha "Ship meeting recorder" --workitem samantha-meeting-recorder
  camp quest item done samantha 01eedb
  camp quest item rank samantha 01eedb 15
  camp quest item link-workitem samantha 01eedb samantha-remote-access

```
camp quest item [flags]
```

### Options

```
  -h, --help   help for item
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest item add

Add a checklist item to a quest

```
camp quest item add <quest> <title> [flags]
```

### Options

```
  -h, --help              help for add
      --json              Emit JSON output
      --no-commit         Don't create a git commit
      --notes string      Short note (depth belongs in the workitem)
      --rank int          Explicit sort rank (default: appended after the last item)
      --status string     Initial status: open|doing|done|dropped (default open)
      --workitem string   Link a workitem by id, key, path, or ref
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest item done

Mark a checklist item done

```
camp quest item done <quest> <item> [flags]
```

### Options

```
  -h, --help        help for done
      --json        Emit JSON output
      --no-commit   Don't create a git commit
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest item edit

Edit a checklist item's title, notes, or status

```
camp quest item edit <quest> <item> [flags]
```

### Options

```
  -h, --help            help for edit
      --json            Emit JSON output
      --no-commit       Don't create a git commit
      --notes string    New note
      --status string   New status: open|doing|done|dropped
      --title string    New title
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest item link-workitem

Link a workitem to a checklist item

```
camp quest item link-workitem <quest> <item> <selector> [flags]
```

### Options

```
  -h, --help        help for link-workitem
      --json        Emit JSON output
      --no-commit   Don't create a git commit
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest item rank

Set a checklist item's sort rank

```
camp quest item rank <quest> <item> <rank> [flags]
```

### Options

```
  -h, --help        help for rank
      --json        Emit JSON output
      --no-commit   Don't create a git commit
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest item reopen

Reopen a completed checklist item

```
camp quest item reopen <quest> <item> [flags]
```

### Options

```
  -h, --help        help for reopen
      --json        Emit JSON output
      --no-commit   Don't create a git commit
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest item unlink-workitem

Remove the workitem link from a checklist item

```
camp quest item unlink-workitem <quest> <item> [flags]
```

### Options

```
  -h, --help        help for unlink-workitem
      --json        Emit JSON output
      --no-commit   Don't create a git commit
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest link

Link a camp artifact to a quest

### Synopsis

Associate a camp artifact (intent, design, festival, project, document)
with a quest for traceability.

The link type is auto-detected from the path:
  .campaign/intents/ → intent
  workflow/design/   → design
  workflow/explore/  → explore
  festivals/         → festival
  projects/          → project
  (other)            → document

Use --type to override auto-detection.

Examples:
  camp quest link myquest .campaign/intents/inbox/some-intent.md
  camp quest link myquest projects/camp
  camp quest link myquest docs/spec.md --type spec

```
camp quest link <quest> <path> [flags]
```

### Options

```
  -h, --help          help for link
      --no-commit     Don't create a git commit
      --type string   Override auto-detected link type
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest links

List linked artifacts for a quest

### Synopsis

Display all camp artifacts linked to a quest.

Default output is a table. Use --json for machine-readable output.

Examples:
  camp quest links myquest
  camp quest links myquest --json

```
camp quest links <quest> [flags]
```

### Options

```
  -h, --help   help for links
      --json   Output as JSON
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest list

List quests

### Synopsis

List quests in the current camp.

In a terminal, 'camp quest list' (with no flags) opens an interactive
browser that uses the same TUI components as 'camp list' (boxed frame,
status-grouped rows, collapsing help). Press j/k to move, y to copy the
quest path, f to cycle live / all / dungeon, and g or enter to jump to
the selected quest when shell integration is loaded:

  eval "$(camp shell-init zsh)"   # or bash / sh
  camp shell-init fish | source   # fish
  Invoke-Expression (& camp shell-init powershell | Out-String)   # PowerShell
  camp quest list                 # interactive browser; g cds into the quest

Piped or with --json it prints that format instead. --status/--all/--dungeon
print the filtered table. -i forces the browser (and still prints the table
when stdout is not a terminal).

```
camp quest list [flags]
```

### Options

```
      --all              Include dungeon quests
      --dungeon          Show only dungeon quests
  -h, --help             help for list
  -i, --interactive      Open the interactive quest browser (prints the table when stdout is not a terminal)
      --json             Emit JSON output
      --status strings   Filter by quest status
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest pause

Pause an active quest

```
camp quest pause <quest> [flags]
```

### Options

```
  -h, --help        help for pause
      --no-commit   Don't create a git commit
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest rename

Rename a quest

### Synopsis

Rename a quest without changing its immutable directory slug.

Examples:
  camp quest rename cost-reduction infrastructure-efficiency

```
camp quest rename <quest> <new-name> [flags]
```

### Options

```
  -h, --help        help for rename
      --no-commit   Don't create a git commit
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest restore

Restore a quest from the dungeon

```
camp quest restore <quest> [flags]
```

### Options

```
  -h, --help        help for restore
      --no-commit   Don't create a git commit
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest resume

Resume a paused quest

```
camp quest resume <quest> [flags]
```

### Options

```
  -h, --help        help for resume
      --no-commit   Don't create a git commit
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest show

Show quest metadata

### Synopsis

Show quest metadata in human-readable, JSON, or raw YAML form.

Examples:
  camp quest show qst_default
  camp quest show platform-launch --json
  camp quest show platform-launch --yaml

```
camp quest show <quest> [flags]
```

### Options

```
  -h, --help   help for show
      --json   Output JSON
      --yaml   Output raw YAML
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest status

Show the active terminal quest context

```
camp quest status [flags]
```

### Options

```
  -h, --help   help for status
      --json   Emit JSON output
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest unlink

Remove a linked artifact from a quest

### Synopsis

Remove the association between a camp artifact and a quest.

The path must match exactly as it was linked (camp-root-relative).

Examples:
  camp quest unlink myquest .campaign/intents/inbox/some-intent.md
  camp quest unlink myquest projects/camp

```
camp quest unlink <quest> <path> [flags]
```

### Options

```
  -h, --help        help for unlink
      --no-commit   Don't create a git commit
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest update

Update quest metadata

### Synopsis

Update quest metadata without opening an editor.

Omitted fields are left unchanged. Provide an empty value to clear a field.

Examples:
  camp quest update platform-launch --purpose "harden launch path"
  camp quest update platform-launch --description ""
  camp quest update platform-launch --purpose "..." --description "..."

```
camp quest update <quest> [flags]
```

### Options

```
      --description string   Full description
  -h, --help                 help for update
      --no-commit            Don't create a git commit
      --purpose string       Short purpose statement
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp quest use

Activate a quest for the current terminal

### Synopsis

Activate a quest as the working context for the current terminal.

This prints shell code that sets CAMP_QUEST for the current shell, so
child processes (including camp itself) inherit the quest. It is terminal-local:
other terminals in the same camp keep their own context.

The shell wrapper installed by 'camp shell-init' evaluates this automatically.
To activate without the wrapper:

  eval "$(camp quest use billing --shell bash)"

Examples:
  camp quest use billing
  camp quest use billing --allow-dungeon

```
camp quest use <quest> [flags]
```

### Options

```
      --allow-dungeon   Allow activating a completed or archived quest
  -h, --help            help for use
      --shell string    Shell dialect: posix (bash/zsh) or fish (default posix)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp refs-sync

Sync submodule ref pointers in camp root

### Synopsis

Update the camp root's recorded submodule pointers to match
each submodule's current HEAD. Creates a single atomic commit.

Without arguments, syncs all submodules. Specify paths to sync specific ones.

Examples:
  camp refs-sync                      # Sync all dirty refs
  camp refs-sync projects/camp        # Sync specific submodule
  camp refs-sync --dry-run            # Show plan without executing

```
camp refs-sync [submodule...] [flags]
```

### Options

```
  -n, --dry-run   Show plan without executing
  -f, --force     Skip safety checks (staged changes)
  -h, --help      help for refs-sync
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp register

Register a camp in the global registry

### Synopsis

Register an existing camp in the global registry.

This adds the camp to the registry at ~/.obey/campaign/registry.json,
enabling it to appear in 'camp list' and be accessible via navigation commands.

Note: 'camp init' automatically registers new camps. This command is for
registering existing camps that weren't created with camp or were unregistered.

If the specified path is not a camp (has no .campaign/ directory),
you'll be offered the option to initialize it.

Examples:
  camp register                          # Register current directory
  camp register ~/Dev/my-project         # Register specified path
  camp register . --name custom-name     # Override the camp name
  camp register . --type research        # Override the camp type

```
camp register [path] [flags]
```

### Options

```
  -h, --help          help for register
  -n, --name string   Override camp name
  -t, --type string   Override camp type (product, research, tools, personal)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp registry

Manage the camp registry

### Synopsis

Manage the camp registry at ~/.obey/campaign/registry.json.

The registry tracks all known camps for quick navigation and lookup.
Use these commands to maintain registry health and resolve issues.

Commands:
  prune   Remove stale entries (camps that no longer exist)
  sync    Update registry entry for current camp
  check   Validate registry integrity

```
camp registry [flags]
```

### Examples

```
  camp registry prune             Remove entries for non-existent camps
  camp registry prune --dry-run   Show what would be removed
  camp registry sync              Update path for current camp
  camp registry check             Check for issues
```

### Options

```
  -h, --help   help for registry
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp registry check

Check registry integrity

### Synopsis

Validate the registry and report any issues found.

Checks for:
- Stale entries (paths that don't exist)
- Missing .campaign/ directories
- Camps in /tmp/ directories
- Duplicate entries (multiple IDs pointing to the same path)

Examples:
  camp registry check   Show any registry issues

```
camp registry check [flags]
```

### Options

```
  -h, --help   help for check
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp registry prune

Remove stale registry entries

### Synopsis

Remove registry entries where the camp no longer exists.

Checks each registered path and removes entries where:
- The path no longer exists
- The path has no .campaign/ directory

Options:
  --dry-run       Show what would be removed without making changes
  --include-temp  Also remove entries in /tmp/ directories

Examples:
  camp registry prune             Remove stale entries
  camp registry prune --dry-run   Preview what would be removed
  camp registry prune --include-temp  Also clean up test camps

```
camp registry prune [flags]
```

### Options

```
      --dry-run        Show what would be removed without making changes
  -h, --help           help for prune
      --include-temp   Also remove entries in /tmp/ directories
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp registry sync

Sync current camp with registry

### Synopsis

Update the registry entry for the current camp.

Run this after moving a camp directory to update its path
in the registry. Reads the camp ID from .campaign/campaign.yaml
and updates (or adds) the registry entry.

Examples:
  camp registry sync   # Run from inside a camp

```
camp registry sync [flags]
```

### Options

```
  -h, --help   help for sync
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp root

Print the current camp root

### Synopsis

Print the current camp root relative to the current working directory.

```
camp root [flags]
```

### Examples

```
  camp root
  camp root --json
```

### Options

```
  -h, --help   help for root
      --json   output as JSON
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp run

Execute command from camp root, or just recipe in a project

### Synopsis

Execute any command from the camp root directory, or run just recipes
in a project directory.

If the first argument exactly matches a project name (a directory in projects/
with a git repo), camp dispatches to 'just' in that project's directory.
Any remaining arguments are passed as the recipe and arguments to just.

If the first argument does not match a project, it is treated as a command
and executed from the camp root directory.

Use @shortcut prefix to run from a shortcut's directory instead of root.
Only navigation shortcuts (those with paths) can be used.

On Windows, raw commands run as an executable with each argument preserved.
Use 'camp run powershell.exe -Command <expression>' for a PowerShell expression.
Outside Windows, raw commands retain the existing shell-expression behavior.
Project just-dispatch passes recipe arguments directly to just.

```
camp run [project | @shortcut] [command | recipe] [args...] [flags]
```

### Examples

```
  # Project just dispatch (first arg matches a project name):
  camp run camp              # Show just recipes for camp project
  camp run camp test all     # Run 'just test all' in projects/camp/
  camp run festival build    # Run 'just build' in projects/festival/

  # Raw command from camp root (first arg is not a project):
  camp run just --list       # Show just recipes from root
  camp run git status        # Run git status from camp root
  camp run ls -la            # List camp root contents

  # Shortcut-based execution:
  camp run @p ls             # List projects/ directory
  camp run @f make test      # Run make from festivals/
```

### Options

```
  -h, --help   help for run
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp settings

Manage camp configuration

### Synopsis

Interactive menu for managing camp configuration.

Global settings live in ~/.obey/campaign/config.json and apply to every
camp. Local settings live in .campaign/settings/local.json and apply
only to the current camp; a local theme override wins over the global
theme while you are inside that camp.

For non-interactive access, use 'camp settings get' and
'camp settings set'. See docs/campaign-settings-files.md in the camp
repository for the file layout.

```
camp settings [flags]
```

### Examples

```
  camp settings                              # Interactive settings menu
  camp settings get                          # Print all settings
  camp settings set global.theme dark        # Set the global theme
  camp settings set local.theme_override light
```

### Options

```
  -h, --help   help for settings
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp settings catalog

List camp documents

### Synopsis

List documents under the selected camp's .campaign directory.

Prints the settings-documents/v1alpha1 catalog, including known schemas that
are absent. Nothing is created or rewritten.

```
camp settings catalog [flags]
```

### Examples

```
  camp settings catalog
  camp settings catalog --json
  camp settings catalog --campaign my-camp --json
```

### Options

```
  -c, --campaign string   Target camp by exact registered name or ID (independent of cwd)
  -h, --help              help for catalog
      --json              emit a structured JSON result
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp settings commit-writer

Set up or change automatic commit messages for this camp

```
camp settings commit-writer [flags]
```

### Options

```
  -h, --help   help for commit-writer
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp settings document

Read and edit camp documents

### Synopsis

Read, validate, and edit documents under the selected camp's .campaign directory.

Paths are relative to .campaign. Known catalog IDs are accepted wherever a path is.
Reads and validation do not create or rewrite files. Mutations require
--expected-revision and return the persisted snapshot.

### Options

```
  -h, --help   help for document
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp settings document action

Run an owner action on a camp document

### Synopsis

Run one supported owner action. The JSON body is read from stdin.

--stdin and a non-empty --expected-revision are required. The response is the
persisted snapshot with applied:true. Unsupported actions are errors.

```
camp settings document action <path> <action> [flags]
```

### Examples

```
  camp settings document action settings/pins.json pin --expected-revision absent --stdin
  camp settings document action settings/pins.json unpin --expected-revision sha256:abc --stdin --json
  camp settings document action settings/workitems.json workitem-priority --campaign my-camp --expected-revision absent --stdin --json
```

### Options

```
  -c, --campaign string            Target camp by exact registered name or ID (independent of cwd)
      --expected-revision string   Revision the edit must match (absent or sha256:<hex>)
  -h, --help                       help for action
      --json                       emit a structured JSON result
      --stdin                      read the request body from stdin
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp settings document create

Create a camp document from stdin

### Synopsis

Create one absent document from the raw UTF-8 bytes on stdin.

--stdin and --expected-revision absent are required. An existing path is refused.
The response is the persisted snapshot.

```
camp settings document create <path> [flags]
```

### Examples

```
  camp settings document create notes/readme.md --expected-revision absent --stdin
  camp settings document create notes/readme.md --expected-revision absent --stdin --json
  camp settings document create notes/readme.md --campaign my-camp --expected-revision absent --stdin --json
```

### Options

```
  -c, --campaign string            Target camp by exact registered name or ID (independent of cwd)
      --expected-revision string   Revision the edit must match (absent or sha256:<hex>)
  -h, --help                       help for create
      --json                       emit a structured JSON result
      --stdin                      read the request body from stdin
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp settings document delete

Delete a camp document

### Synopsis

Delete one document inside .campaign.

A non-empty --expected-revision is required. The response is an absent snapshot
for the original path.

```
camp settings document delete <path> [flags]
```

### Examples

```
  camp settings document delete notes/done.md --expected-revision sha256:abc
  camp settings document delete notes/done.md --expected-revision sha256:abc --json
  camp settings document delete notes/done.md --campaign my-camp --expected-revision sha256:abc --json
```

### Options

```
  -c, --campaign string            Target camp by exact registered name or ID (independent of cwd)
      --expected-revision string   Revision the edit must match (absent or sha256:<hex>)
  -h, --help                       help for delete
      --json                       emit a structured JSON result
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp settings document get

Print one camp document

### Synopsis

Print one document under the selected camp's .campaign directory.

<path> is a relative path or a known catalog ID. Missing files stay absent.
Nothing is created or rewritten.

```
camp settings document get <path> [flags]
```

### Examples

```
  camp settings document get campaign.yaml
  camp settings document get settings/local.json --json
  camp settings document get campaign.yaml --campaign my-camp --json
```

### Options

```
  -c, --campaign string   Target camp by exact registered name or ID (independent of cwd)
  -h, --help              help for get
      --json              emit a structured JSON result
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp settings document patch

Patch a camp document from stdin

### Synopsis

Apply a JSON patch from stdin to one document.

The body is {"changes":[{"op":"set"|"remove","path":["key"],"value":...}]}.
--stdin and a non-empty --expected-revision are required. Comments and unknown
keys are preserved. The response is the persisted snapshot.

```
camp settings document patch <path> [flags]
```

### Examples

```
  camp settings document patch settings/jumps.yaml --expected-revision sha256:abc --stdin
  camp settings document patch settings/jumps.yaml --expected-revision sha256:abc --stdin --json
  camp settings document patch settings/jumps.yaml --campaign my-camp --expected-revision sha256:abc --stdin --json
```

### Options

```
  -c, --campaign string            Target camp by exact registered name or ID (independent of cwd)
      --expected-revision string   Revision the edit must match (absent or sha256:<hex>)
  -h, --help                       help for patch
      --json                       emit a structured JSON result
      --stdin                      read the request body from stdin
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp settings document rename

Rename a camp document

### Synopsis

Rename one document to <destination> inside .campaign.

A non-empty --expected-revision is required. An existing destination is refused.
The response is the destination snapshot.

```
camp settings document rename <path> <destination> [flags]
```

### Examples

```
  camp settings document rename notes/readme.md notes/done.md --expected-revision sha256:abc
  camp settings document rename notes/readme.md notes/done.md --expected-revision sha256:abc --json
  camp settings document rename notes/readme.md notes/done.md --campaign my-camp --expected-revision sha256:abc --json
```

### Options

```
  -c, --campaign string            Target camp by exact registered name or ID (independent of cwd)
      --expected-revision string   Revision the edit must match (absent or sha256:<hex>)
  -h, --help                       help for rename
      --json                       emit a structured JSON result
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp settings document set

Replace a camp document from stdin

### Synopsis

Replace one document with the raw UTF-8 bytes from stdin.

--stdin and a non-empty --expected-revision are required. The write is refused
when the current revision differs. The response is the persisted snapshot.

```
camp settings document set <path> [flags]
```

### Examples

```
  camp settings document set settings/jumps.yaml --expected-revision sha256:abc --stdin
  camp settings document set settings/jumps.yaml --expected-revision sha256:abc --stdin --json
  camp settings document set settings/jumps.yaml --campaign my-camp --expected-revision sha256:abc --stdin --json
```

### Options

```
  -c, --campaign string            Target camp by exact registered name or ID (independent of cwd)
      --expected-revision string   Revision the edit must match (absent or sha256:<hex>)
  -h, --help                       help for set
      --json                       emit a structured JSON result
      --stdin                      read the request body from stdin
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp settings document validate

Validate camp document source from stdin

### Synopsis

Validate candidate document bytes without writing them.

<path> is a relative path or a known catalog ID. --stdin is required and reads
raw UTF-8 source. An invalid candidate is a result with valid:false.
Nothing is created or rewritten.

```
camp settings document validate <path> [flags]
```

### Examples

```
  camp settings document validate campaign.yaml --stdin
  camp settings document validate settings/local.json --stdin --json
  camp settings document validate campaign.yaml --campaign my-camp --stdin --json
```

### Options

```
  -c, --campaign string   Target camp by exact registered name or ID (independent of cwd)
  -h, --help              help for validate
      --json              emit a structured JSON result
      --stdin             read document source from stdin
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp settings get

Print camp settings

### Synopsis

Print camp settings non-interactively.

With no key, prints all settings including the effective theme. With a key,
prints just that value.

Keys:
  global.theme               Color theme in ~/.obey/campaign/config.json
  global.editor              Preferred editor
  global.campaigns_dir       Where camp create places new camps
  global.verbose             Verbose output
  global.no_color            Disable colored output
  global.commit.sync_project_refs   When true, camp p commit updates camp-root submodule pointer (default false)
  global.commit.disable_commit_tags When true, skip [campaign:…] tags on camp commits (default false; tags on)
  local.theme_override       Camp-local theme override (requires a camp)
  local.commit.sync_project_refs    Camp override for project-ref sync (true/false/inherit)
  local.commit.disable_commit_tags  Camp override to skip commit subject tags (true/false/inherit)
  local.campaign.name        Camp name in .campaign/campaign.yaml
  local.campaign.description Camp description
  local.campaign.mission     Camp mission
  local.campaign.type        Camp type (product, research, tools, personal)
  local.campaign.commit_hook Commit-message hook command
  effective.commit.*         Resolved commit prefs (get only; local overrides global)

The campaign.yaml list and tree fields (intents.tags, concepts) have no flat
key and are edited only through the interactive 'camp settings' TUI.

```
camp settings get [key] [flags]
```

### Examples

```
  camp settings get
  camp settings get global.theme
  camp settings get effective.commit.sync_project_refs
  camp settings get --json
  camp settings get local.campaign.name --campaign my-camp
```

### Options

```
  -c, --campaign string   Target camp by exact registered name or ID (independent of cwd)
  -h, --help              help for get
      --json              emit a structured JSON result
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp settings set

Set a camp setting

### Synopsis

Set a camp setting non-interactively.

Accepts the same keys as 'camp settings get'. Theme values are one of
adaptive, light, dark, or high-contrast. Boolean values accept true/false.
Setting local.theme_override to 'inherit' clears the override; local.* keys
require running inside a camp or an explicit --campaign target.

```
camp settings set <key> <value> [flags]
```

### Examples

```
  camp settings set global.theme dark
  camp settings set global.verbose true
  camp settings set local.theme_override light
  camp settings set local.theme_override inherit
  camp settings set local.theme_override dark --campaign my-camp
```

### Options

```
  -c, --campaign string   Target camp by exact registered name or ID (independent of cwd)
  -h, --help              help for set
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp setup

Create your first festival camp once

### Synopsis

Create and register a camp named festival in your configured camps directory when you have no registered camps. Existing camps are preserved. Once setup succeeds, deleting the starter does not cause it to be recreated. Failed setup can be retried with the same command.

```
camp setup [flags]
```

### Options

```
  -h, --help   help for setup
      --json   Emit the setup result as JSON
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp shell-init

Output shell initialization code

### Synopsis

Output shell initialization code for your shell config.

Add to your shell config:
  zsh:  eval "$(camp shell-init zsh)"
  bash: eval "$(camp shell-init bash)"
  fish: camp shell-init fish | source
  sh:   eval "$(camp shell-init sh)"
  PowerShell: Invoke-Expression (& camp shell-init powershell | Out-String)

Use 'sh' for dash, busybox ash, and any other Bourne-family shell that is
neither bash nor zsh, including the /bin/sh on minimal and embedded systems.
The bash script uses bash arrays and programmable completion, so it does not
parse under those shells. The sh script provides the wrapper, cgo, and the
shorthand functions; it installs no tab completion, because POSIX sh has no
completion mechanism to install into.

Every supported shell gets:
  - A camp shell function that wraps the camp binary
  - cgo function for navigation
  - csw shorthand for camp switch

The POSIX and fish integrations also provide category shortcuts and helpers
such as cr, cint, cnote, and cie. Tab completion is available in bash, zsh,
and fish. PowerShell provides local navigation through cgo, csw, and browser
go actions; remote hops require a POSIX shell wrapper.

IMPORTANT: this defines a shell function named 'camp' that wraps the camp
binary. The function intercepts 'camp switch' and 'camp go' to perform
directory changes in the current shell session.

The POSIX and fish integrations also install:
  cr     camp run (run a just recipe in a project)
  csw    camp switch (shorthand)
  cint   camp intent add (quick idea capture)
  cnote  camp intent note (add a note to an existing intent)
  cie    camp intent explore (interactive intent browser)

The cgo function enables quick navigation:
  cgo                 Interactive picker or jump to camp root
  cgo p               Jump to projects/
  cgo p api           Fuzzy find "api" in projects/
  cgo -c p ls         Run "ls" in projects/ directory (POSIX/fish)

```
camp shell-init <shell> [flags]
```

### Examples

```
  # Add to ~/.zshrc
  eval "$(camp shell-init zsh)"

  # Add to ~/.bashrc
  eval "$(camp shell-init bash)"

  # Add to ~/.config/fish/config.fish
  camp shell-init fish | source

  # Add to ~/.profile (dash, busybox ash, other POSIX shells)
  eval "$(camp shell-init sh)"

  # Add to $PROFILE (Windows PowerShell 5.1 or PowerShell 7)
  Invoke-Expression (& camp shell-init powershell | Out-String)
```

### Options

```
  -h, --help   help for shell-init
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp shortcuts

List all available shortcuts

### Synopsis

List all navigation and command shortcuts from .campaign/settings/jumps.yaml.

Navigation shortcuts (path-based):
  These shortcuts jump to directories within the camp.
  Usage: camp go <shortcut>

Command shortcuts (command-based):
  These shortcuts execute commands from specified directories.
  Usage: camp run <shortcut> [args...]

Default shortcuts are added when you run 'camp init'.
You can customize shortcuts by editing .campaign/settings/jumps.yaml.

```
camp shortcuts [flags]
```

### Examples

```
  camp shortcuts              # List all shortcuts
  camp go api                 # Use navigation shortcut
  camp run build              # Use command shortcut
```

### Options

```
  -h, --help   help for shortcuts
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp shortcuts add

Add a shortcut (camp-level or project sub-shortcut)

### Synopsis

Add a shortcut for quick navigation.

Camp-level shortcut (2 args):
  Adds a navigation shortcut to .campaign/settings/jumps.yaml.
  Usage: camp shortcuts add <name> <path>

Project sub-shortcut (3 args):
  Adds a sub-directory shortcut within a project.
  Usage: camp shortcuts add <project> <name> <path>

With no arguments, launches an interactive TUI for entering
shortcut details.

```
camp shortcuts add <name> <path> | <project> <name> <path> [flags]
```

### Examples

```
  camp shortcuts add                                  Interactive TUI mode
  camp shortcuts add api projects/api-service/        Camp shortcut
  camp shortcuts add api projects/api/ -d "API svc"   With description
  camp shortcuts add cfg "" -c config                 Concept-only shortcut
  camp shortcuts add camp default cmd/camp/            Project sub-shortcut
```

### Options

```
  -c, --concept string       Command group for expansion
  -d, --description string   Help text for the shortcut
  -h, --help                 help for add
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp shortcuts diff

Show differences between current and default shortcuts

### Synopsis

Compare your camp's shortcuts against the current defaults.

Shows:
  + Missing    defaults not in your config (available to add)
  - Stale      auto-generated shortcuts no longer in defaults
  ~ Modified   shortcuts where path or concept differs from default
  = Up to date shortcuts matching defaults (count only)
  * Custom     user-defined shortcuts (always preserved)

Run 'camp shortcuts reset' to apply missing defaults and remove stale entries.

```
camp shortcuts diff [flags]
```

### Examples

```
  camp shortcuts diff
```

### Options

```
  -h, --help   help for diff
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp shortcuts list

List shortcuts for a specific project

### Synopsis

List all sub-shortcuts configured for a specific project.

If no project is specified, lists all camp shortcuts.

```
camp shortcuts list [project] [flags]
```

### Examples

```
  camp shortcuts list festival-methodology
  camp shortcuts list fest  # Fuzzy match
```

### Options

```
  -h, --help   help for list
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp shortcuts remove

Remove a shortcut (camp-level or project sub-shortcut)

### Synopsis

Remove a shortcut.

Camp-level shortcut (1 arg):
  Usage: camp shortcuts remove <name>

Project sub-shortcut (2 args):
  Usage: camp shortcuts remove <project> <name>

```
camp shortcuts remove <name> or <project> <name> [flags]
```

### Examples

```
  camp shortcuts remove api                           Remove camp shortcut
  camp shortcuts remove festival-methodology cli      Remove project sub-shortcut
```

### Options

```
  -h, --help   help for remove
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp shortcuts reset

Reset auto-generated shortcuts to current defaults

### Synopsis

Reset shortcuts to match current defaults while preserving user-defined shortcuts.

Default behavior:
  - Adds missing default shortcuts
  - Removes stale auto-generated shortcuts (no longer in defaults)
  - Updates modified auto-generated shortcuts to match defaults
  - Preserves all user-defined shortcuts

With --all:
  - Replaces entire shortcuts config with defaults
  - Removes all user-defined shortcuts (with confirmation)

With --dry-run:
  - Shows what would change without saving

```
camp shortcuts reset [flags]
```

### Examples

```
  camp shortcuts reset             # Reset auto shortcuts, preserve custom
  camp shortcuts reset --dry-run   # Preview changes
  camp shortcuts reset --all       # Full reset (drops custom shortcuts)
```

### Options

```
      --all       Reset all shortcuts including user-defined ones
      --dry-run   Show what would change without saving
  -h, --help      help for reset
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp skills

Manage camp skill bundles and their directory links

### Synopsis

Manage camp skill bundle projection for tool interoperability.

Skills are centralized in .campaign/skills/ and projected into tool ecosystems
(Claude, agents, Grok, etc.) as per-bundle symlinks. This keeps a single source
of truth while preserving existing provider-native skills directories.

Project worktrees under projects/worktrees/<project>/<name>/ are also supported:
'camp project worktree add' projects skills into each new worktree automatically,
and 'camp skills link --worktrees' repairs all of them. That way harnesses whose
git root is the worktree (not the camp root) still discover camp skills.
Only git checkouts are projected (directory must contain .git). A loose git root
at projects/worktrees/<name>/ is accepted; package subdirs under it are not.

Commands:
  decline  Remove a plugin skill bundle and keep it out of this camp
  link     Project per-skill symlinks into a tool-specific skills directory
  status   Show projection status and shipped bundle states
  unlink   Remove projected skill symlinks
  update   Refresh shipped skill bundles to this camp version

Examples:
  camp skills link --tool claude    Project skills into .claude/skills/
  camp skills link --tool agents    Project skills into .agents/skills/
  camp skills link --worktrees      Project into tools and every project worktree
  camp skills link --worktrees-only Project into project worktrees only
  camp skills status                Show all skill projection states
  camp skills update                Refresh outdated shipped skill bundles
  camp skills unlink --tool claude  Remove projected symlinks from .claude/skills/

```
camp skills [flags]
```

### Options

```
  -h, --help   help for skills
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp skills decline

Remove a plugin skill bundle and keep it out of this camp

### Synopsis

Remove a skill bundle a plugin offered, such as festival-app from camp-app,
together with the links camp projected for it, and record in
.campaign/skills/.shipped.yaml that this camp declined it. The record travels
with the camp, so an automatic request ('camp skills update --auto') never adds
the bundle again, on any machine. Naming it in 'camp skills update <slug>'
adds it back.

A bundle with files camp did not write is refused unless --force, which first
secures an undo: 'git checkout' when the bundle is committed and clean,
otherwise a copy under .campaign/skills/.backup/. A bundle that is, or holds, a
symlink is always refused. Bundles camp ships cannot be declined.

```
camp skills decline <slug> [flags]
```

### Examples

```
  camp skills decline festival-app          Remove the Festival app skill from this camp
  camp skills decline festival-app --force  Remove it even though it was edited
  camp skills decline festival-app --json   Machine-readable result
```

### Options

```
  -f, --force   Also remove a bundle with local changes, after securing an undo
  -h, --help    help for decline
      --json    Print one result as JSON
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp skills link

Project camp skill bundles into tool-specific skills directories

### Synopsis

Project camp skill bundles from .campaign/skills/ into tool-specific
skills directories.

This command creates one symlink per skill bundle. It does not replace entire
provider skills directories, so existing user skills remain intact.

With neither --tool nor --path, skills are projected into every registered tool.
Pass --worktrees with no --tool/--path to also project into every
projects/worktrees/<project>/<name> git checkout (so Grok/Claude sessions
opened inside a worktree still see camp skills). Use --worktrees-only to
project into worktrees without touching camp-root tool directories.

Worktree discovery only includes directories with a .git file/dir. The normal
layout is projects/worktrees/<project>/<name>/. A loose git root at
projects/worktrees/<name>/ is also accepted; nested dirs under that root are
not scanned as separate worktrees.

Examples:
  camp skills link                     Project skills into all registered tools
  camp skills link --worktrees         Project into tools and every project worktree
  camp skills link --worktrees-only    Project into every project worktree only
  camp skills link --tool claude       Project skills into .claude/skills/
  camp skills link --tool agents       Project skills into .agents/skills/
  camp skills link --path custom/dir   Project skills into custom/dir
  camp skills link --tool claude -n    Dry run: show what would happen
  camp skills link --tool claude -f    Replace conflicting symlink entries

```
camp skills link [flags]
```

### Options

```
  -n, --dry-run          Show what would happen without making changes
  -f, --force            Replace conflicting symlink entries (never files/directories)
  -h, --help             help for link
  -p, --path string      Custom destination directory
  -t, --tool string      Tool to link: claude, agents
      --worktrees        Also project into every projects/worktrees/*/* worktree
      --worktrees-only   Project only into project worktrees (skip camp tool dirs)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp skills status

Show skill bundle projection links and shipped bundle states

### Synopsis

Show projection status for camp skill bundles across tool targets, and
how each bundle camp ships compares with this camp version.

Reports whether each tool's skills directory has projected entries from
.campaign/skills/, is partially projected, missing, broken, or blocked.

Each shipped bundle is reported as current, outdated (unchanged since an older
camp wrote it), modified (changed locally), missing, unknown (differs with no
record of what camp shipped), or symlink (differs through a symlink, which camp
never replaces). The record is .campaign/skills/.shipped.yaml; for a file it
does not cover, a lone camp init or camp repair commit with no change since in
git also counts as outdated. 'camp skills update' refreshes outdated and missing bundles and
preserves modified and unknown ones unless --force is given.

Examples:
  camp skills status          Show projection states in table format
  camp skills status --json   Machine-readable JSON output

```
camp skills status [flags]
```

### Options

```
  -h, --help     help for status
      --json     Output as JSON
      --strict   Return non-zero exit code when links need attention (for CI)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp skills unlink

Remove projected skill bundle symlinks

### Synopsis

Remove managed skill bundle symlinks created by 'camp skills link'.

Only removes projected symlink entries created from .campaign/skills bundles.
It never removes non-symlink files/directories or foreign symlinks.

Examples:
  camp skills unlink --tool claude       Remove projected entries in .claude/skills/
  camp skills unlink --tool agents       Remove projected entries in .agents/skills/
  camp skills unlink --path custom/dir   Remove projected entries in custom/dir
  camp skills unlink --tool claude -n    Dry run: show what would happen

```
camp skills unlink [flags]
```

### Options

```
  -n, --dry-run       Show what would happen without making changes
  -h, --help          help for unlink
  -p, --path string   Custom destination directory to unlink
  -t, --tool string   Tool to unlink: claude, agents
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp skills update

Refresh shipped skill bundles to this camp version

### Synopsis

Refresh the skill bundles camp ships in .campaign/skills/ to the content
this camp version ships. With no slug, every shipped bundle is checked.

Each shipped file is compared with this version's content and with
.campaign/skills/.shipped.yaml, the record of what camp last wrote. Camps
created before that record existed have none, so for a file it does not cover
camp reads git history instead: a file whose only commit is camp init's or
camp repair's, unchanged since, still holds what camp wrote and is replaced
without --force. A file first committed any other way stays unknown.

  missing    written
  current    left alone
  outdated   unchanged since camp wrote it, per the record or git, so it is replaced
  modified   changed locally, so it is preserved unless --force
  unknown    differs and neither the record nor git shows what camp wrote;
             preserved unless --force
  symlink    a symlinked file or directory that differs; never replaced, even with --force

Every preserved file is reported with the command that replaces it. A file
replaced on git evidence alone is reported with the command that restores it,
'git checkout HEAD -- <file>...'. With --force, camp first secures a
one-command undo per bundle and prints it:
'git checkout HEAD -- .campaign/skills/<slug>' when the bundle is committed and
unchanged, otherwise a copy of the replaced files under .campaign/skills/.backup/.

Files camp does not ship, such as references/ or local bundles, are never touched.

A plugin can offer skill bundles too. Naming one, such as festival-app, asks
the camp-app plugin on PATH for it ('camp-app skill --json', with a 5 second
limit) and writes it the same way, recording the camp-app version that wrote
it. camp-app is asked only when a request names a bundle camp does not ship;
a refresh with no slug never asks it. A bundle written by a newer camp-app
than this machine has is left alone (ahead). 'camp skills decline <slug>'
removes a plugin bundle and keeps it out of this camp.

  --auto   an automatic request: adds or refreshes, leaves a declined bundle
           alone, cannot be combined with --force, and never fails because
           camp-app is missing or too old
  --link   then links the named bundles into .claude/skills and .agents/skills
           where those folders already hold camp's links; never creates one
  --json   prints one result, schema skills-update/v1alpha1

```
camp skills update [slug...] [flags]
```

### Examples

```
  camp skills update                          Refresh every shipped bundle
  camp skills update --dry-run                Show what would change
  camp skills update campaign-commit          Refresh one bundle
  camp skills update --force campaign-commit  Replace local changes in one bundle
  camp skills update festival-app             Add or refresh the Festival app skill from camp-app
  camp skills update festival-app --auto --link --json
                                              What the Festival app runs on camp open
```

### Options

```
      --auto      Automatic request: leave declined bundles alone; refuses --force
  -n, --dry-run   Show what would change without writing anything
  -f, --force     Also replace locally modified files, after printing an undo
  -h, --help      help for update
      --json      Print one result as JSON
      --link      Link the named bundles into tool folders that already hold camp's links
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp stage

Stage changes in the camp root

### Synopsis

Stage changes in the camp root directory without committing.

Runs the same auto-staging logic as 'camp commit' (including stale lock
file cleanup) but stops before creating a commit, so you can use a
different commit strategy (interactive 'git commit --patch', a GUI
client, signing flow, etc.).

At the camp root, submodule ref changes (projects/*) are excluded
from staging by default to prevent accidental ref conflicts across
machines. Use --include-refs to stage them explicitly.

Use --sub to stage in the submodule detected from your current directory.
Use -p/--project to stage in a specific project (e.g., -p projects/camp).

Examples:
  camp stage
  camp stage --include-refs
  camp stage --sub
  camp stage -p projects/camp

```
camp stage [flags]
```

### Options

```
  -h, --help             help for stage
      --include-refs     Include submodule ref changes when staging at camp root
      --no-drain         Do not wait for camp's queued commits first
  -p, --project string   Operate on a specific project/submodule path
      --sub              Operate on the submodule detected from current directory
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp status

Show git status of the camp

### Synopsis

Show git status of the camp root directory.

Works from anywhere within the camp - always shows the status
of the camp root repository.

Untracked files that camp commit keeps out of git as artifact content
(over-threshold files inside a declared artifact root) are summarized by
count and size. Run camp artifacts to explore files outside git.

Use --sub to show status of the submodule detected from your current directory.
Use --project/-p to show status of a specific project.
Pass git status flags after -- to forward them directly to git.

```
camp status [flags] [-- <git-flags>]
```

### Examples

```
  camp status           # Full status
  camp status -s        # Short format
  camp status --sub     # Status of current submodule
  camp status -p projects/camp  # Status of camp project
```

### Options

```
  -h, --help             help for status
      --no-drain         Do not report camp's queued commits first
  -p, --project string   Status of a specific project path
  -s, --short            Give output in short format
      --show-refs        Show camp root submodule ref changes
      --sub              Status of the submodule detected from current directory
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp status all

Show git status of all submodules

### Synopsis

Show a visual overview of git status for all submodules in the camp.

Displays a table with each submodule's name, branch, clean/dirty state,
and push status.

Examples:
  camp status all               # Show all submodule statuses
  camp status all --remote-url  # Show remote URLs instead of names
  camp status all --json        # Output as JSON

```
camp status all [flags]
```

### Options

```
  -h, --help         help for all
      --json         Output as JSON
      --no-recurse   Only list top-level submodules
      --remote-url   Show remote URLs instead of remote names
      --view         Open interactive TUI viewer
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp switch

Switch to a different camp

### Synopsis

Switch to a registered camp by name or ID.

Without arguments, opens an interactive picker to select a camp.
With an argument, looks up the camp by name or ID prefix.
Use --org or org/campaign to resolve inside one organization.

Use with the shell-init wrappers for instant navigation (recommended):
  eval "$(camp shell-init zsh)"   # or bash / sh, once per shell
  camp shell-init fish | source   # fish
  Invoke-Expression (& camp shell-init powershell | Out-String)   # PowerShell
  csw                            # Interactive picker (local + remote machines)
  csw my-camp                    # Switch by name
  csw a1b2                       # Switch by ID prefix
  csw obey/platform              # Switch by org-scoped selector
  csw archdtop:lance-arch        # Hop to a remote camp over ssh
  csw -                          # Hop back to the machine/campaign this session came from

PowerShell's cgo and csw helpers support local navigation. The remote csw
hop examples require a POSIX shell wrapper.

'camp switch -' (csw -) is the hop-back gesture: it returns to the origin
encoded in CAMP_HOP_ORIGIN by the outbound hop. It is registration-independent:
the origin need not be in this machine's machines.yaml. Like other remote
targets it refuses --print/--json. '-' is reserved and is no longer a fuzzy
camp query.

The --print flag outputs just the path for shell integration (local only):
  cd "$(camp switch --print)"
  Set-Location -LiteralPath (camp switch --print)   # PowerShell

Use camp@target to land somewhere specific in the target camp. The part
after @ resolves exactly like 'camp go' inside that camp: a navigation tab
first, then any indexed target such as a project, worktree, or festival.
  camp switch obey-campaign@p         # Switch and navigate to projects/
  camp switch obey/platform@f         # Switch inside org and navigate to festivals/
  csw mytools@keepshot                # Switch and land in projects/keepshot
  csw mytools@p@keepshot              # Same, via the tab drill form

A bare name is resolved on this machine first, then across machines in
~/.obey/machines.yaml and the machine this shell was hopped from. One match
hops there. Fleet discovery waits up to three seconds and skips unavailable
machines with a warning when a unique reachable match is found. If discovery
finds no match, failed machines are reported with diagnostic guidance.
From inside a hop, a switch to any other machine unwinds this
ssh session first and continues in the shell underneath, so hops do not nest
and a camp name behaves the same wherever you are sitting.
Remote candidates are checked against live org and lifecycle metadata. Name-only
completion caches do not select a camp. Org/status filters and the selected camp
identity are preserved through remote resolution and resumed switches.
Explicit local: or self-machine selectors only search that machine.

Use machine:campaign to name a machine explicitly. The interactive picker
also lists remote camps when machines are configured (locals open instantly;
remotes append as they load).
Bare 'command camp switch machine:…' resolves without hopping: use the csw
shell wrapper (or --shell-connect under shell-init) to hop.

Remote resolution runs the far machine's own 'camp switch' through that
account's configured login shell ($SHELL -lc) so its login-profile PATH is
picked up; when that PATH has no camp, the far side falls back to camp's usual
install locations (~/.local/bin, $GOBIN, $GOPATH/bin, ~/go/bin, Homebrew) before
giving up. If camp lives somewhere else, set CAMP_REMOTE_CAMP_PATH to its exact
path on that machine. 'camp machine diagnose' shows which binary a hop would run.

```
camp switch [camp] [flags]
```

### Examples

```
  eval "$(camp shell-init zsh)"
  Invoke-Expression (& camp shell-init powershell | Out-String)   # PowerShell
  csw                                # Interactive picker (local + remotes)
  csw obey-campaign                  # Switch by name, on this machine or another
  csw archdtop:lance-arch            # Hop to remote camp
  csw -                              # Hop back via CAMP_HOP_ORIGIN
  camp switch --org obey platform    # Switch by name within an org
  camp switch obey/platform          # Switch by scoped selector
  camp switch a1b2                   # Switch by ID prefix
  camp switch --print                # Picker, output path only (local)
  camp switch obey-campaign@p        # Switch and navigate to projects/
  csw mytools@keepshot               # Switch and land in a project
  camp switch --all old-reference    # Include inactive/reference camps
  camp switch --org obey platform --json
```

### Options

```
      --all             Include inactive and reference camps
  -h, --help            help for switch
      --json            Output selected camp and target path as JSON
      --org string      Only switch among camps in this org
      --print           Print path only (for shell integration)
      --status string   Only switch among camps with this lifecycle status
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp sync

Safely synchronize submodules

### Synopsis

Synchronize submodules with pre-flight safety checks.

The sync command performs three critical operations:

  1. PRE-FLIGHT CHECKS
     Verifies no uncommitted changes or unpushed commits that could
     be lost during synchronization.

  2. URL SYNCHRONIZATION
     Copies URLs from .gitmodules to .git/config, fixing URL mismatches
     that occur when remote URLs change.

  3. SUBMODULE UPDATE
     Preserves existing local branches, fast-forwards them safely when
     behind a recorded gitlink, and discovers children after checkout.

Orphaned gitlinks are reported without removing them from the index.
Normal output shows failed paths and original errors. JSON results include
ordered module results, nested child paths, owners, errors, and counts.
Initialized counts verified top-level checkouts; failed excludes skips.
After a partial clone, 'camp sync --dry-run' checks local work before retry.
'camp sync projects/<path>' retries one module; a final 'camp sync' checks all.
Use 'camp status --show-refs' to see root gitlink changes separately. A broken
machine-local project link is optional and can be previewed with
'camp project repair <name>'. See docs/guides/clone-sync-recovery.md.

This order is critical: sync-before-update prevents silent code deletion
when URLs change on remote repositories.

EXIT CODES:
  0  Success
  1  Runtime failure (including pre-flight, sync, or update failure)
  2  Usage error (bad flags or args)
  3  Validation-only failure (updates completed)

EXAMPLES:
  # Sync all submodules (recommended default)
  camp sync

  # Preview what would happen without making changes
  camp sync --dry-run

  # Sync a specific submodule only
  camp sync projects/camp

  # Force sync despite uncommitted changes (dangerous!)
  camp sync --force

  # Detailed output for each submodule
  camp sync --verbose

  # JSON output for scripting
  camp sync --json

  # Accelerate over a peer machine from ~/.obey/machines.yaml: for each
  # already-initialized submodule, fetch objects from that machine first
  # (LAN/tailnet), then run the normal origin-based update, then pull
  # declared artifact roots (policy=always) from the same machine.
  # Uninitialized submodules skip the peer step and init from origin.
  # Preflight, origin URLs, validation, and exit codes are unchanged; an
  # unreachable peer degrades to a warning.
  camp sync --from studio-mac

  # Peer git objects only, skip artifacts / artifacts only, skip git phases
  camp sync --from studio-mac --git-only
  camp sync --from studio-mac --artifacts-only

  # Check artifact roots against last-transfer snapshots, no transfer
  camp sync --verify-artifacts
  camp sync --verify-artifacts --from studio-mac

On Windows, peer transfer via --from is unavailable in this release. Use
'camp sync' without --from for origin-backed git. --verify-artifacts --from
still reads local snapshots and does not contact a peer.

```
camp sync [submodule...] [flags]
```

### Options

```
      --artifacts-only     With --from: pull declared artifact roots only, skip git phases
  -n, --dry-run            Show what would happen without making changes
  -f, --force              Skip safety checks (uncommitted changes warning still shown)
      --from string        Fetch objects for already-initialized submodules (and declared artifact roots) from this machine (id from ~/.obey/machines.yaml)
      --git-only           With --from: move git objects only, skip artifact roots
  -h, --help               help for sync
      --json               Output results as JSON for scripting
      --no-drain           Do not wait for camp's queued commits first
      --no-fetch           Skip fetching from remote (use local refs only)
      --no-probe-cache     Re-probe the rsync engine on both machines instead of using the cached 24h verdict
  -p, --parallel int       Maximum update workers; operations sharing a superproject are serialized to avoid Git config/index contention (default 4)
  -v, --verbose            Show detailed output for each submodule
      --verify-artifacts   Check artifact roots against last-transfer snapshots (no transfer)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp tag

Label camps with tags

### Synopsis

Label camps with tags from a single global pool.

Tags are orthogonal to orgs: any camp can carry any tag regardless of its
org, and the same tag can appear across orgs. Tags are a set per camp
(re-adding is a no-op).

Commands:
  add   Add tags to a camp
  rm    Remove tags from a camp
  list  List all tags in use with counts

```
camp tag [flags]
```

### Examples

```
  camp tag add obey-campaign paid-work q3-2026
  camp tag rm obey-campaign q3-2026
  camp tag list
```

### Options

```
  -h, --help   help for tag
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp tag add

Add tags to a camp

### Synopsis

Add one or more tags to a camp (set semantics).

Re-adding a tag the camp already carries is a no-op for that tag. Each tag
name must be lowercase letters, digits, and hyphens with no leading digit.

```
camp tag add <camp> <tag>... [flags]
```

### Examples

```
  camp tag add obey-campaign paid-work q3-2026
```

### Options

```
  -h, --help   help for add
      --json   Output as JSON
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp tag list

List all tags in use with camp counts

```
camp tag list [flags]
```

### Examples

```
  camp tag list
```

### Options

```
  -h, --help   help for list
      --json   Output as JSON
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp tag rm

Remove tags from a camp

### Synopsis

Remove one or more tags from a camp.

Removing a tag the camp does not carry is a no-op for that tag.

```
camp tag rm <camp> <tag>... [flags]
```

### Examples

```
  camp tag rm obey-campaign q3-2026
```

### Options

```
  -h, --help   help for rm
      --json   Output as JSON
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp transfer

Copy files between camps (and machines)

### Synopsis

Copy files between camps, and between this machine and a registered
fleet machine.

Transfer always copies; it never moves or deletes the source.

Local forms:
  campaign:path     another registered camp on this machine
  path              relative to the current camp root
  local:campaign:path
                    force the camp reading when camp name collides
                    with a registered machine id

Machine forms (one side only; both-remote is refused):
  machine:campaign:path
                    file on a machine registered in ~/.obey/machines.yaml

See docs/transfer.md for the full grammar, transport, and skew guidance.
On Windows, local camp-to-camp transfers work; machine endpoints are
unavailable in this release.

At least one side must reference a different camp or machine. For copies
within the same camp on this machine, use 'camp copy' instead.

```
camp transfer <src> <dest> [flags]
```

### Examples

```
  camp transfer docs/my-doc.md other-campaign:docs/my-doc.md     # local push
  camp transfer other-campaign:docs/my-doc.md docs/              # local pull
  camp transfer other:festivals/plan.md festivals/planned/       # pull into dir
  camp transfer docs/x.md archdtop:obey-campaign:docs/x.md       # push to machine
  camp transfer archdtop:obey-campaign:docs/x.md docs/x.md       # pull from machine
  camp transfer local:other:docs/x.md archdtop:camp:docs/x.md    # local: escape hatch
```

### Options

```
  -f, --force   Overwrite destination without prompting
  -h, --help    help for transfer
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp triage

Review the camp's workitems in a recorded session

### Synopsis

Review the camp's workitems in a recorded, resumable session.

A triage run freezes what the camp contains, collects evidence about each
item, records your verdicts, and applies them through camp's normal workitem
machinery. Every step is written to .campaign/triage/runs/<run-id>/, so a run
survives being interrupted and the decisions stay auditable afterwards.

Camp never calls a model. Agents read the queue and submit evidence and
proposals; you approve them; camp applies what you approved.

Session:
  start     Snapshot the camp and open a run
  status    Show where the active run stands
  abandon   Close the active run without applying it

Judgment:
  queue     List rows awaiting evidence or a proposal
  evidence  Submit a record, or print one with the known facts filled in
  propose   Propose a disposition for a row

The judgment commands are the driver seam: camp says what needs judging and
under what policy, anything you like does the judging, and camp validates what
comes back. A run leaves the judging phase only once every row holds evidence
and a proposal, or is explicitly marked judged without a record.

Examples:
  camp triage start                        Start a run over everything in scope
  camp triage start --scope type:design    Limit the run to design workitems
  camp triage status --json                Inspect the active run

  camp triage queue --json                 What still needs judging
  camp triage evidence template <id>       A record with camp's facts filled in
  camp triage evidence set <id> --file r.json
  camp triage propose <id> --disposition completed --summary "shipped in #239"

  camp triage abandon --reason "wrong scope"

```
camp triage [flags]
```

### Options

```
  -h, --help   help for triage
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp triage abandon

Close the active triage run without applying it

### Synopsis

Close the active triage run without applying it.

Nothing is deleted. The run keeps its snapshot, its evidence, and every verdict
recorded so far; only its phase changes, which frees the active slot so a new
run can start. An abandoned run is still readable, and still the record of what
was decided before it was set aside.

A reason is optional but worth giving: it is what explains the abandonment to
whoever reads the run later.

```
camp triage abandon [flags]
```

### Options

```
  -h, --help            help for abandon
      --json            Output result as a single JSON object
      --reason string   Why the run is being abandoned
      --run string      Abandon a specific run id instead of the latest
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp triage apply

Execute the approved verdicts of the active run

### Synopsis

Execute approved verdicts through camp's own workitem commands.

Apply refreshes first, every time. A verdict rests on facts that may have moved
since it was recorded, and applying over a stale one is the failure this whole
command exists to prevent. Rows the refresh did not return fresh or moved are
refused and listed; re-judge them and approve again.

Nothing here moves a directory itself. Attention changes go through the same
priority store camp workitem stage writes, and promotions run the same function
camp workitem promote runs, so a triage apply and a hand-typed command cannot
diverge.

Every action appends a receipt: what ran, how long it took, what it produced,
the commit it made, and the command that reverses it. The undo is derived from
where the workitem actually landed, not from where the plan expected it to.

A failure stops the pass. Rows after it stay pending rather than being applied
against a camp that is no longer in the state the plan was compiled for.
Re-running continues from the first row without an applied receipt, so an
interrupted apply is resumed rather than restarted.

--dry-run prints the whole plan, including rows that are blocked, and changes
nothing. It does not require freshness, so it is safe to read at any time.

```
camp triage apply [flags]
```

### Options

```
      --dry-run      Print the plan and change nothing
      --force        Apply terminal actions whose anchors could not be re-checked
  -h, --help         help for apply
      --json         Output result as a single JSON object
      --run string   Use a specific run id instead of the latest
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp triage approve

Record verdicts on proposed dispositions

### Synopsis

Record your verdict on the proposals in the active run.

This is how a decision enters. The rendered documents are output, so editing
them records nothing; approval happens here and re-rendering reflects it.

Selectors:
  camp triage approve <id> [<id>...]     name rows explicitly
  camp triage approve --lane parked      every row in a lane
  camp triage approve --batch 2          every row in a review batch

Bulk selectors deliberately do not cover terminal rows: anything that retires
a workitem into the dungeon or splits it. Approving a batch is not meaningful
consent to each irreversible action inside it, so those rows are listed and
skipped, and approving one means naming it. When you do, the confirmation
echoes the exact command apply will run.

  --amend <disposition>   approve a different disposition than proposed,
                          revalidated against the row's own vocabulary
  --reject                record a refusal; the row returns to needing a
                          proposal
  --note <text>           attach a note to the verdicts

Re-approving a verdict that already stands is reported as unchanged rather
than written twice: the stream is an argument, not a log of keystrokes.

```
camp triage approve [stable-id...] [flags]
```

### Options

```
      --amend string   Approve a different disposition than the one proposed
      --batch int      Approve every non-terminal row in a review batch
  -h, --help           help for approve
      --json           Output result as a single JSON object
      --lane string    Approve every non-terminal row in a lane
      --note string    Note recorded with the verdicts
      --reject         Record a refusal instead of an approval
      --run string     Use a specific run id instead of the latest
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp triage evidence

Submit or draft evidence for a row

### Synopsis

Submit or draft the evidence record for one row of the active run.

Evidence is advisory data, never authority. Camp validates the record against
the triage/v1alpha1 schema and stores it; what it means for the row is decided
by a proposal and then by a human approving one.

Commands:
  set        Store a record from a file, or mark a row decided without one
  template   Print a record with the facts camp already knows filled in

```
camp triage evidence [flags]
```

### Options

```
  -h, --help   help for evidence
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp triage evidence set

Store an evidence record for a row

### Synopsis

Store the evidence record for one row.

The record is validated against the triage/v1alpha1 schema before anything is
written. A rejection lists every violated field with its allowed values, so one
submission produces one complete list of what to fix rather than a sequence of
one-at-a-time failures.

Storing is idempotent by content: resubmitting an identical record changes
nothing, so a driver that retries a batch does not churn the run.

--no-evidence records that the row was judged without a gathered record. That
is a real answer, not a missing one: it satisfies the same requirement a full
record does, while stating honestly that no reading was done.

```
camp triage evidence set <stable-id> [flags]
```

### Options

```
      --file string   Path to the evidence record JSON ('-' for stdin)
  -h, --help          help for set
      --json          Output result as a single JSON object
      --no-evidence   Record that the row was judged without a gathered record
      --run string    Use a specific run id instead of the latest
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp triage evidence template

Print an evidence record with the known facts filled in

### Synopsis

Print an evidence record for one row with everything camp can establish
already filled in, and the judgment fields left empty.

The split is deliberate. Anchors and signals are facts camp measured - the
row's stage, its age, its content hash, its workflow status. The empty fields
are what a person or an agent has to decide. Nothing here guesses at what was
delivered; a template that did would produce a record asserting a conclusion
nobody reached.

No pull-request anchor is ever pre-filled: camp cannot observe a PR without
asking a remote, and an anchor claiming a state nobody checked would make a
verdict look verified when it is not.

Fill it in and submit it:
  camp triage evidence template <id> > /tmp/record.json
  camp triage evidence set <id> --file /tmp/record.json

```
camp triage evidence template <stable-id> [flags]
```

### Options

```
  -h, --help         help for template
      --run string   Use a specific run id instead of the latest
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp triage init

Scaffold .campaign/triage with the profile and guide

### Synopsis

Write .campaign/triage/ if it is not there yet.

The profile ships with every key written out and commented, not as an empty
file inheriting invisible defaults: you should be able to read what triage
will do before you run it, and change it by deleting a line.

Nothing is ever overwritten. A file you have edited is reported as diverged
and left exactly as you wrote it: the profile is meant to be edited, so
divergence is information rather than a problem.

camp triage start does this for you on first use, so this command is only
needed when you want the files before starting a run.

```
camp triage init [flags]
```

### Options

```
  -h, --help   help for init
      --json   Output result as a single JSON object
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp triage priorities

Print the priorities brief for the active run

### Synopsis

Print the priorities brief: what to work on, derived from the run's verdicts.

This is the artifact that keeps working after the session ends. The run holds
the source of truth; --export writes a rendered copy to the path the profile's
outputs.priorities_export names, so the brief lives where you already look.

The export overwrites rather than versioning. Versioned copies would recreate
the stale-priorities-document problem triage exists to end; history is git's
job. When the profile leaves the export path empty, --export reports that it
did nothing rather than failing.

```
camp triage priorities [flags]
```

### Options

```
      --export       Also write a copy to the profile's outputs.priorities_export path
  -h, --help         help for priorities
      --json         Output result as a single JSON object
      --run string   Use a specific run id instead of the latest
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp triage profile

Show the resolved triage profile

### Synopsis

Print the profile a run would use, fully merged.

Resolution is: the camp's .campaign/triage/profile.yaml when it exists,
otherwise the named built-in. Keys the file omits inherit the built-in default.
A type's policy is types/<type>.yaml, else types/_default.yaml, else camp's
built-in, and a type policy that declares dispositions replaces the inherited
vocabulary rather than adding to it, so a type can genuinely restrict what it
may be decided into.

This is the same object embedded in every run manifest, which is what keeps a
verdict explainable after the profile moves on.

```
camp triage profile [flags]
```

### Options

```
  -h, --help             help for profile
      --json             Output result as a single JSON object
      --profile string   Resolve a named built-in instead of the camp's: default, sweep, or deep
      --resolved         Print the fully merged profile (the default and only mode today)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp triage propose

Propose a disposition for a row

### Synopsis

Propose what should happen to one row.

The disposition is a label from the row's type vocabulary; camp resolves it to
the action it will actually perform and records both. That indirection is what
lets a camp rename its labels without triage learning a new mutation.

A proposal is not a decision. Terminal actions - dungeon moves and splits -
always require a human to approve them, and the result says so.

One proposal is live per row, but nothing is overwritten: proposing again
retires the previous one with a superseded event and records the new one, so
the stream keeps the whole argument rather than only where it landed.

The rationale can come from a file or from --summary for a one-liner:
  camp triage propose <id> --disposition completed --summary "shipped in #239"
  camp triage propose <id> --disposition consolidate --file rationale.json

```
camp triage propose <stable-id> [flags]
```

### Options

```
      --confidence string    Confidence in the proposal when using --summary: high, medium, or low (default "medium")
      --disposition string   Disposition label from the row's type vocabulary
      --file string          Path to the rationale JSON ('-' for stdin)
  -h, --help                 help for propose
      --json                 Output result as a single JSON object
      --run string           Use a specific run id instead of the latest
      --summary string       One-line rationale, instead of --file
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp triage queue

List rows awaiting judgment

### Synopsis

List the rows of the active run that are still awaiting judgment.

This is the dispatch surface for whatever drives the evidence phase. Each row
carries its batch, its type policy (how much evidence to gather, which model
class to read it with), and the schema version of the record to produce. An
orchestrating agent reads the queue, fans out however it likes, and submits
results with camp triage evidence set and camp triage propose.

Camp never calls a model. The routing block is advisory: camp passes it
through verbatim and does not enforce it.

Roles:
  evidence     the row has no evidence record yet
  synthesis    evidence exists, but no proposal does

Rows that already hold a proposal are not queued: what they need next is a
human approving them, not more judgment. Carried rows are not queued either -
their verdicts came forward precisely so nobody re-reads them.

```
camp triage queue [flags]
```

### Options

```
  -h, --help          help for queue
      --json          Output result as a single JSON object
      --role string   Only rows awaiting this role: evidence or synthesis
      --run string    Use a specific run id instead of the latest
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp triage refresh

Re-check the active run against the world

### Synopsis

Re-check every row against a fresh discovery pass and its evidence anchors.

Verdicts expire. A row judged an hour ago rested on facts (a file's contents, a
workitem's stage, a festival's status), and refresh is what notices when one of
them moved. Each row comes back in one of five classes:

  fresh    identity resolves and every anchor still matches; the verdict stands
  moved    the item is at a new path or stage; the row is re-keyed and the
           verdict stands, because identity survives moves
  changed  an anchor observes a different value; the verdict goes stale and the
           row returns to the judgment queue
  gone     the item is no longer discoverable outside dungeons; the verdict goes
           stale and the row is flagged: someone likely finished it elsewhere
  new      discovered but absent from the snapshot; appended and queued

Every row prints the reason for its class, naming the anchor or the location
that decided it.

Anchors that need the network are recorded unchecked rather than assumed
current, and the summary counts them separately: not knowing is reported as not
knowing.

Refresh only records. It retires verdicts, re-keys rows, and appends new ones;
it never moves a workitem. That is camp triage apply, which refuses any row this
command did not return fresh or moved.

```
camp triage refresh [flags]
```

### Options

```
  -h, --help         help for refresh
      --json         Output result as a single JSON object
      --run string   Use a specific run id instead of the latest
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp triage review

Render the review documents for the active run

### Synopsis

Render TRIAGE_REVIEW.md and PRIORITIES.md for the active run.

Both documents are output, not input. Verdicts are recorded with
camp triage approve; re-rendering replaces the files, so an edit made in them
is lost rather than honored. Each carries that statement at the top.

Every row in the run appears exactly once across the review's lanes, including
rows nobody has proposed anything for. A document that quietly omitted them
could be approved without the operator ever seeing what it left out.

Rendering is pure: the same run data always produces the same bytes, so
re-rendering an unchanged run is a no-op diff.

On a terminal this opens the lane-first review flow after rendering: lanes
first, then rows, with terminal actions confirming individually. Use
--render-only to render without opening it. Off a terminal the flow never
opens, so scripts and CI get the documents and nothing that waits for input.

```
camp triage review [flags]
```

### Options

```
  -h, --help          help for review
      --json          Output result as a single JSON object
      --render-only   Render the documents without opening the interactive review flow
      --run string    Use a specific run id instead of the latest
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp triage start

Snapshot the camp and open a triage run

### Synopsis

Snapshot the camp's workitems and open a triage run.

The snapshot is frozen: the run records what the camp contained when it
started, along with the resolved profile it will be judged under, so a verdict
stays explainable even after the camp and the profile move on.

Scope expressions use the same filters as camp workitem, one per --scope flag:

  --scope type:design            only design workitems
  --scope tag:launch             only items tagged launch
  --scope path:workflow/design   only items under a path (glob)

Available keys: type, category, status, stage, attention-stage, group, tag,
project, query, path.

Refuses (exit 2) when a run is already in progress; close it with
camp triage abandon first.

```
camp triage start [flags]
```

### Options

```
      --full                Re-review every row instead of carrying unchanged verdicts forward
  -h, --help                help for start
      --identity string     Override the profile's identity policy: repair (adopt and report) or strict (refuse and list)
      --json                Output result as a single JSON object
      --no-workflow-doc     Skip the companion WORKFLOW.md scaffold
      --profile string      Use a named built-in profile instead of the camp's: default, sweep, or deep
      --scope stringArray   Limit the run with a key:value filter (repeat for more)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp triage status

Show where the active triage run stands

### Synopsis

Show where the active triage run stands.

Status reports the session, not the camp. It reads the run's own recorded
data and never walks the filesystem, so it is instant and keeps meaning even
after the camp moves underneath the run. Comparing a run against the
current state of the camp is what camp triage refresh does.

When the last refresh is older than the camp's runs.stale_after_days
threshold, or workitems have changed since, it also prints the same one-line
notice high-traffic commands share (from the cached verdict, not a discovery
walk).

Exits 0 when there is no run: a camp that has not triaged yet is a state,
not an error.

```
camp triage status [flags]
```

### Options

```
  -h, --help         help for status
      --json         Output result as a single JSON object
      --run string   Inspect a specific run id instead of the latest
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp triage verify

Prove the camp matches the approved decisions

### Synopsis

Check every applied row against a fresh discovery pass.

Apply without proof is just hope. Verify re-walks the camp and compares
what it finds against what each receipt says happened: a parked workitem should
carry that stage, a retired one should no longer be discoverable outside the
dungeon, a split's successors should all exist.

It reads receipts, not the plan. The plan is what was intended; the receipts
are what actually ran, and only the second one can be checked against reality.

An unexplained mismatch exits 1. That is the whole signal: the camp is not
in the state the approved decisions said it would be. A mismatch someone has
already accounted for carries an explanation and does not fail the run.

A clean verification moves the run to verified and writes verification.json
with a rendered VERIFICATION.md beside it.

```
camp triage verify [flags]
```

### Options

```
  -h, --help         help for verify
      --json         Output result as a single JSON object
      --run string   Use a specific run id instead of the latest
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp unbundle

Unbundle a .festival archive into a directory

### Synopsis

Extract a Festival Bundle into a live work-unit directory. Does not execute festivals or rituals.

```
camp unbundle [flags]
```

### Options

```
  -d, --dest string          destination directory (required)
      --force                allow non-empty destination
  -h, --help                 help for unbundle
      --json                 emit info.json as JSON on stdout
      --no-received-record   do not write .bundles/received
      --no-verify            skip bundle.id content-hash verification
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp unpin

Remove a saved pin

### Synopsis

Remove a saved pin by name.

Without arguments, detects and unpins the current directory.

```
camp unpin [name] [flags]
```

### Options

```
  -h, --help   help for unpin
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp unregister

Remove a camp from the registry

### Synopsis

Remove a camp from the global registry.

This does NOT delete any files - it only removes the camp from
tracking in the global registry. Use this when:
  - A camp directory was deleted manually
  - A camp was moved to a different location
  - You no longer want to track a camp

The camp files remain untouched on disk.

You can specify the camp by name or ID (or ID prefix).

Examples:
  camp unregister old-project            # Remove by name
  camp unregister 550e84                 # Remove by ID prefix
  camp unregister old-project --force    # Remove without confirmation

```
camp unregister <name-or-id> [flags]
```

### Options

```
  -f, --force   Skip confirmation prompt
  -h, --help    help for unregister
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp version

Show version information

### Synopsis

Show camp version, build information, and runtime details.

When both --short and --json are provided, --json wins.

--check compares the Festival suite release this camp shipped in against the
latest stable release of github.com/Obedience-Corp/festival and names the
upgrade command. It reuses a result less than a day old from
~/.obey/update-check/suite.json, the cache camp and fest share; otherwise it
asks GitHub. A camp built outside a suite release has nothing to compare and
says so. --check takes precedence over --short.

Human commands at a terminal print a two-line notice on stderr, at most once
per new suite release, when this camp is behind it. Set
FESTIVAL_NO_UPDATE_CHECK=1 to turn off that notice and the GitHub request
behind it; version --check still checks.

Examples:
  camp version                  Show full version info
  camp version --short          Show only version number
  camp version --json           Output as JSON
  camp version --check          Check for a newer Festival suite release
  camp version --check --json   Output the suite check as JSON

```
camp version [flags]
```

### Options

```
      --check   check for a newer Festival suite release
  -h, --help    help for version
      --json    output as JSON
  -s, --short   show only version number
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workflow

Manage workflow collections

### Synopsis

Manage workflow collections.

A workflow collection is a camp directory under workflow/<type>/ with
navigation config and workitem type support.

### Options

```
  -h, --help   help for workflow
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workflow create

Create a custom workflow collection

### Synopsis

Create a custom workflow collection under workflow/<type>/.

The command creates the workflow directory, terminal dungeon directories,
.gitkeep files, and an OBEY.md guide, then registers the collection in
camp configuration through a concept and navigation shortcut. A shortcut is
required. Use --dry-run to inspect planned writes and --json for
machine-readable planning or apply results.

```
camp workflow create <type> [flags]
```

### Options

```
      --category string   workflow category for filtering (default plan; must exist under workflows.categories in campaign.yaml)
      --dry-run           report planned writes without modifying the filesystem
  -h, --help              help for create
      --json              emit a structured JSON result
      --replace           replace an existing shortcut or concept with the same name
      --shortcut string   navigation shortcut for this workflow
      --title string      human-readable workflow title
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workflow doctor

Report workflow surface inconsistencies

### Synopsis

Report inconsistencies between workflow directories and camp configuration.

The command reads campaign.yaml, .campaign/settings/jumps.yaml, workflow/
directories, and the navigation cache to find missing concepts, stale
shortcuts, duplicate shortcut keys, and cache drift. Use --json for
machine-readable findings and stable finding codes.

```
camp workflow doctor [flags]
```

### Options

```
  -h, --help   help for doctor
      --json   emit a structured JSON result
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workflow list

List user-created workflow collections

### Synopsis

List user-created workflow collections registered in the camp.

The command reads camp configuration and workflow/ directories, then shows
each collection's shortcut, item count, and latest workitem update. Built-in
workflow types are omitted so the output focuses on custom collections. Use
--json for machine-readable workflow inventory output.

```
camp workflow list [flags]
```

### Options

```
  -h, --help   help for list
      --json   emit a structured JSON result
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workflow shortcut

Manage navigation shortcuts for workflow collections

### Synopsis

Manage navigation shortcuts for custom workflow collections.

Workflow shortcuts are stored in camp configuration and point to
workflow/<type>/ directories. Use subcommands to attach or repair shortcut
entries after creating or moving workflow collections.

### Options

```
  -h, --help   help for shortcut
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workflow shortcut add

Attach a navigation shortcut to an existing workflow

### Synopsis

Attach a navigation shortcut to an existing workflow collection.

The command updates .campaign/settings/jumps.yaml so cgo and camp navigation
can jump to workflow/<type>/ by key. The workflow type must already exist. Use
--replace to overwrite a conflicting shortcut and --json for machine-readable
result details.

```
camp workflow shortcut add <type> <key> [flags]
```

### Options

```
  -h, --help      help for add
      --json      emit a structured JSON result
      --replace   replace an existing shortcut with the same name
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workflow show

Show a workflow collection's config and recent workitems

### Synopsis

Show configuration and recent workitems for a workflow collection.

The command reads camp configuration plus the workflow/<type>/ directory,
then prints the collection path, shortcut state, concept state, and recent
.workitem-backed items. Use --json for machine-readable collection details and
recent workitem data.

```
camp workflow show <type> [flags]
```

### Options

```
  -h, --help   help for show
      --json   emit a structured JSON result
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workflow sync

Repair auto-fixable doctor findings

### Synopsis

Repair auto-fixable workflow findings reported by workflow doctor.

The command plans changes to campaign.yaml, .campaign/settings/jumps.yaml, and
the navigation cache for stale shortcuts, missing concepts, duplicate shortcut
keys, and cache drift. By default it reports the planned actions only; pass
--apply to write changes. Use --json for machine-readable plans and applied
actions.

```
camp workflow sync [flags]
```

### Options

```
      --apply   perform writes (default: report only)
  -h, --help    help for sync
      --json    emit a structured JSON result
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workitem

View active camp work items

### Synopsis

View active camp work items.

Launches an interactive dashboard on a TTY. Non-interactive callers must pass
--json, --list, or --print.

Examples:
  camp workitem                       # interactive dashboard
  camp workitem --json --type design  # JSON, filtered by type
  camp workitem --list                # compact grouped list
  camp workitem --print               # print a path for shell integration

```
camp workitem [flags]
```

### Options

```
      --attention-stage stringArray   Filter by attention stage
      --category stringArray          Filter by workflow category
      --group stringArray             Filter by workitem group
      --group-by string               Group sections (default "attention_stage")
  -h, --help                          help for workitem
      --json                          Output as JSON
      --limit int                     Maximum items to return
      --list                          Output a compact grouped list
      --no-tokens                     Skip token count annotation
      --print                         Print path only
      --query string                  Filter by search query
      --show-parked                   Include parked workitems
      --stage stringArray             Filter by lifecycle stage
      --status stringArray            Deprecated: use --stage and/or --attention-stage
      --token-model string            Tokenizer model for token counts (default "gpt-4o")
      --type stringArray              Filter by workflow type
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workitem adopt

Adopt an existing directory or file as a workitem

### Synopsis

Attach workitem metadata to an existing camp directory or markdown file.

With a directory argument, writes a .workitem marker (the directory must exist
and must not already contain a .workitem). With --file <path.md>, stamps a
kind: workitem frontmatter block onto an existing markdown file without ever
rewriting its body: it prepends a block when the file has none, merges camp's
keys into a foreign block (refusing an ambiguous foreign tags: key without
--force), and updates tags/projects when the file is already a workitem. In all
cases it sets the selected type, title, generated or supplied id, optional quest
link, optional tags, and optional related projects.

```
camp workitem adopt [dir] [flags]
```

### Options

```
      --file string           stamp kind: workitem frontmatter onto a markdown file instead of adopting a directory
      --force                 with --file, take ownership of an existing foreign tags: key (union conforming values, drop and report non-conforming ones)
  -h, --help                  help for adopt
      --id string             override the generated id
      --project stringArray   add a related project path (repeatable, e.g. projects/camp)
      --quest string          capture quest_id from this quest (defaults to CAMP_QUEST env var if set)
      --tag stringArray       add a tag (repeatable, normalized to lowercase kebab-case)
      --title string          human-readable title
      --type string           workitem type (feature, bug, chore, or custom) (default "feature")
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workitem commit

Commit changes scoped to a workitem

### Synopsis

Stage and commit changes belonging to a resolved workitem.

The staging plan is computed from the resolver context (cwd-aware, with
explicit positional <selector> or --project overrides) and printed to stderr
before the commit runs. The plan never silently widens to "git add ." at the
camp root.

See docs/workitem-commit-reference.md for the staging matrix and flag
precedence.

```
camp workitem commit [selector] [flags]
```

### Options

```
      --dry-run                     print the staging plan and exit without committing
      --exclude stringArray         path to remove from the staging plan (repeatable)
      --festival string             festival id for the festival resolver tier
  -h, --help                        help for commit
      --include stringArray         additional path to stage (repeatable; relative to repo root)
      --include-submodule-pointer   include dirty project submodule pointers in the plan
      --json                        emit the staging plan and commit result as JSON on stdout
  -m, --message stringArray         commit message (repeatable; multiple -m are joined git-style into subject + body; required unless --dry-run)
      --project string              force project-repo context by name (skips resolver)
      --staged                      commit whatever is already in the git index
      --workitem string             explicit workitem selector (overrides cwd-based resolution)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workitem commits

List commits referencing a workitem

### Synopsis

List commits referencing this workitem, newest first.

When the camp event ledger already holds the workitem's commit evidence,
the answer comes from a single merged ledger read (fast path). Otherwise it
falls back to scanning the camp root and every linked
project/repo/worktree/festival repo for commits whose camp tag references
the workitem's ref (pre-ledger history).

Use --json for structured output; the "source" field reports which path
answered ("ledger" or "scan"). Repos that are not git checkouts or that fail
their git log invocation are reported under "errors" in JSON mode; table mode
warns on stderr when repo queries fail.

```
camp workitem commits [selector] [flags]
```

### Options

```
  -h, --help              help for commits
      --json              emit JSON instead of the default table
      --limit int         maximum commits to return (default 100)
      --offset int        number of commits to skip (after sorting)
      --ref string        query by workitem ref directly (e.g. WI-abc123); skips resolver
      --source string     where to read commits from: auto (ledger when present, else scan), ledger, or scan (default "auto")
      --workitem string   alias for the positional <selector>
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workitem completion

Set completed-run review behavior for a workitem

### Synopsis

Set how completed standalone workflow runs affect one workitem.

review restores the default and clears any one-run acknowledgement.
acknowledge keeps the workitem active and suppresses only its latest completed
run. recurring keeps the workitem active and suppresses every completed-run
review until review is restored. Persistent decisions live in the versioned
.workitem marker and apply to both camp fresh and camp workitem sweep.

```
camp workitem completion <selector> <review|acknowledge|recurring> [flags]
```

### Options

```
  -h, --help   help for completion
      --json   emit a structured JSON result
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workitem convert

Move a workitem to another workflow type

### Synopsis

Convert the workitem matched by <selector> from its current workflow
type root to --type, keeping the same basename. Identity is preserved: the
stable id, ref, and title do not change. The directory (or file) moves from
workflow/<old-type>/<name> to workflow/<new-type>/<name>, and the marker
(or file frontmatter) type field is updated to match.

References are repaired in the same commit as the move, using the same
rewrites as camp workitem rename:
  - relative markdown links pointing at the workitem are rewritten
  - the workitem link registry (links.yaml) key and any scope paths under the
    moved directory are updated
  - manual priority and attention-stage entries are re-keyed on disk

Festivals and intents are managed by their own tooling and cannot be converted
here. Workitems already in a dungeon cannot be converted; restore them first.
This is not a rename: the basename stays put. Use camp workitem rename to
change the name without changing type.

```
camp workitem convert <selector> [flags]
```

### Examples

```
  camp workitem convert camp-triage --type design
  camp workitem convert WI-36e2a6 --type design --json
  camp workitem convert explore-notes --type design --dry-run
```

### Options

```
      --dry-run       Print the planned conversion, change nothing
  -h, --help          help for convert
      --json          Output result as a single JSON object
      --no-commit     Skip the auto-commit
      --type string   Destination workflow type
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workitem create

Create workitem tracking metadata

### Synopsis

Create tracking metadata for a new workitem (directory + .workitem marker).

Without --type, the type comes from where the workitem is created. Run from
anywhere under workflow/<type>/, including inside another workitem, and the
new item gets that type and is created at workflow/<type>/<slug>/, a sibling
of the items already there. --dir workflow/<type>[/...] and
--file workflow/<type>/<name>.md infer the type the same way. Everywhere else
the type defaults to feature. An explicit --type always wins.

This command does NOT create the substantive work scaffold (no design docs,
explore notes, or festival structure). It only:

  1. Creates workflow/<type>/<slug>/ (or --dir/<slug>/)
  2. Writes a .workitem marker (id, type, title, ref, optional quest, optional
     tags, optional related projects)

Agents and humans must still add real content afterward. For explore/design
types, the recommended structured-workflow scaffold is:

  cd workflow/<type>/<slug> && fest create workflow <slug>

For other types (feature, bug, chore, …), no festival scaffold is implied;
populate camp-governed content under the new directory as needed.

Use "camp workitem adopt" to attach a marker to an existing directory.
Use --json for machine-readable identity. next.command is set only for
explore/design (recommended scaffold); otherwise it is empty/omitted.

```
camp workitem create <slug> [flags]
```

### Options

```
      --dir string            parent dir override (default: workflow/<type>)
      --file string           create a new markdown file with kind: workitem frontmatter instead of a directory workitem (relative paths are from the current directory)
  -h, --help                  help for create
      --id string             override the generated id
      --json                  emit a structured JSON result
      --project stringArray   add a related project path (repeatable, e.g. projects/camp)
      --quest string          capture quest_id from this quest (defaults to CAMP_QUEST env var if set)
      --tag stringArray       add a tag (repeatable, normalized to lowercase kebab-case)
      --title string          human-readable title
      --type string           workitem type (feature, bug, chore, or custom); when omitted, inferred from a workflow/<type>/ cwd, --dir, or --file (default "feature")
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workitem demote

Move a rail resident back to its type root

### Synopsis

Take the workitem identified by [id], by cwd, or by the current pointer off the
festival rail and back to its original workflow type root.

A resident in festivals/ready or festivals/active returns to
workflow/<type>/<slug>, where the type comes from its own .workitem marker. Every
reference is repaired in the same commit, exactly as the rail move does.

This is the escape hatch from the rail, not backward motion along it. It is
rejected from a dungeon, because restoring a shelved workitem is not a demote,
and from a workitem already at its type root.

```
camp workitem demote [id] [flags]
```

### Options

```
      --dry-run     Print the planned move, change nothing
  -h, --help        help for demote
      --json        Output result as a single JSON object
      --no-commit   Skip the auto-commit
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workitem doctor

Report link-registry health issues

### Synopsis

Report health issues in the camp workitem link registry.

The command reads .campaign/workitems/links.yaml, scans .workitem metadata on
disk, and checks current-workitem and priority stores for stale or inconsistent
references. Use --fix to apply auto-repairs for supported findings, including
rewriting projects: entries whose path git recorded as a project rename. Use
--json for machine-readable findings and stable finding codes.

```
camp workitem doctor [flags]
```

### Options

```
      --fix       auto-repair findings tagged auto_fixable
  -h, --help      help for doctor
      --json      emit a structured JSON result
      --verbose   show finding codes, targets, and per-link removal commands
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workitem group

Set or clear the group

```
camp workitem group <selector> <group|clear> [flags]
```

### Options

```
  -h, --help   help for group
      --json   emit a structured JSON result
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workitem id

Print the identifier of a workitem

### Synopsis

Print the durable single-segment identifier of a workitem.

With no argument, the workitem is detected from the current context using the
same tiered resolution as `camp workitem resolve` (explicit selector, cwd
ancestor, linked scope, festival, current-workitem pointer). With an argument,
the workitem is resolved through the shared selector family: workitem ref,
stable id, key, camp-relative path, directory slug, festival id, or intent
frontmatter id. A filesystem path (absolute or relative to the current directory)
is accepted and translated to the camp-relative form the selector expects.

Stdout is the bare durable id for shell scripting: stable .workitem id when
present, otherwise a source-declared id (festival fest.yaml id or intent
frontmatter id), otherwise the path-derived key. It is the id sibling of
`camp workitem --print`, which prints a path. Use --key for the
path-derived key instead, or --json for a structured object (id_kind is
stable / festival / intent / key).

Examples:
  camp workitem id                       # id of the workitem for the cwd
  camp workitem id design-x-2026-05-24   # echoes back the stable id
  camp workitem id ./workflow/design/x   # resolves a filesystem path
  camp workitem id --key                 # print the <type>:<path> key form
  camp workitem id --json SC0001         # structured object for a festival

```
camp workitem id [selector-or-path] [flags]
```

### Options

```
  -h, --help   help for id
      --json   emit a structured JSON result
      --key    print the path-derived key instead of the stable id
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workitem link

Create a workitem link

### Synopsis

Attach a workitem to a project, festival, worktree, or camp path.

Links are stored in .campaign/workitems/links.yaml and connect a .workitem
identity to an explicit scope for planning, execution, and lookup. Pass a
workitem selector plus a path, or use --project, --festival, --worktree, or
--cwd to derive the scope. Use --json for machine-readable link output.

A primary worktree link is how design/explore workitems under workflow/ get
into camp p commit tags: when you commit from that worktree, the resolver
matches the link and stamps WI-<ref> on the subject.

Note: role:related links to a project scope are no longer accepted; a workitem's
related projects live in its own projects: field. Use "camp workitem
create/adopt --project <path>" (or edit the .workitem/frontmatter) instead of
"--role related --project".

Examples:
  camp workitem link WI-2a7950 --worktree fest/fest-list-watch
  camp workitem link workflow/design/fest-list-watch --worktree projects/worktrees/fest/fest-list-watch
  camp workitem link WI-2a7950 projects/worktrees/fest/fest-list-watch
  # Or at create time:
  camp project worktree add fest-list-watch --project fest --workitem WI-2a7950

```
camp workitem link <selector> [path] [flags]
```

### Options

```
      --allow-missing     allow the workitem and scope target to not exist (migrations)
      --cwd               use current working directory as the scope
      --festival string   festival id or relative path under festivals/
  -h, --help              help for link
      --json              emit a structured JSON result
      --project string    project name (matches projects/<name>)
      --replace           replace an existing primary link on the same scope
      --role string       primary | related | blocked_by | supersedes (default "primary")
      --worktree string   worktree path under projects/worktrees/ (project/name or full projects/worktrees/project/name)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workitem links

List workitem links

### Synopsis

List workitem links recorded in the camp link registry.

The command reads .campaign/workitems/links.yaml and prints every link, or only
links for the supplied workitem selector. Use this to audit which projects,
festivals, worktrees, or paths are attached to a workitem. Use --json for
machine-readable link lists.

```
camp workitem links [selector] [flags]
```

### Options

```
  -h, --help   help for links
      --json   emit a structured JSON result
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workitem list

List or browse filtered workitems

### Synopsis

List camp workitems with the same filters used by the dashboard.

In a terminal, this opens the TUI with visible, editable prefilters. When
stdout is not a terminal, it prints a compact grouped list. Use --json for the
stable machine-readable contract in either environment.

The optional positional filter resolves as a workflow type, displayed status,
or configured category. Ambiguous values must use an explicit flag.

Examples:
  camp workitem list intent
  camp workitem list active
  camp workitem list --category research --query auth
  camp workitem list --tag public-launch --tag schema
  camp workitem list festival --stage ready --json
  camp workitem list --attention-stage active --json

```
camp workitem list [type|status|category] [flags]
```

### Options

```
      --attention-stage stringArray   Filter by attention stage (repeat for OR)
      --category stringArray          Filter by workflow category (repeat for OR)
      --group stringArray             Filter by workitem group (repeat for OR)
      --group-by string               Group output sections by attention_stage, group, type, or category
  -h, --help                          help for list
      --json                          Output as JSON
      --limit int                     Maximum number of items to return (non-interactive / --json only)
      --no-tokens                     Skip token count annotation
      --project stringArray           Filter by related project (repeat for OR)
      --query string                  Search query to filter items
      --show-parked                   Include parked attention-stage workitems
      --stage stringArray             Filter by lifecycle stage (repeat for OR)
      --status stringArray            Deprecated: use --stage and/or --attention-stage
      --tag stringArray               Filter by tag (repeat; item must have ALL given tags)
      --token-model string            Tokenizer model for token counts (default "gpt-4o")
      --type stringArray              Filter by workflow type (repeat for OR)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workitem priority

Set or clear the manual priority

### Synopsis

Set or clear the manual priority of a workitem.

The selector accepts a stable .workitem id, the workitem key (<type>:<path>),
a relative path, or a directory slug. Priority is one of high, medium, low, or clear (clear removes any manual
priority). Assignments persist in .campaign/settings/workitems.json, the same
store the interactive dashboard writes.

Examples:
  camp workitem priority festival:festivals/active/demo high
  camp workitem priority demo clear
  camp workitem priority demo high --json

```
camp workitem priority <selector> <high|medium|low|clear> [flags]
```

### Options

```
  -h, --help   help for priority
      --json   emit a structured JSON result
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workitem promote

Promote a workitem: festival, doc, rail, dungeon

### Synopsis

Promote the workitem identified by [id], by cwd, or by the current pointer.

TARGETS:
  festival    Create a festival from the workitem and shelve the source
  doc         Copy the workitem doc into docs/ and shelve the source
  ready       Move the workitem onto the festival rail at festivals/ready
  active      Move the workitem onto the festival rail at festivals/active
  completed   Move the workitem to its local dungeon/completed
  archived    Move the workitem to its local dungeon/archived
  someday     Move the workitem to its local dungeon/someday

The rail is forward-only: root -> ready -> active. A workitem already on a
stage cannot move backward, and moving one out of a dungeon is a restore
rather than a promote. To leave the rail entirely, use 'camp workitem demote',
which returns the workitem to its original workflow type root.

A workitem on the rail keeps its original type: a design item promoted to
active is still a design item, now living at festivals/active/<slug>, and
'camp wi --type design' still finds it.

```
camp workitem promote [id] --target <target> [flags]
```

### Options

```
      --dest string     Destination path under docs/ for the doc target (must stay within docs/)
      --dry-run         Print the planned action, change nothing
      --force           Skip readiness checks (e.g. empty doc)
      --goal string     Festival goal override (default: first paragraph of the workitem doc)
  -h, --help            help for promote
      --json            Output result as a single JSON object
      --keep            On festival/doc, do not move the source workitem to the dungeon
      --no-commit       Skip the auto-commit
      --target string   Promotion target: festival, doc, ready, active, completed, archived, someday
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workitem rename

Rename a workitem and repair references

### Synopsis

Rename the workitem matched by <selector> so its directory (or file)
basename becomes <new-name>. Identity is preserved: the stable id, ref, title,
type, and lifecycle status do not change; only the path basename moves.

References are repaired in the same commit as the move:
  - relative markdown links pointing at the workitem are rewritten
  - the workitem link registry (links.yaml) key and any scope paths under the
    renamed directory are updated
  - manual priority and attention-stage entries are re-keyed on disk
  - the current-workitem pointer is updated when it referenced the old path key

Festivals and intents are managed by their own tooling and cannot be renamed
here. For file workitems, pass the full new filename; the original extension is
kept when omitted.

```
camp workitem rename <selector> <new-name> [flags]
```

### Options

```
      --dry-run     Print the planned rename, change nothing
  -h, --help        help for rename
      --json        Output result as a single JSON object
      --no-commit   Skip the auto-commit
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workitem repair

Repair a workflow directory into a workitem

### Synopsis

Repair a workflow directory so it carries a valid current-schema .workitem marker.

The directory is never moved or renamed and document contents are never touched.
When no marker exists one is created; when a legacy or incomplete marker exists
its schema version, kind, id, type, ref, and title are brought up to the current
shape. The workflow type is inferred from the path segment after workflow/, the
title from the first markdown H1 (else the humanized directory name), and id/ref
from the same rules as create and adopt. Repair is idempotent: a directory that
is already valid reports no changes. Use --dry-run to preview and --json for a
machine-readable result.

```
camp workitem repair <path> [flags]
```

### Options

```
      --dry-run       report what would change without writing
  -h, --help          help for repair
      --json          emit a structured JSON result
      --type string   override the workflow type inferred from the path
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workitem resolve

Print the workitem for the current context

### Synopsis

Resolve the active workitem from the current camp context.

Resolution checks explicit selectors, cwd, festival context, linked scopes,
and the current-workitem file without mutating any files. Use --explain to show
the tier-by-tier trace used to choose the result. Use --json for
machine-readable resolution details and trace data.

```
camp workitem resolve [flags]
```

### Options

```
      --explain           print the tier-by-tier resolution trace
      --festival string   festival id for the festival tier
  -h, --help              help for resolve
      --json              emit a structured JSON result
      --workitem string   explicit workitem selector (overrides cwd-based detection)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workitem split

Split a workitem into successors with lineage

### Synopsis

Split an umbrella workitem into the focused successors that replace it.

A workitem that accumulated three years of scope is not one decision, and
retiring it whole loses the parts still live. Split names the successors,
creates or adopts them, and records the lineage in both directions so the trail
is readable from either end.

  --into <name>[:<type>]    create a successor under the type root
  --adopt <path>[:<type>]   declare an existing workitem or directory as one

Type defaults to the parent's. At least one successor is required.

No content is moved. Deciding which part of a parent's scope belongs in which
successor is judgment, and a tool that guessed would produce successors nobody
trusts. Each created successor gets a README seeded with the back-link and an
empty scope section for the author to fill.

Lineage is stamped into the markers, not links.yaml: that registry attaches
workitems to scopes, not to each other.

Splitting arms the retirement gate. The parent then refuses terminal promotion
until every declared successor exists, which is the successors-before-archive
rule made mechanical rather than remembered.

```
camp workitem split <selector> [flags]
```

### Options

```
      --adopt stringArray   Declare an existing workitem or directory as a successor: <path>[:<type>] (repeatable)
      --dry-run             Print what the split would do, change nothing
  -h, --help                help for split
      --into stringArray    Create a successor: <name>[:<type>] (repeatable)
      --json                Output result as a single JSON object
      --no-commit           Skip the auto-commit
      --undo                Reverse a split: unstamp lineage, delete only untouched successors
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workitem stage

Set or clear the attention stage

```
camp workitem stage <selector> <current|next|active|parked|clear> [flags]
```

### Options

```
  -h, --help   help for stage
      --json   emit a structured JSON result
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workitem sweep

Act on workitems with completed runs

### Synopsis

Act on every workitem whose workflow run has completed (tier-1
evidence-driven completion).

What a completed run entitles a workitem to depends on its type:

  bug, chore, feature, custom   The loop was the work, so the item is promoted
                                to its local dungeon/completed.
  explore, research             The loop produced findings that need a home.
  design                        Never promoted on its run alone: a design is done
                                when its run completed and the work its primary
                                links name has landed on their default branches.

Without --prompt the command promotes what it can and reports the rest, which is
what an agent or a script wants. With --prompt it asks per item on a terminal and
can also route findings into docs/, shelve, or leave the item alone; on a non-TTY
or with --json it reports instead, because nothing can answer.

Two guards apply in every mode. A directory written within the last ten minutes
is left alone (a session is probably still working in it), and without --prompt a
directory holding a link is left alone too rather than moved out from under
whoever holds it. Both are reported with their reason.

Only loop-completion evidence (workflow_run_completed) promotes automatically.
After it, the landed pass reads local git (it never fetches) for every active
workitem with primary links: when all of them have landed (tagged commits on the
default branch, a merged worktree branch, or a merge camp fresh recorded at
prune), the item is listed with its promote command, or asked about with
--prompt. Skip remembers the evidence and asks again only when newer work lands.
An item with something landed and something still open is listed as held, with
the reason. A design whose run completed with nothing landed is reported as
awaiting implementation. Only items with a primary link (camp workitem link) are
checked: tagged commits alone do not say which repositories hold an item's work,
and only tags carrying this camp's id count. Items whose workflow run is active,
or whose latest run has not completed, are skipped: their own loop says they are
still in progress. merged_workitems in fresh.yaml set to off turns the landed
pass off.
Festivals are excluded, and intents only take part in the landed pass.

Each item moves independently: a failure on one (dirty git state, a path
collision at its destination) is reported and the sweep continues to the next.
Use --dry-run to see the plan without moving anything, and --json for a
structured result. In table mode any per-item failure yields a non-zero exit,
matching camp fresh; --json reports failures in the payload (failed count and
per-item error) and stays exit 0 so the structured result is the contract.

```
camp workitem sweep [flags]
```

### Options

```
      --dry-run   Print the sweep plan, change nothing
  -h, --help      help for sweep
      --json      Output result as a single JSON object
      --prompt    Ask per workitem on a terminal instead of promoting automatically
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workitem unlink

Remove workitem links

### Synopsis

Remove workitem links from the camp link registry.

The command updates .campaign/workitems/links.yaml by link id, workitem
selector, explicit path, or scope filter. Use --all when a selector matches
multiple links and every match should be removed. Use --json for
machine-readable details about the removed links.

```
camp workitem unlink [selector] [path] [flags]
```

### Options

```
      --all               remove every link matching the selector
      --festival string   festival scope filter
  -h, --help              help for unlink
      --id string         remove the link with this lnk_ id
      --json              emit a structured JSON result
      --project string    project scope filter
      --worktree string   worktree scope filter
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workitem validate

Validate workitem directories

### Synopsis

Validate that workflow work item directories carry a correct .workitem marker.

Without an argument, every work item directory under workflow/ is scanned:
builtin doc directories (workflow/design, workflow/explore) are always work
items, custom type directories surface only when they carry a marker, and
dungeon/hidden control areas are ignored. With a path argument, only that
directory is validated.

Each problem prints the exact repair command, for example
"camp workitem repair workflow/design/foo". Use --json for stable finding
codes. The command exits non-zero when any error-severity finding is present.

```
camp workitem validate [path] [flags]
```

### Options

```
  -h, --help   help for validate
      --json   emit a structured JSON result
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```
---

## camp workitem worktree

Create a project worktree from a workitem

### Synopsis

Create a git worktree for a workitem and primary-link it, so commits in
that worktree carry the workitem's WI-* tag.

This is the workitem-first counterpart to 'camp project worktree add': instead
of naming a worktree and optionally tagging a workitem, you name a workitem and
the worktree name, branch, and link are derived from it.

Project resolution:
  The target project is taken from the workitem's linked project (see
  'camp workitem link --project'). When the workitem has no project link, or
  is linked to more than one, pass --project explicitly.

Re-entry:
  If the workitem already has a primary worktree link, the existing path is
  printed and no new worktree is created.

Examples:
  # Festival workitem already linked to a project
  camp workitem worktree WI-2a7950

  # Design/explore/intent workitem: name the project
  camp workitem worktree workflow/design/camp-settings-tui --project camp

  # Override the derived worktree name
  camp workitem worktree WI-2a7950 --name grok-list-fix

  # Print only the path (for shell integration)
  cd "$(camp workitem worktree WI-2a7950 --print)"

```
camp workitem worktree <selector> [flags]
```

### Options

```
  -h, --help                 help for worktree
      --name string          Worktree/branch name (derived from the workitem if omitted)
      --print                Print only the worktree path
  -p, --project string       Project name (inferred from the workitem's project link if omitted)
  -s, --start-point string   Base branch/commit for the new branch (default: current branch)
```

### Options inherited from parent commands

```
      --no-color   disable colored output
```