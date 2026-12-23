"""One place for what an agent builds along the way: worktrees, clones, binaries, logs.

Each task gets a folder in <project>/.agent-tmp, which Git ignores. Outside a Git project the
folder is under /tmp. Nothing is deleted without --yes. A task is kept when it holds Git work
that this tool cannot find anywhere else, or a settings file that the project does not have.
Other files are deleted without a warning.
"""
import argparse
import functools
import hashlib
import os
import re
import shutil
import signal
import stat
import subprocess
import sys
import time
from pathlib import Path

HOME = ".agent-tmp"
MARK = "# Made by the scratch-space skill. Tasks in here can be deleted."
TASK_MARK = ".scratch-task"
TASK = re.compile(r"[A-Za-z0-9][A-Za-z0-9._-]*")
SETTINGS = re.compile(r"(^|/)(\.env[^/]*|[^/]*\.(local\.[^/]+|pem|key|tfvars|tfstate))$")
DEPENDENCIES = {"node_modules", "site-packages", "vendor", "target", ".venv", "venv"}
ENV = {k: v for k, v in os.environ.items() if k not in ("GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_COMMON_DIR")}
ENV.update(GIT_OPTIONAL_LOCKS="0", GIT_TERMINAL_PROMPT="0")
ENV.setdefault("GIT_SSH_COMMAND", "ssh -o BatchMode=yes -o ConnectTimeout=5")


def fail(message):
    sys.exit(f"error: {message}")


def run_git(at, *args, stdin="", timeout=60, download=False):
    env = ENV if download else {**ENV, "GIT_NO_LAZY_FETCH": "1"}  # looking at a partial clone must not download the rest
    with subprocess.Popen(["git", "-C", str(at), *args], stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                          text=True, errors="surrogateescape", env=env, start_new_session=True) as process:
        try:
            out, err = process.communicate(stdin, timeout)
        except BaseException as error:
            os.killpg(process.pid, signal.SIGKILL)  # with the helpers that Git started
            if not isinstance(error, subprocess.TimeoutExpired):
                raise
            out, err = "", "Git took too long"
    return subprocess.CompletedProcess(args, process.returncode, out, err)


def git(at, *args, stdin=""):
    """Git's answer, or None when it fails."""
    done = run_git(at, *args, stdin=stdin)
    return done.stdout.strip() if done.returncode == 0 else None


def git_folder(at, kind="--git-common-dir"):
    found = git(at, "rev-parse", "--path-format=absolute", kind)
    return Path(found).resolve() if found else None


# Where things go


def project(at):
    """The main checkout that `at` belongs to, or None outside Git."""
    common = git_folder(at)
    if common and common.name == ".git":
        return common.parent
    top = git(at, "rev-parse", "--show-toplevel")
    return Path(top) if top else None


def home(at):
    at = Path(at).resolve()
    inside = next((p for p in (at, *at.parents) if ours(p)), None)
    if inside:
        return inside
    root = project(at)
    if root:
        return root / HOME
    private = Path(os.environ.get("SCRATCH_TMP", "/tmp")) / f"agent-tmp-{os.getuid()}"
    return private / f"{at.name or 'root'}-{hashlib.sha256(str(at).encode()).hexdigest()[:8]}"


def ours(base):
    mark = base / ".gitignore"
    return not base.is_symlink() and mark.is_file() and mark.read_text(encoding="utf-8", errors="replace").startswith(MARK)


def is_task(folder):
    return folder.is_dir() and not folder.is_symlink() and (folder / TASK_MARK).is_file()


def make_task(base, name):
    """The folder for a task, and whether it is new."""
    if not TASK.fullmatch(name):
        fail(f"a task name has letters, digits, dots and hyphens: {name!r}")
    if base.is_symlink() or base.exists() and not ours(base) and any(base.iterdir()):
        fail(f"{base} was not made by this tool")
    if base.name != HOME:
        base.parent.mkdir(mode=0o700, exist_ok=True)
        info = base.parent.lstat()
        if not stat.S_ISDIR(info.st_mode) or info.st_uid != os.getuid() or info.st_mode & 0o077:
            fail(f"{base.parent} is not a private folder of yours")
    base.mkdir(exist_ok=True)
    if not ours(base):
        (base / ".gitignore").write_text(f"{MARK}\n*\n", encoding="utf-8")
    folder = base / name
    try:
        folder.mkdir()
    except FileExistsError:
        if not is_task(folder):
            fail(f"{folder} was not made by this tool; use another task name")
        print(f"note: task {name} already exists; if it is not yours, use another name", file=sys.stderr)
        return folder, False
    (folder / TASK_MARK).touch()
    return folder, True


