## octl iaas flexiblegpu list

Lists one or more flexible GPUs (fGPUs) allocated to your OUTSCALE account.

### Synopsis

Lists one or more flexible GPUs (fGPUs) allocated to your OUTSCALE account.

> alias for ReadFlexibleGpus

```
octl iaas flexiblegpu list [flags]
```

### Options

```
      --delete-on-vm-deletion      Indicates whether the fGPU is deleted when terminating the VM.
      --generation strings         The processor generations that the fGPUs are compatible with.
  -h, --help                       help for list
      --id strings                 One or more IDs of fGPUs.
      --model-name strings         One or more models of fGPUs.
      --state strings              The states of the fGPUs.
                                   Possible values: allocated, attached, attaching, detaching
      --subregion strings          The Subregions where the fGPUs are located.
      --tag-key string             The key of the tag, between 1 and 255 characters.
      --tag-resource-id string     The ID of the resource.
      --tag-resource-type string   The type of the resource.
                                   Possible values: customer-gateway, dhcpoptions, flexible-gpu, image, keypair, natgateway, vpc, vpc-endpoint, vpc-peering-connection, network-interface, public-ip, route-table, security-group, snapshot, subnet, task, virtual-private-gateway, instance, volume, vpn-connection
      --tag-value string           The value of the tag, between 0 and 255 characters.
      --vm-id strings              One or more IDs of VMs.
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

* [octl iaas flexiblegpu](octl_iaas_flexiblegpu.md)	 - Manage FlexibleGpu resources

