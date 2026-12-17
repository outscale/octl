## octl iaas api ReadPublicIps

Lists one or more public IPs allocated to your OUTSCALE account.

### Synopsis

Lists one or more public IPs allocated to your OUTSCALE account.

By default, this action returns information about all your public IPs: available or associated with a virtual machine (VM), a network interface card (NIC) or a NAT service.

```
octl iaas api ReadPublicIps [flags]
```

### Options

```
      --DryRun                            If true, checks whether you have the required permissions to perform the action.
      --Filters.LinkPublicIpIds strings   The IDs representing the associations of public IPs with VMs or NICs.
      --Filters.NicAccountIds strings     The OUTSCALE account IDs of the owners of the NICs.
      --Filters.NicIds strings            The IDs of the NICs.
      --Filters.Placements strings        Whether the public IPs are for use in the public Cloud or in a Net.
      --Filters.PrivateIps strings        The private IPs associated with the public IPs.
      --Filters.PublicIpIds strings       The IDs of the public IPs.
      --Filters.PublicIps strings         The public IPs.
      --Filters.TagKeys strings           The keys of the tags associated with the public IPs.
      --Filters.TagValues strings         The values of the tags associated with the public IPs.
      --Filters.Tags strings              The key/value combination of the tags associated with the public IPs, in the following format: "Filters":{"Tags":["TAGKEY=TAGVALUE"]}.
      --Filters.VmIds strings             The IDs of the VMs.
  -h, --help                              help for ReadPublicIps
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

