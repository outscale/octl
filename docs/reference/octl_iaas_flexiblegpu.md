## octl iaas flexiblegpu

Manage FlexibleGpu resources

### Options

```
  -h, --help   help for flexiblegpu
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
* [octl iaas flexiblegpu catalog](octl_iaas_flexiblegpu_catalog.md)	 - Lists all flexible GPUs available in the public catalog.
* [octl iaas flexiblegpu create](octl_iaas_flexiblegpu_create.md)	 - Allocates a flexible GPU (fGPU) to your OUTSCALE account.
* [octl iaas flexiblegpu delete](octl_iaas_flexiblegpu_delete.md)	 - Releases a flexible GPU (fGPU) from your OUTSCALE account.
* [octl iaas flexiblegpu describe](octl_iaas_flexiblegpu_describe.md)	 - Lists one or more flexible GPUs (fGPUs) allocated to your OUTSCALE account.
* [octl iaas flexiblegpu link](octl_iaas_flexiblegpu_link.md)	 - Attaches one of your allocated flexible GPUs (fGPUs) to one of your virtual machines (VMs).
* [octl iaas flexiblegpu list](octl_iaas_flexiblegpu_list.md)	 - Lists one or more flexible GPUs (fGPUs) allocated to your OUTSCALE account.
* [octl iaas flexiblegpu unlink](octl_iaas_flexiblegpu_unlink.md)	 - Detaches a flexible GPU (fGPU) from a virtual machine (VM).
* [octl iaas flexiblegpu update](octl_iaas_flexiblegpu_update.md)	 - Modifies a flexible GPU (fGPU) behavior.

