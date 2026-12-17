## octl iaas api CreateTags

Adds one or more tags to the specified resources.

### Synopsis

Adds one or more tags to the specified resources.

If a tag with the same key already exists for the resource, the tag value is replaced.

You can tag the following resources using their IDs:



* Client gateways (cgw-xxxxxxxx)

* DHCP options (dopt-xxxxxxxx)

* Flexible GPU (fgpu-xxxxxxxx)

* Images (ami-xxxxxxxx)

* Internet services (igw-xxxxxxxx)

* Keypairs (key-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx)

* NAT services (nat-xxxxxxxx)

* Net endpoints (vpce-xxxxxxxx)

* Net peerings (vpcx-xxxxxxxx)

* Nets (vpc-xxxxxxxx)

* Network interface cards (NIC) (eni-xxxxxxxx)

* OMI export tasks (image-export-xxxxxxxx)

* Public IPs (eipalloc-xxxxxxxx)

* Route tables (rtb-xxxxxxxx)

* Security groups (sg-xxxxxxxx)

* Snapshot export tasks (snap-export-xxxxxxxx)
* Snapshots (snap-xxxxxxxx)

* Subnets (subnet-xxxxxxxx)

* Virtual gateways (vgw-xxxxxxxx)

* Virtual machines (VMs) (i-xxxxxxxx)

* Volumes (vol-xxxxxxxx)

* VPN connections (vpn-xxxxxxxx)


For more information, see [About Tags](https://docs.outscale.com/en/userguide/About-Tags.html).

```
octl iaas api CreateTags [flags]
```

### Options

```
      --DryRun                If true, checks whether you have the required permissions to perform the action.
      --ResourceIds strings   One or more resource IDs.
      --Tags.0.Key string     The key of the tag, between 1 and 255 characters.
      --Tags.0.Value string   The value of the tag, between 0 and 255 characters.
  -h, --help                  help for CreateTags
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