def bases(under):
    """This project's folder, or every one below `under`."""
    if not under:
        return [home(Path.cwd())]
    found = []
    for path, folders, _ in os.walk(Path(under).expanduser().resolve()):
        if ours(Path(path)):
            found.append(Path(path))
            folders[:] = []
        folders[:] = [f for f in folders if f == HOME or not f.startswith(".") and f not in DEPENDENCIES]
    return sorted(found)


# What is in a task, and whether it exists anywhere else


def is_settings(name):
    return SETTINGS.search(name) and not (DEPENDENCIES | {".claude"}) & set(name.split("/"))


class Contents:
    """One walk over a folder: size, newest change, checkouts, and the places where Git keeps commits."""

    def __init__(self, folder):
        self.size, self.newest, self.checkouts, self.stores, self.settings, self.unreadable = 0, folder.lstat().st_mtime, [], [], [], []
        for path, folders, files in os.walk(folder, onerror=lambda e: self.unreadable.append(e.filename)):
            if ".git" in folders or ".git" in files:
                self.checkouts.append(Path(path))
            elif not any(c in Path(path).parents for c in self.checkouts):
                self.settings += [Path(path, f) for f in files if is_settings(os.path.relpath(os.path.join(path, f), folder))]
            if "HEAD" in files and "objects" in folders and "refs" in folders:
                self.stores.append(Path(path))
            for name in folders + files:
                try:
                    info = os.lstat(os.path.join(path, name))
                except OSError:
                    continue
                self.size += info.st_blocks * 512
                self.newest = max(self.newest, info.st_mtime)


def linked(checkout):
    return git_folder(checkout, "--git-dir") != git_folder(checkout)


def only_copy(mine, theirs):
    return not mine.is_symlink() and not (theirs.is_file() and theirs.read_bytes() == mine.read_bytes())


def checkout_holds(checkout, root):
    """Why the files of this checkout are not safe to delete, or None. `root` is the project that the task belongs to."""
    top = git(checkout, "rev-parse", "--show-toplevel")
    status = git(checkout, "status", "--porcelain", "--untracked-files=all", "--ignore-submodules=none")
    if top is None or status is None or Path(top).resolve() != checkout.resolve():
        return "Git cannot read it (if the project moved, run git worktree repair)"
    if [line for line in status.splitlines() if line != f"?? {TASK_MARK}"]:
        return "uncommitted changes"
    if any((git_folder(checkout, "--git-dir") / name).exists() for name in ("rebase-merge", "rebase-apply")):
        return "an unfinished rebase"
    skipped = (e[2:] for e in (git(checkout, "ls-files", "-v", "-z") or "").split("\0") if e and (e[0] == "S" or e[0].islower()))
    if any((checkout / name).exists() for name in skipped):
        return "files that Git was told to skip"
    for name in (git(checkout, "ls-files", "-z", "--others", "--ignored", "--exclude-standard") or "").split("\0"):
        if is_settings(name) and only_copy(checkout / name, root / name):
            return f"the only copy of {name}"
    if linked(checkout):
        if (git_folder(checkout, "--git-dir") / "locked").exists():
            return "locked"
        if not git(checkout, "for-each-ref", "--count=1", "--contains", "HEAD", "refs/heads", "refs/remotes", "refs/tags"):
            return "commits that are on no branch"
    return None


@functools.lru_cache(None)
def ask(url, store):
    """The commits a remote says it has, or None when it does not answer. Each address is asked once."""
    done = run_git(store, "ls-remote", "-q", url, timeout=10)
    return {line.split()[0] for line in done.stdout.splitlines()} if done.returncode == 0 else None


