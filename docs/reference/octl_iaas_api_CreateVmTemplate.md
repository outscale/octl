## octl iaas api CreateVmTemplate

> [WARNING] > This feature is currently under development and may not function properly.

### Synopsis

> [WARNING]

> This feature is currently under development and may not function properly.


Creates a virtual machine (VM) template. You can then use the VM template to create VM groups.

You can create up to 50 VM templates in your OUTSCALE account.

```
octl iaas api CreateVmTemplate [flags]
```

### Options

```
      --CpuCores int            [REQUIRED] The number of vCores to use for each VM.
      --CpuGeneration string    [REQUIRED] The processor generation to use for each VM (for example, v4).
      --CpuPerformance string   The performance of the VMs.
                                Possible values: high, highest, medium
      --Description string      A description for the VM template.
      --DryRun                  If true, checks whether you have the required permissions to perform the action.
      --ImageId string          [REQUIRED] The ID of the OMI to use for each VM.
      --KeypairName string      The name of the keypair to use for each VM.
      --Ram int                 [REQUIRED] The amount of RAM to use for each VM.
      --Tags.0.Key string       The key of the tag, between 1 and 255 characters.
      --Tags.0.Value string     The value of the tag, between 0 and 255 characters.
      --VmTemplateName string   [REQUIRED] The name of the VM template.
  -h, --help                    help for CreateVmTemplate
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

