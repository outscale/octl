## octl iaas api CreateFlexibleGpu

Allocates a flexible GPU (fGPU) to your OUTSCALE account.

### Synopsis

Allocates a flexible GPU (fGPU) to your OUTSCALE account.

You can then attach this fGPU to a virtual machine (VM).


For more information, see [About Flexible GPUs](https://docs.outscale.com/en/userguide/About-Flexible-GPUs.html).

```
octl iaas api CreateFlexibleGpu [flags]
```

### Options

```
      --DeleteOnVmDeletion     If true, the fGPU is deleted when the VM is terminated.
      --DryRun                 If true, checks whether you have the required permissions to perform the action.
      --Generation string      The processor generation that the fGPU must be compatible with.
      --ModelName string       [REQUIRED] The model of fGPU you want to allocate.
      --SubregionName string   [REQUIRED] The Subregion in which you want to create the fGPU.
  -h, --help                   help for CreateFlexibleGpu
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

