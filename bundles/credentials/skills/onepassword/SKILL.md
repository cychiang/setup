---
name: onepassword
description: "Get credentials from the 1Password vault the user chose, through the op CLI, without showing their values. Use when a command or script needs a password, API token, key file or other secret, when a login fails because a credential is missing, when the user wants to choose or change the vault, or when a secret sits in a plain file such as .env."
---

# Credentials from 1Password

Handle every secret **blind**: you know its name and pass it on, and only the program that needs it sees the value.

Do all of it with `scripts/creds.py` next to this file. It needs Python 3.9 and the 1Password CLI, `op`. Below, `creds.py` stands for `python3 <absolute path of this folder>/scripts/creds.py`. Plain `op item get` and `op read` print values, so use the script in their place.

## 1. Choose the vault

Run `creds.py status`. When it names a vault, go to step 2.

When no vault is chosen, or the user wants another one:

1. Run `creds.py vaults` to list the vault names.
2. Ask the user which vault holds the credentials for this work. Suggest a vault made only for this, so that personal logins stay out of reach. Wait for the answer, even when one name looks obvious.
3. Save the answer with `creds.py use "<vault>"`. It becomes the default for every project on this computer. Add `--project` when the user wants it for this repository only; `creds.py forget` drops that choice.

The choice is saved in the user's own config folder, not in the repository. This step is done when `creds.py status` names the vault that the user picked.

If `op` is missing or cannot connect, show the user what to do: install the CLI, then in the 1Password app turn on **Settings > Developer > Integrate with 1Password CLI**. 1Password may ask the user to approve access, so say that a prompt is coming. When the user has several 1Password accounts, add `--account <sign-in address>` to `vaults` and `use`.

## 2. Find the credential

```text
creds.py items [text]     item titles in the vault
creds.py fields <item>    a path for each field and file, and whether it has a value
```

A path is `item/field` or `item/section/field`. Copy it from the output of `fields`, and put it in quotes in a shell command.

When the credential is not there, ask the user to add it in the 1Password app. Give the vault, the item title and the field name to use. If the user pastes a secret into the chat, tell them to replace it with a new one, because the chat keeps a copy.

## 3. Use it

List what the project needs in `credentials.env` at the root of the repository. It holds paths, not secrets, so commit it. If `.gitignore` covers `*.env`, add the line `!credentials.env`. In a public repository, ask the user first, because it shows item titles.

```text
GITHUB_TOKEN=github/token
DB_PASSWORD=staging db/password
```

```text
creds.py check                                     every path in credentials.env exists
creds.py run -- ./deploy.sh                        runs with the variables from credentials.env
creds.py run --env "API_KEY=stripe/key" -- ./sync  adds a variable; no file needed
creds.py file "app store/AuthKey.p8" .secrets/AuthKey.p8    saves a key file that must be a file
```

- Let the program read the variable itself. A secret in a command argument is visible to other processes. To expand a variable in a shell, use single quotes: `creds.py run -- sh -c 'printf %s "$TOKEN" | tool login --password-stdin'`.
- Confirm that a credential works through its effect, such as a successful login. `run` hides values that the program prints. It cannot hide a changed value, such as one in base64, or a file that the program writes.
- `file` refuses a destination that Git would commit. Delete the file when the task is done.
- For a one-time code, add `?attribute=otp` to the path: `--env "CODE=github/one-time password?attribute=otp"`.

### Move secrets out of a plain file

List the names without the values: `sed 's/=.*//' .env`. Ask the user to add each secret to the vault in the 1Password app, and write the paths in `credentials.env`. When `creds.py check` passes and the program works through `run`, ask the user before you delete the plain file. If Git ever recorded that file, tell the user to replace those secrets, because the history keeps them.

## 4. Hand over

Say which vault and paths you used, and which files you saved or deleted. Name them; leave the values out.

## Limits

The script reads only the chosen vault. That guides an agent, but does not lock it out: when the user approves `op`, it can read their whole account until the approval ends. For a real limit, and for CI or work with nobody there to approve, the user creates a 1Password service account that can read only this vault, and sets `OP_SERVICE_ACCOUNT_TOKEN` where the agent runs. Run `creds.py use "<vault>"` there once, and the script works the same way. `run` keeps that token from the program it starts.
