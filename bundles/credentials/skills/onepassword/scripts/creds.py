#!/usr/bin/env python3
"""Use credentials from one 1Password vault without showing their values.

    creds.py status                       the vault in use here
    creds.py vaults                       vault names to choose from
    creds.py use <vault> [--project]      choose the vault, for all projects or this one
    creds.py forget                       drop this repository's own choice
    creds.py items [text]                 item titles in the vault
    creds.py fields <item>                paths in an item, never values
    creds.py check [--file <f>]           every path in credentials.env exists
    creds.py run [--file <f>] [--env NAME=path]... -- <command>
    creds.py file <path> <destination> [--force]

A path is item/field or item/section/field. It has no vault, so it can only
mean the chosen one. The choice is kept in the user's config folder.
"""

import argparse
import json
import os
import re
import subprocess
import sys
from pathlib import Path

ENV_FILE = "credentials.env"
NAME = re.compile(r"[A-Za-z_][A-Za-z0-9_]*")
PART = re.compile(r"[A-Za-z0-9._ -]+")
ATTRIBUTE = re.compile(r"(attribute|attr|ssh-format)=[a-z]+")
APPROVAL_SECONDS = 120
NO_OP = "the 1Password CLI 'op' is not installed: https://www.1password.dev/cli/get-started"


class Problem(Exception):
    """Something the user or agent can act on."""


def config_path():
    base = os.environ.get("XDG_CONFIG_HOME") or Path.home() / ".config"
    return Path(base) / "onepassword-credentials" / "config.json"


def load_config():
    path = config_path()
    try:
        config = json.loads(path.read_text())
    except FileNotFoundError:
        config = {}
    except ValueError:
        raise Problem(f"{path} is not valid JSON; fix or delete it")
    if not isinstance(config, dict):
        raise Problem(f"{path} is not a creds.py config; fix or delete it")
    return {"default": config.get("default"), "projects": config.get("projects", {})}


def save_config(config):
    path = config_path()
    path.parent.mkdir(parents=True, exist_ok=True)
    temporary = path.with_suffix(".tmp")
    temporary.write_text(json.dumps(config, indent=2) + "\n")
    temporary.replace(path)


def git(*args, cwd="."):
    """Runs git in cwd and returns the result, or None outside a repository.

    Any other failure stops the script: treating it as "no repository" could
    pick the wrong vault, or save a secret where Git would commit it.
    """
    # A Git hook sets GIT_DIR and others, which would point at its repository.
    env = {k: v for k, v in os.environ.items() if not k.startswith("GIT_DIR") and k not in
           ("GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_INDEX_FILE", "GIT_PREFIX")}
    try:
        done = subprocess.run(
            ["git", *args], cwd=cwd, capture_output=True, text=True, env={**env, "LC_ALL": "C"}
        )
    except FileNotFoundError:
        here = Path(cwd).resolve()
        if any((folder / ".git").exists() for folder in (here, *here.parents)):
            raise Problem("this is a Git repository, but git is not installed")
        return None
    if done.returncode > 1:
        if "not a git repository" in done.stderr:
            return None
        raise Problem(f"git failed: {done.stderr.strip()}")
    return done


def project_key():
    """One key for a repository and all its worktrees."""
    done = git("rev-parse", "--git-common-dir")
    return str(Path(done.stdout.strip()).resolve()) if done else None


def repository_root():
    done = git("rev-parse", "--show-toplevel")
    return done.stdout.strip() if done else "."


def chosen():
    config = load_config()
    vault = config["projects"].get(project_key() or "")
    if vault:
        return vault, "this repository"
    if config["default"]:
        return config["default"], "all projects"
    raise Problem("no vault chosen. Run 'vaults', ask the user which one to use, then run 'use <vault>'")


def op_command(vault, *args):
    account = ["--account", vault["account"]] if vault.get("account") else []
    return ["op", *args, *account]


def op(vault, *args):
    """Runs op and returns its output. Callers must not print that output."""
    try:
        done = subprocess.run(
            op_command(vault, *args), capture_output=True, text=True, timeout=APPROVAL_SECONDS
        )
    except FileNotFoundError:
        raise Problem(NO_OP)
    except subprocess.TimeoutExpired:
        raise Problem("1Password did not answer; ask the user to approve the prompt, then try again")
    if done.returncode != 0:
        raise Problem(done.stderr.strip() or f"op {args[0]} failed")
    return done.stdout


def op_json(vault, *args):
    try:
        return json.loads(op(vault, *args, "--format", "json") or "[]")
    except ValueError:
        raise Problem(f"op {args[0]} {args[1]} returned something that is not JSON")


