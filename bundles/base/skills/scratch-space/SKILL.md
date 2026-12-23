---
name: scratch-space
description: "Keep everything an agent makes along the way in one hidden, git-ignored place per project, so it is easy to list and delete. Use before creating a git worktree, a clone, a test project, a compiled binary or other build output outside the project's usual folders, and when the user asks what agents left behind, wants to free disk space or wants to clean up worktrees."
---

# Scratch space

Each task gets one folder: `<project>/.agent-tmp/<task>/`. Git ignores it. Outside a Git project the folder is under `/tmp`. The tool is `scripts/scratch.py` next to this file. It needs Python 3.9 and Git 2.31 or later.

Call it by its absolute path in every command, because a worktree may not contain this skill. Below, `scratch.py` stands for `python3 <absolute path of this folder>/scripts/scratch.py`.

## Make things

```text
scratch.py new <task>                                 prints a folder for binaries, clones, logs and test projects
scratch.py worktree <task> [--branch <b>] [--from <r>]   prints the path of a Git worktree
```

- Name the task after the work, such as `fix-login`, and use that name for everything that belongs to it. When the tool notes that the task already exists and it is not yours, choose another name.
- Send output there: `go build -o <folder>/app`, `git clone <url> <folder>/repo`.
- Leave a build tool's own folders, such as `target/` and `node_modules/`, where the project puts them.
- When you start another agent, give it the folder path.
- When the user or your runtime already gives you a temporary folder or a worktree, use that. Delete what you made there before you hand over.
- Put nothing here that the user wants to keep. Everything outside a Git repository, and files that Git ignores, are deleted without a warning, except settings files such as `.env`.

## Clean up

Do this before you hand over the task, from the folder where you ran `new`:

```text
scratch.py clean <task>         shows what would go
scratch.py clean <task> --yes   deletes it
```

- Delete a task that you made without asking. For any other task, show the user the list and ask first.
- The tool keeps a task that holds uncommitted changes, commits or stashes it cannot find on a branch or a remote, or a settings file such as `.env` that the project does not have. Commit, push or copy that work, or tell the user.
- `clean <task> --force` lists everything that would be lost, and with `--yes` deletes it. Use it only for a task you made that holds nothing but test data, such as a test repository with no remote, or when the user agrees to lose the work it lists.
- Deleting a worktree keeps its branch. A new worktree with the same name starts from that branch.
- When you leave a task in place, give its path in the handover.

## See what is left

```text
scratch.py list                                      this project, and its worktrees kept elsewhere
scratch.py list --under ~/Projects                   every project below a folder
scratch.py list --under /tmp                         tasks made outside a project
scratch.py clean --older-than 14 --under ~/Projects  tasks with no change for 14 days; add --yes to delete
```

The tool deletes only tasks that it made. It reports other worktrees but does not touch them.
