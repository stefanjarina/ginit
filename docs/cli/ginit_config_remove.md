## ginit config remove

Remove a configuration key

### Synopsis

Remove a configuration key.

Removing "protocol" restores the platform default: ssh, or https on Windows.

```
ginit config remove (protocol | <provider> <key>) [flags]
```

### Options

```
  -h, --help   help for remove
```

### Options inherited from parent commands

```
      --accessibility   Enable accessibility features
      --config string   config file (default is $HOME/.config/ginit/ginit.yaml)
      --no-color        Disable colored output
  -v, --verbose         Enable verbose output (full error chains)
```

### SEE ALSO

* [ginit config](ginit_config.md)	 - Manage configuration

