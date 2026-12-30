## ginit init

Initialize repo

```
ginit init [flags]
```

### Options

```
  -f, --force         Replace an existing git repository and update an existing origin without asking
  -h, --help          help for init
      --only-push     Only push the existing local repository to its configured origin; do not create a remote repository
      --only-remote   Only create the remote repository and print its clone URL; do not touch the local directory
```

### Options inherited from parent commands

```
      --accessibility   Enable accessibility features
      --config string   config file (default is $HOME/.config/ginit/ginit.yaml)
      --no-color        Disable colored output
  -v, --verbose         Enable verbose output (full error chains)
```

### SEE ALSO

* [ginit](ginit.md)	 - Custom GIT repository initializer
* [ginit init azure](ginit_init_azure.md)	 - Initialize repo for Azure DevOps
* [ginit init bitbucket](ginit_init_bitbucket.md)	 - Initialize repo for Bitbucket
* [ginit init forgejo](ginit_init_forgejo.md)	 - Initialize repo for Forgejo
* [ginit init gitea](ginit_init_gitea.md)	 - Initialize repo for Gitea
* [ginit init github](ginit_init_github.md)	 - Initialize repo for GitHub
* [ginit init gitlab](ginit_init_gitlab.md)	 - Initialize repo for GitLab