def reference(vault, path):
    if path.startswith("op://"):
        raise Problem("write item/field without op:// and the vault; the vault is the chosen one")
    names, _, query = path.partition("?")
    parts = names.split("/")
    # Paths come from files, so an error must not repeat what may be a secret.
    if len(parts) not in (2, 3) or not all(PART.fullmatch(p) for p in parts):
        raise Problem("a path must look like item/field or item/section/field; copy it from 'fields'")
    if query and not ATTRIBUTE.fullmatch(query):
        raise Problem("after '?', use attribute=otp or ssh-format=openssh")
    return f"op://{vault['id']}/{path}"


def parse_pair(text, where):
    name, _, path = text.partition("=")
    name, path = name.strip(), path.strip().strip("\"'")
    # Without a path, the "name" may be a secret that ends in "=".
    if not path.strip("=") or not NAME.fullmatch(name):
        raise Problem(f"{where}: expected NAME=item/field")
    if name == "PATH" or name.startswith("OP_"):
        raise Problem(f"{where}: {name} would change how op itself runs; use another name")
    return name, path


def read_pairs(file, required):
    path = Path(file or Path(repository_root()) / ENV_FILE)
    try:
        lines = path.read_text().splitlines()
    except FileNotFoundError:
        if required or file:
            raise Problem(f"{path} does not exist")
        return []
    pairs = []
    for number, line in enumerate(lines, 1):
        if line.strip() and not line.lstrip().startswith("#"):
            where = f"{path}:{number}"
            pairs.append((where, *parse_pair(line, where)))
    return pairs


def resolve(vault, pairs):
    out = {}
    for where, name, path in pairs:
        try:
            out[name] = reference(vault, path)
        except Problem as problem:
            raise Problem(f"{where}: {name}: {problem}")
    return out


def cmd_status(_):
    vault, scope = chosen()
    print(f"vault: {vault['name']} (for {scope})")


def cmd_vaults(args):
    for vault in sorted(op_json({"account": args.account}, "vault", "list"), key=lambda v: v["name"].lower()):
        print(f"{vault['name']}  ({vault.get('items', '?')} items)")


def cmd_use(args):
    vaults = op_json({"account": args.account}, "vault", "list")
    found = [v for v in vaults if args.vault == v["id"]] or [
        v for v in vaults if v["name"].lower() == args.vault.lower()
    ]
    if not found:
        raise Problem(f"no vault named {args.vault!r}; run 'vaults' to see the names")
    if len(found) > 1:
        raise Problem("several vaults have that name; use an ID: " + ", ".join(v["id"] for v in found))
    vault = {"id": found[0]["id"], "name": found[0]["name"], "account": args.account}
    config = load_config()
    if args.project:
        key = project_key()
        if not key:
            raise Problem("--project needs a Git repository")
        config["projects"][key] = vault
    else:
        config["default"] = vault
    save_config(config)
    print(f"saved {vault['name']} for {'this repository' if args.project else 'all projects'}")
    current, scope = chosen()
    if current["id"] != vault["id"]:
        print(f"but {scope} still uses {current['name']}: run 'forget', or 'use' with --project")


def cmd_forget(args):
    config = load_config()
    if config["projects"].pop(project_key() or "", None) is None:
        raise Problem("this repository has no choice of its own")
    save_config(config)
    return cmd_status(args)


def cmd_items(args):
    vault, _ = chosen()
    items = op_json(vault, "item", "list", "--vault", vault["id"])
    shown = [i for i in items if args.text.lower() in i["title"].lower()]
    for item in sorted(shown, key=lambda i: i["title"].lower()):
        print(f"{item['title']}  ({item.get('category', '?').lower()}, id {item['id']})")
    if not shown:
        print(f"no matching items in {vault['name']}")


def cmd_fields(args):
    vault, _ = chosen()
    if args.item.startswith("-"):
        raise Problem("name an item, not an option")
    item = op_json(vault, "item", "get", args.item, "--vault", vault["id"])
    # op refuses a title that several items share, so a title that worked is unique.
    by_title = args.item.lower() == item["title"].lower() and PART.fullmatch(item["title"])
    fields, files = item.get("fields", []), item.get("files", [])

    def section(entry):
        found = entry.get("section") or {}
        label = found.get("label")
        return label if label and PART.fullmatch(label) else found.get("id")

    def label(entry):
        return (entry.get("label") or entry.get("name") or "").lower()

    names = [(section(e), label(e)) for e in fields + files]

    def show(entry, note):
        name = entry.get("label") or entry.get("name") or ""
        unique = names.count((section(entry), label(entry))) == 1
        last = name if unique and PART.fullmatch(name) else entry["id"]
        hint = "" if last == name else f", named {name!r}"
        parts = [item["title"] if by_title else item["id"], section(entry), last]
        print(f"{'/'.join(p for p in parts if p)}  ({note}{hint})")

    for field in fields:
        state = "has a value" if field.get("value") else "empty"
        show(field, f"{field.get('type', '?').lower()}, {state}")
    for file in files:
        show(file, "file")


