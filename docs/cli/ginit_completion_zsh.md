## ginit completion zsh

Generate the autocompletion script for zsh

### Synopsis

Generate the autocompletion script for the zsh shell.

If shell completion is not already enabled in your environment you will need
to enable it.  You can execute the following once:

	echo "autoload -U compinit; compinit" >> ~/.zshrc

To load completions in your current shell session:

	source <(ginit completion zsh)

To load completions for every new session, execute once:

#### Linux:

	ginit completion zsh > "${fpath[1]}/_ginit"

#### macOS:

	ginit completion zsh > $(brew --prefix)/share/zsh/site-functions/_ginit

You will need to start a new shell for this setup to take effect.


```
ginit completion zsh [flags]
```

### Options

```
  -h, --help              help for zsh
      --no-descriptions   disable completion descriptions
```

### Options inherited from parent commands

```
      --accessibility   Enable accessibility features
      --config string   config file (default is $HOME/.config/ginit/ginit.yaml)
      --no-color        Disable colored output
  -v, --verbose         Enable verbose output (full error chains)
```

### SEE ALSO

* [ginit completion](ginit_completion.md)	 - Generate the autocompletion script for the specified shell

