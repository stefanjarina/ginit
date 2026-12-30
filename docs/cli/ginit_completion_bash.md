## ginit completion bash

Generate the autocompletion script for bash

### Synopsis

Generate the autocompletion script for the bash shell.

This script depends on the 'bash-completion' package.
If it is not installed already, you can install it via your OS's package manager.

To load completions in your current shell session:

	source <(ginit completion bash)

To load completions for every new session, execute once:

#### Linux:

	ginit completion bash > /etc/bash_completion.d/ginit

#### macOS:

	ginit completion bash > $(brew --prefix)/etc/bash_completion.d/ginit

You will need to start a new shell for this setup to take effect.


```
ginit completion bash
```

### Options

```
  -h, --help              help for bash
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

