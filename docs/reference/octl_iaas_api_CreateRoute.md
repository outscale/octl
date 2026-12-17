## octl iaas api CreateRoute

Creates a route in a specified route table within a specified Net.

### Synopsis

Creates a route in a specified route table within a specified Net.

You must specify one of the following elements as the target:



* Net peering

* NAT VM

* Internet service

* Virtual gateway

* NAT service

* Network interface card (NIC)



The routing algorithm is based on the most specific match.


For more information, see [About Route Tables](https://docs.outscale.com/en/userguide/About-Route-Tables.html).

```
octl iaas api CreateRoute [flags]
```

### Options

```
      --DestinationIpRange string   [REQUIRED] The IP range used for the destination match, in CIDR notation (for example, 10.0.0.0/24).
      --DryRun                      If true, checks whether you have the required permissions to perform the action.
      --GatewayId string            The ID of an internet service or virtual gateway attached to your Net.
      --NatServiceId string         The ID of a NAT service.
      --NetPeeringId string         The ID of a Net peering.
      --NicId string                The ID of a NIC.
      --RouteTableId string         [REQUIRED] The ID of the route table for which you want to create a route.
      --VmId string                 The ID of a NAT VM in your Net (attached to exactly one NIC).
  -h, --help                        help for CreateRoute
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

