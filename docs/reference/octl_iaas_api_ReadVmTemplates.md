## octl iaas api ReadVmTemplates

> [WARNING] > This feature is currently under development and may not function properly.

### Synopsis

> [WARNING]

> This feature is currently under development and may not function properly.


Lists one or more virtual machine (VM) templates.

```
octl iaas api ReadVmTemplates [flags]
```

### Options

```
      --DryRun                            If true, checks whether you have the required permissions to perform the action.
      --Filters.CpuCores ints             The number of vCores.
      --Filters.CpuGenerations strings    The processor generations (for example, v4).
      --Filters.CpuPerformances strings   The performances of the VMs.
      --Filters.Descriptions strings      The descriptions of the VM templates.
      --Filters.ImageIds strings          The IDs of the OMIs.
      --Filters.KeypairNames strings      The names of the keypairs.
      --Filters.Rams ints                 The amount of RAM.
      --Filters.TagKeys strings           The keys of the tags associated with the VM templates.
      --Filters.TagValues strings         The values of the tags associated with the VM templates.
      --Filters.Tags strings              The key/value combination of the tags associated with the VM templates, in the following format: "Filters":{"Tags":["TAGKEY=TAGVALUE"]}.
      --Filters.VmTemplateIds strings     The IDs of the VM templates.
      --Filters.VmTemplateNames strings   The names of the VM templates.
  -h, --help                              help for ReadVmTemplates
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

* [octl iaas api](octl_iaas_api.md)	 - Call iaas API

