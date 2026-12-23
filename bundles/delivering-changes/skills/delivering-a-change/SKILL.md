---
name: delivering-a-change
description: "Deliver a change from request to handover, with a real check, an independent review and matching docs. Use when asked to build, add, change or fix something in the project. Not for questions, plans or reviews that change nothing."
---

# Delivering a change

Finish each step before the next. When another skill covers a step, such as test-driven development or code review, use it for that step.

A change that cannot alter behaviour or meaning, such as a typo fix, needs only steps 2, 3 and 7. For any other change, a step you leave out goes in the handover with its reason.

1. **Agree on the goal.** Say in one sentence what will be different for the user and how you will know it works. Ask only when two readings lead to different results.
2. **Build it.** Write a failing test first when behaviour changes. Make the smallest change that passes it.
3. **Check it for real.** Run the project's own checks, then use the changed thing the way its user would.
4. **Bring the docs in line.** Search the whole project for the names, options and claims that the change touched. Correct every place that is now wrong or incomplete, including the changelog.
5. **Get an independent review.** Start a fresh agent that did not write the change. Give it the goal and the whole diff, docs included, and ask it to run things but edit nothing. Do not tell it your opinion of the result. When you cannot start one, write "not independently reviewed" in the handover.
6. **Fix what it found.** Reproduce each finding, fix the real ones, and run step 3 again. When a fix changes the approach, repeat step 5.
7. **Hand over.** Say what changed, what you ran and what it showed, what is still open, and one or two commands the user can run to see it work. Leave merging, releasing, deploying and deleting to the user unless they asked for it.
8. **Clean up after a merge.** Only when you merged a pull request, or the user tells you one merged:
   - Confirm its branch is gone on the remote: `git ls-remote --heads origin <branch>` prints nothing. If the branch is still there, the repository keeps merged branches. Tell the user the one command that turns deletion on: `gh api -X PATCH repos/<owner>/<repo> -F delete_branch_on_merge=true`.
   - Delete a branch only when its tip is the head commit of a merged pull request. Compare `git rev-parse <branch>` with `headRefOid` from `gh pr list --state merged --head <branch> --json headRefOid`. Never delete the base branch of an open pull request; check `gh pr list --state open --json baseRefName`.
   - Before you prune, run `git remote prune --dry-run origin` and look at your other local branches. A branch with no merged pull request can be the last copy of unfinished work. Show those to the user and keep them.
   - Then remove your own worktree and local branch with `git worktree remove <path>` and `git branch -D <branch>`, and run `git fetch --prune`.
