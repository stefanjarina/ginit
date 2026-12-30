## ginit config set

Set a configuration key to a value

### Synopsis

Set a configuration key to a value.

Use "default_branch <branch>" to set the branch that git init uses.
Use "protocol ssh" or "protocol https" to choose the clone URL used for origin
in every provider. Unset, it is ssh except on Windows, where it is https.
Otherwise set <key> on <provider> (token, base_url, or a provider option such as
org_name). Keys are stored in snake_case and match regardless of case,
so "OrgName", "orgname" and "org_name" name the same key.

```
ginit config set (default_branch <branch> | protocol ssh|https | <provider> <key> <value>) [flags]
```

### Examples

```
  ginit config set default_branch trunk
  ginit config set protocol https
  ginit config set github token <token>
```

### Options

```
  -h, --help   help for set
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

