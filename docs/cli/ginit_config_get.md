## ginit config get

Get value of a configuration key

### Synopsis

Get value of a configuration key.

"protocol" prints the effective clone URL protocol, including the platform
default when it is not set.

```
ginit config get (default_branch | protocol | <provider> <key>) [flags]
```

### Examples

```
  ginit config get default_branch
  ginit config get protocol
  ginit config get github base_url
```

### Options

```
  -h, --help   help for get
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

