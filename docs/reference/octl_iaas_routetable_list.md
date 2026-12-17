## octl iaas routetable list

Lists one or more of your route tables.

### Synopsis

Lists one or more of your route tables.

In your Net, each Subnet must be associated with a route table. If a Subnet is not explicitly associated with a route table, it is implicitly associated with the main route table of the Net.

> alias for ReadRouteTables

```
octl iaas routetable list [flags]
```

### Options

```
  -h, --help                                           help for list
      --id strings                                     The IDs of the route tables.
      --link-route-table-id strings                    The IDs of the route tables involved in the associations.
      --link-route-table-link-route-table-id strings   The IDs of the associations between the route tables and the Subnets.
      --link-route-table-main                          If true, the route tables are the main ones for their Nets.
      --link-subnet-id strings                         The IDs of the Subnets involved in the associations.
      --net-id strings                                 The IDs of the Nets for the route tables.
      --route-creation-method strings                  The methods used to create a route.
      --route-destination-ip-range strings             The IP ranges specified in routes in the tables.
      --route-destination-service-id strings           The service IDs specified in routes in the tables.
      --route-gateway-id strings                       The IDs of the gateways specified in routes in the tables.
      --route-nat-service-id strings                   The IDs of the NAT services specified in routes in the tables.
      --route-net-peering-id strings                   The IDs of the Net peerings specified in routes in the tables.
      --route-state strings                            The states of routes in the route tables (always active).
      --route-vm-id strings                            The IDs of the VMs specified in routes in the tables.
      --tag strings                                    The key/value combination of the tags associated with the route tables, in the following format: "Filters":{"Tags":["TAGKEY=TAGVALUE"]}.
      --tag-key strings                                The keys of the tags associated with the route tables.
      --tag-value strings                              The values of the tags associated with the route tables.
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

* [octl iaas routetable](octl_iaas_routetable.md)	 - Manage RouteTable resources

