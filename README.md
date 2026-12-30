# ginit

> [!WARNING]
> **A personal project, still unstable.** ginit is a tool I wrote for my own use. Commands, prompts
> and the config layout can change between releases without a migration path.
>
> **Access tokens are stored unencrypted.** The config file is readable only by your user, but the
> tokens in it are plain text. Give them the smallest scope and shortest lifetime you can.

A CLI that turns a folder into a Git repository with a remote in one command: it creates the
local repository, the `.gitignore`, the initial commit and the repository on your Git host, then
pushes.

```bash
cd my-project
ginit init github
```

It replaces the usual routine of running `git init`, copying a `.gitignore` from somewhere,
creating an empty repository in the browser and pasting its URL back into the terminal.

## Supported hosts

| Command | Host | Default `base_url` | Created under |
| :------ | :--- | :----------------- | :------------ |
| `ginit init github` | GitHub | `https://github.com` | your account or an organization |
| `ginit init gitlab` | GitLab | `https://gitlab.com` | your namespace or a group |
| `ginit init azure` | Azure DevOps | `https://dev.azure.com` | a project in your organization |
| `ginit init bitbucket` | Bitbucket | `https://api.bitbucket.org/2.0` | a project in a workspace |
| `ginit init gitea` | Gitea | `https://gitea.com` | your account or an organization |
| `ginit init forgejo` | Forgejo | `https://codeberg.org` | your account or an organization |

For a self-hosted instance, change the `base_url`, see [Configuration](#configuration).

## Requirements

- [Git](https://git-scm.com/) 2.28 or newer on `PATH`, with `user.name` and `user.email` configured
- an access token for your Git host that may create repositories

## Installation

```bash
go install github.com/stefanjarina/ginit@latest
```

## How it works

`ginit init <host>` is interactive and works on the current directory:

1. **Local repository.** Runs `git init` with your default branch and checks that a commit identity
   is configured. If the folder already has a `.git`, ginit asks before deleting it and starting
   over; that discards the existing local history.
2. **Sign in.** Asks for the access token the first time and saves it to the config file. Azure
   DevOps also needs the organization name.
3. **Questions.** Where to create the repository, its name (the folder name by default),
   description and visibility.
4. **`.gitignore`.** Keeps the existing one, or generates a new one from
   [gitignore.io](https://gitignore.io) templates and the files and folders you pick.
5. **Initial commit.** Stages everything and commits it. If files that look like secrets are
   staged, such as `.env` or `*.pem`, ginit lists them and asks first.
6. **Remote repository.** Creates it on the host and sets it as `origin`.
7. **Push.** Asks, then pushes the branch and sets its upstream.

The remote is created only after the local commit succeeds, so a local problem never leaves an
empty repository on the host. If creating the remote fails, the local commit is kept. If a later
step fails, ginit tells you which remote repository was left in place.

## Usage

```bash
# Create the local and the remote repository
ginit init github
ginit init github --force         # replace an existing .git without asking, local history is lost

# Only one half of the job
ginit init gitlab --only-remote   # create the remote and print its clone URL
ginit init gitlab --only-push     # push an existing repository to its origin

# Only write a .gitignore
ginit gitignore

# Configuration
ginit config all                  # print everything, tokens are redacted
ginit config all github           # one host
ginit config get github base_url
ginit config set github token <token>
ginit config remove github token

# Which ginit is this
ginit --version                   # ginit v0.0.2
ginit version                     # plus the Go version and platform
```

Global flags: `--config <file>`, `--no-color`, `--accessibility` (plain prompts, for example for
screen readers) and `-v/--verbose` (full error chains). Every command has `--help`; the full
reference is in [docs/cli](docs/cli/ginit.md).

### Shell completion

`ginit completion bash|zsh|fish|powershell` prints a completion script
(`ginit completion <shell> --help` says where to put it). For PowerShell, add this to your
`$PROFILE`:

```powershell
ginit completion powershell | Out-String | Invoke-Expression
```

## Configuration

Everything lives in `~/.config/ginit/ginit.yaml` on every OS (`--config <file>` points elsewhere).
The first run creates it with defaults:

```yaml
default_branch: main       # branch created by git init
protocol: ssh              # clone URL used for origin: ssh | https
secret_patterns:           # ask before committing files that match
  - .env
  - .env.*
  - "!.env.example"        # "!" excludes; the last matching pattern wins
  - "*.pem"
  # ...
providers:
  - name: github
    token: ""              # asked for on first use
    base_url: https://github.com
    options: {}
  - name: azure
    token: ""
    base_url: https://dev.azure.com
    options:
      org_name: my-org     # asked for on first use
  # ...
```

`protocol` is not written by default; without it, ginit uses `https` on Windows and `ssh`
elsewhere. `secret_patterns` can be changed only by editing the file; the rest also works with
`ginit config set`:

```bash
ginit config set default_branch trunk
ginit config set protocol https
ginit config set gitlab base_url https://gitlab.example.com
ginit config set azure org_name my-org
```

## Development

Tasks run with [Task](https://taskfile.dev):

```bash
task build    # publish/ginit(.exe)
task test     # unit tests
task vet      # go vet
task docs     # CLI reference into docs/
```

## License

[MIT](LICENSE)
