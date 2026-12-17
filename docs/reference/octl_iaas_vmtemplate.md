## octl iaas vmtemplate

Manage VmTemplate resources

### Options

```
  -h, --help   help for vmtemplate
```

### Options inherited from parent commands

```
  -A, --all-profiles               Run command on all profiles
  -c, --columns string             columns to display - [+]<title>:<jq query for content>||<title>:<jq query for content>
      --config string              Path of profile file (by default, ~/.osc/config.json)
      --dry-run                    Display the request payload that would be sent to the API without sending it
      --elapsed                    add elapsed time column when using --watch (default true)
      --filter strings             comma separated list of filters for results - name:value,name:value, alias for jq filter 'select(.name | tostring | test("value"))'
      --interval duration          interval between two watch/waitfor iterations (default 5s)
      --jq string                  jq filter
      --max-pages int              maximum number of pages a command can fetch (default 20)
      --no-upgrade                 do not check for new versions
  -O, --out-file string            redirect output to file
  -o, --output string              output format (json, yaml, table, csv, text, none)
      --payload string             JSON content for query body
      --profile strings            Profile(s) to use in profile file (by default, "default")
      --raw                        raw output (disables max-pages), default for api commands
  -s, --silent                     Hides all information messages
      --single                     convert single entry lists to a single object
      --style string               style to use for syntax-highlighting (doom-one, github, monokai, nord, paraiso, solarized) (default "github")
      --template string            JSON template file for query body
  -v, --verbose                    Verbose output
      --waitfor string             repeatedly call the API until the specified jq expression returns 1/true or a non empty result
      --waitfor-timeout duration   maximum duration of a wait (default 10m0s)
      --watch                      repeatedly call the API and display changes
  -y, --yes                        answer yes to all prompts
```

### SEE ALSO

* [octl iaas](octl_iaas.md)	 - OUTSCALE IaaS management
* [octl iaas vmtemplate create](octl_iaas_vmtemplate_create.md)	 - > [WARNING] > This feature is currently under development and may not function properly.
* [octl iaas vmtemplate delete](octl_iaas_vmtemplate_delete.md)	 - > [WARNING] > This feature is currently under development and may not function properly.
* [octl iaas vmtemplate describe](octl_iaas_vmtemplate_describe.md)	 - > [WARNING] > This feature is currently under development and may not function properly.
* [octl iaas vmtemplate list](octl_iaas_vmtemplate_list.md)	 - > [WARNING] > This feature is currently under development and may not function properly.
* [octl iaas vmtemplate update](octl_iaas_vmtemplate_update.md)	 - > [WARNING] > This feature is currently under development and may not function properly.

