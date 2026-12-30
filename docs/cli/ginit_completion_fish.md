## ginit completion fish

Generate the autocompletion script for fish

### Synopsis

Generate the autocompletion script for the fish shell.

To load completions in your current shell session:

	ginit completion fish | source

To load completions for every new session, execute once:

	ginit completion fish > ~/.config/fish/completions/ginit.fish

You will need to start a new shell for this setup to take effect.


```
ginit completion fish [flags]
```

### Options

```
  -h, --help              help for fish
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