def store_holds(store, folder):
    """Why the commits in this repository are not safe to delete, or None."""
    for line in (git(store, "worktree", "list", "--porcelain") or "").splitlines():
        path = Path(line[9:]) if line.startswith("worktree ") else None
        if path and path.exists() and folder.resolve() not in path.resolve().parents:
            if (path / ".git").is_file() and git_folder(path) == store.resolve():
                return f"the worktree {path} needs it"
    left = git(store, "rev-list", "-1", "--all", "--not", "--remotes")
    if left == "":
        return None
    remotes = (git(store, "remote") or "").split()
    if not remotes:
        return "a repository with commits and no remote"
    # Ask the remotes what they have. A clone at a release tag has no remote branch that shows it.
    answers = {r: ask(git(store, "remote", "get-url", r), store) for r in remotes}
    known = {commit for answer in answers.values() for commit in answer or ()}
    left = git(store, "rev-list", "-1", "--ignore-missing", "--all", "--not", "--remotes", "--stdin", stdin="".join(f"^{k}\n" for k in known))
    silent = [r for r, answer in answers.items() if answer is None]
    return None if left == "" else "commits or stashes that are not pushed" + (f" (could not reach {', '.join(silent)})" if silent else "")


def held(folder, contents):
    """Everything that would be lost with this task. When in doubt it is listed."""
    root = folder.parent.parent
    why = [f"cannot read {path}" for path in contents.unreadable]
    why += [f"the only copy of {p}" for p in contents.settings if only_copy(p, root / p.relative_to(folder))]
    stores = list(contents.stores)
    for checkout in contents.checkouts:
        reason = checkout_holds(checkout, root)
        why += [f"{reason} in {checkout}"] if reason else []
        if git_folder(checkout) and linked(checkout):  # its submodules are kept in the project's own .git
            stores += Contents(git_folder(checkout, "--git-dir")).stores
    for store in stores:
        reason = store_holds(store, folder)
        why += [f"{reason} in {store}"] if reason else []
    return why


def delete(folder, contents, force):
    """Delete a task. Returns why not, or None."""
    for path, folders, _ in os.walk(folder):  # Go's module cache is read-only
        for name in folders:
            if not os.path.islink(os.path.join(path, name)):
                os.chmod(os.path.join(path, name), 0o700)
    for checkout in contents.checkouts:
        owner = git_folder(checkout)
        if not checkout.exists() or not owner or not linked(checkout) or folder.resolve() in owner.parents:
            continue
        submodules = (git_folder(checkout, "--git-dir") / "modules").exists()
        options = ["--force", "--force"] if force else ["--force"] if submodules else []
        done = run_git(owner, "worktree", "remove", *options, str(checkout), timeout=None)
        if done.returncode:
            return done.stderr.strip()
    shutil.rmtree(folder)
    return None


# Commands


def human(size):
    for unit in ("B", "KB", "MB", "GB"):
        if size < 1000 or unit == "GB":
            return f"{size:.0f} {unit}" if unit == "B" else f"{size:.1f} {unit}"
        size /= 1024


def days(newest):
    return max(0, int((time.time() - newest) / 86400))


def cmd_new(a):
    print(make_task(home(Path.cwd()), a.task)[0])


def cmd_worktree(a):
    root = project(Path.cwd())
    if not root:
        fail("a worktree needs a Git project")
    branch = a.branch or a.task
    has = lambda ref: git(root, "rev-parse", "--verify", "--quiet", ref)
    local, remote = has(f"refs/heads/{branch}"), has(f"refs/remotes/origin/{branch}")
    if local and a.start:
        fail(f"branch {branch} already exists, so --from has no effect; leave it out or name another branch")
    folder, new = make_task(home(Path.cwd()), a.task)
    tree = str(folder / "tree")
    if local:
        extra = [tree, branch]
    elif remote and not a.start:
        extra = ["--track", "-b", branch, tree, f"origin/{branch}"]
    else:
        extra = ["-b", branch, tree, a.start or git(Path.cwd(), "rev-parse", "HEAD") or "HEAD"]
    done = run_git(root, "worktree", "add", "-q", *extra, timeout=None, download=True)
    if done.returncode:
        if new and [p.name for p in folder.iterdir()] == [TASK_MARK]:
            shutil.rmtree(folder)
        fail(done.stderr.strip())
    if local:
        print(f"note: using the existing branch {branch} at {local[:9]}", file=sys.stderr)
    print(tree)


