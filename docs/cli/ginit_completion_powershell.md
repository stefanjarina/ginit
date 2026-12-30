## ginit completion powershell

Generate the autocompletion script for powershell

### Synopsis

Generate the autocompletion script for powershell.

To load completions in your current shell session:

	ginit completion powershell | Out-String | Invoke-Expression

To load completions for every new session, add the output of the above command
to your powershell profile.


```
ginit completion powershell [flags]
```

### Options

```
  -h, --help              help for powershell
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