def cmd_check(args):
    vault, _ = chosen()
    pairs = read_pairs(args.file, required=True)
    if not pairs:
        raise Problem("the file lists no credentials")
    failed = 0
    for name, ref in resolve(vault, pairs).items():
        try:
            # Asks for the field's type, so the secret itself is not fetched.
            op(vault, "read", ref.partition("?")[0] + "?attribute=type")
            print(f"ok       {name}")
        except Problem as problem:
            failed += 1
            print(f"missing  {name}: {problem}")
    return 1 if failed else 0


def cmd_run(args):
    vault, _ = chosen()
    command = args.command[1:] if args.command[:1] == ["--"] else args.command
    if not command:
        raise Problem("put the command after --")
    pairs = read_pairs(args.file, required=False)
    pairs += [("--env", *parse_pair(text, "--env")) for text in args.env]
    if not pairs:
        raise Problem(f"no credentials named; use --env NAME=item/field or {ENV_FILE}")
    wanted = resolve(vault, pairs)
    # op run resolves every reference in the environment, whatever its vault.
    stray = [k for k, v in os.environ.items() if "op://" in v and k not in wanted]
    if stray:
        raise Problem("unset these first, they point at 1Password outside this tool: " + ", ".join(stray))
    # The program gets the secrets it asked for, not the key to the whole vault.
    argv = op_command(vault, "run") + ["--", "env", "-u", "OP_SERVICE_ACCOUNT_TOKEN", *command]
    env = {k: v for k, v in os.environ.items() if k != "OP_RUN_NO_MASKING"}
    sys.stdout.flush()
    try:
        os.execvpe("op", argv, {**env, **wanted})
    except FileNotFoundError:
        raise Problem(NO_OP)


def cmd_file(args):
    vault, _ = chosen()
    ref = reference(vault, args.path)
    destination = Path(args.destination).absolute()
    if destination.is_symlink() or destination.is_dir():
        raise Problem(f"{destination} is a link or a folder; name a plain file")
    if destination.exists() and not args.force:
        raise Problem(f"{destination} exists; use --force to replace it")
    folder = destination.parent
    while not folder.exists():
        folder = folder.parent
    inside = git("rev-parse", "--is-inside-work-tree", cwd=folder)
    if inside and inside.stdout.strip() == "true":
        if git("check-ignore", "--quiet", str(destination), cwd=folder).returncode != 0:
            raise Problem(f"Git would commit {destination}; add it to .gitignore first")
    destination.parent.mkdir(parents=True, exist_ok=True)
    op(vault, "read", "--force", "--file-mode", "0600", "--out-file", str(destination), ref)
    destination.chmod(0o600)
    print(f"saved {destination}; delete it when the task is done")


def main():
    parser = argparse.ArgumentParser(
        description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter
    )
    commands = parser.add_subparsers(dest="name", required=True)

    def add(name, function):
        sub = commands.add_parser(name)
        sub.set_defaults(function=function)
        return sub

    add("status", cmd_status)
    add("vaults", cmd_vaults).add_argument("--account")
    use = add("use", cmd_use)
    use.add_argument("vault")
    use.add_argument("--project", action="store_true")
    use.add_argument("--account")
    add("forget", cmd_forget)
    add("items", cmd_items).add_argument("text", nargs="?", default="")
    add("fields", cmd_fields).add_argument("item")
    add("check", cmd_check).add_argument("--file")
    run = add("run", cmd_run)
    run.add_argument("--file")
    run.add_argument("--env", action="append", default=[], metavar="NAME=PATH")
    run.add_argument("command", nargs=argparse.REMAINDER)
    save = add("file", cmd_file)
    save.add_argument("path")
    save.add_argument("destination")
    save.add_argument("--force", action="store_true")
    args = parser.parse_args()
    try:
        return args.function(args) or 0
    except Problem as problem:
        print(f"creds.py: {problem}", file=sys.stderr)
        return 1
    except (OSError, UnicodeDecodeError) as error:
        print(f"creds.py: {error}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main())