def cmd_list(a):
    total = 0
    for base in bases(a.under):
        rows = sorted(p for p in base.iterdir() if p.is_dir()) if ours(base) else []
        print(f"{base}{'' if rows else '  (empty)'}")
        for folder in rows:
            if not is_task(folder):
                print(f"  {folder.name:28}not made by this tool, left alone")
                continue
            contents = Contents(folder)
            total += contents.size
            print(f"  {folder.name:28}{human(contents.size):>10}  {days(contents.newest)} days  {'; '.join(held(folder, contents)) or 'can be deleted'}")
        if base.name != HOME or not base.parent.exists():
            continue
        for block in (git(base.parent, "worktree", "list", "--porcelain") or "").split("\n\n")[1:]:
            path = Path(block.split("\n", 1)[0].partition(" ")[2])
            if base not in path.parents:
                print(f"  {path}  {f'worktree outside {HOME}' if path.exists() else 'worktree folder is missing; run: git worktree prune'}")
    print(f"total {human(total)}")


def clean_one(folder, a):
    """Delete or preview one task. Returns why it was kept, and the bytes it frees."""
    if not is_task(folder):
        return ("not made by this tool" if folder.exists() or folder.is_symlink() else "no such task"), 0
    contents = Contents(folder)
    if a.older_than is not None and days(contents.newest) < a.older_than:
        return None, 0
    try:
        work = held(folder, contents)
        why = None if a.force else "; ".join(work)
        if a.force:
            for reason in work:
                print(f"{'losing' if a.yes else 'would lose'} {reason}")
        if not why and a.yes:
            why = delete(folder, contents, a.force)
    except OSError as error:
        why = f"{error.strerror}: {error.filename}"
    if not why:
        print(f"{'deleted' if a.yes else 'would delete'} {folder}  {human(contents.size)}")
    return why, 0 if why else contents.size


def cmd_clean(a):
    if bool(a.tasks) + a.all + (a.older_than is not None) != 1:
        fail("name the tasks, or use --all or --older-than DAYS")
    if a.under and a.tasks or a.force and not a.tasks:
        fail("--under does not work with task names, and --force needs them")
    kept = freed = 0
    for base in bases(a.under):
        if base.exists() and not ours(base):
            fail(f"{base} was not made by this tool")
        if any(not TASK.fullmatch(t) for t in a.tasks):
            fail("a task name is not a path")
        found = sorted(p for p in base.iterdir() if is_task(p)) if base.exists() else []
        for folder in [base / t for t in a.tasks] or found:
            why, size = clean_one(folder, a)
            freed += size
            if why:
                kept += 1
                print(f"kept {folder}: {why}")
    print(f"{'freed' if a.yes else 'would free'} {human(freed)}" + ("" if a.yes else "; add --yes to delete"))
    sys.exit(1 if kept else 0)


def main():
    p = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    sub = p.add_subparsers(required=True, metavar="command")

    def command(name, run, text):
        c = sub.add_parser(name, help=text, description=text)
        c.set_defaults(run=run)
        return c

    c = command("new", cmd_new, "make a folder for a task and print its path")
    c.add_argument("task")
    c = command("worktree", cmd_worktree, "add a Git worktree for a task and print its path")
    c.add_argument("task")
    c.add_argument("--branch", help="a local branch, a branch on origin, or a new one; the task name by default")
    c.add_argument("--from", dest="start", help="where a new branch starts; the current commit by default")
    c = command("list", cmd_list, "show each task, its size, its age and whether it can be deleted")
    c.add_argument("--under", help="every project below this folder")
    c = command("clean", cmd_clean, "delete tasks; shows what would go unless you add --yes")
    c.add_argument("tasks", nargs="*")
    c.add_argument("--all", action="store_true")
    c.add_argument("--older-than", type=int, metavar="DAYS", help="tasks with no change for this many days")
    c.add_argument("--under", help="every project below this folder")
    c.add_argument("--force", action="store_true", help="delete the named tasks even when they hold work")
    c.add_argument("--yes", action="store_true")
    a = p.parse_args()
    signal.signal(signal.SIGTERM, lambda *_: sys.exit(143))  # so that run_git stops what it started
    try:
        a.run(a)
    except OSError as error:
        fail(f"{error.filename or 'the current folder'}: {error.strerror}")


if __name__ == "__main__":
    main()
