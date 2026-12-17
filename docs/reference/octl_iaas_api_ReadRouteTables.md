## octl iaas api ReadRouteTables

Lists one or more of your route tables.

### Synopsis

Lists one or more of your route tables.

In your Net, each Subnet must be associated with a route table. If a Subnet is not explicitly associated with a route table, it is implicitly associated with the main route table of the Net.

```
octl iaas api ReadRouteTables [flags]
```

### Options

```
      --DryRun                                            If true, checks whether you have the required permissions to perform the action.
      --Filters.LinkRouteTableIds strings                 The IDs of the route tables involved in the associations.
      --Filters.LinkRouteTableLinkRouteTableIds strings   The IDs of the associations between the route tables and the Subnets.
      --Filters.LinkRouteTableMain                        If true, the route tables are the main ones for their Nets.
      --Filters.LinkSubnetIds strings                     The IDs of the Subnets involved in the associations.
      --Filters.NetIds strings                            The IDs of the Nets for the route tables.
      --Filters.RouteCreationMethods strings              The methods used to create a route.
      --Filters.RouteDestinationIpRanges strings          The IP ranges specified in routes in the tables.
      --Filters.RouteDestinationServiceIds strings        The service IDs specified in routes in the tables.
      --Filters.RouteGatewayIds strings                   The IDs of the gateways specified in routes in the tables.
      --Filters.RouteNatServiceIds strings                The IDs of the NAT services specified in routes in the tables.
      --Filters.RouteNetPeeringIds strings                The IDs of the Net peerings specified in routes in the tables.
      --Filters.RouteStates strings                       The states of routes in the route tables (always active).
      --Filters.RouteTableIds strings                     The IDs of the route tables.
      --Filters.RouteVmIds strings                        The IDs of the VMs specified in routes in the tables.
      --Filters.TagKeys strings                           The keys of the tags associated with the route tables.
      --Filters.TagValues strings                         The values of the tags associated with the route tables.
      --Filters.Tags strings                              The key/value combination of the tags associated with the route tables, in the following format: "Filters":{"Tags":["TAGKEY=TAGVALUE"]}.
  -h, --help                                              help for ReadRouteTables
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

