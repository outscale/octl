## octl iaas api ReadNetPeerings

Lists one or more peering connections between two Nets.

### Synopsis

Lists one or more peering connections between two Nets.

```
octl iaas api ReadNetPeerings [flags]
```

### Options

```
      --DryRun                                  If true, checks whether you have the required permissions to perform the action.
      --Filters.AccepterNetAccountIds strings   The OUTSCALE account IDs of the owners of the peer Nets.
      --Filters.AccepterNetIpRanges strings     The IP ranges of the peer Nets, in CIDR notation (for example, 10.0.0.0/24).
      --Filters.AccepterNetNetIds strings       The IDs of the peer Nets.
      --Filters.ExpirationDates osctime         The dates and times at which the Net peerings expire, in ISO 8601 date-time format (for example, 2020-06-14T00:00:00.000Z).
      --Filters.NetPeeringIds strings           The IDs of the Net peerings.
      --Filters.SourceNetAccountIds strings     The OUTSCALE account IDs of the owners of the peer Nets.
      --Filters.SourceNetIpRanges strings       The IP ranges of the peer Nets.
      --Filters.SourceNetNetIds strings         The IDs of the peer Nets.
      --Filters.StateMessages strings           Additional information about the states of the Net peerings.
      --Filters.StateNames strings              The states of the Net peerings.
                                                Possible values: active, deleted, expired, failed, pending-acceptance, rejected
      --Filters.TagKeys strings                 The keys of the tags associated with the Net peerings.
      --Filters.TagValues strings               The values of the tags associated with the Net peerings.
      --Filters.Tags strings                    The key/value combination of the tags associated with the Net peerings, in the following format: "Filters":{"Tags":["TAGKEY=TAGVALUE"]}.
  -h, --help                                    help for ReadNetPeerings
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

