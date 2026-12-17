## octl iaas natservice list

Lists one or more network address translation (NAT) services.

### Synopsis

Lists one or more network address translation (NAT) services.

> alias for ReadNatServices

```
octl iaas natservice list [flags]
```

### Options

```
      --client-token strings   The idempotency tokens provided when creating the NAT services.
  -h, --help                   help for list
      --id strings             The IDs of the NAT services.
      --net-id strings         The IDs of the Nets in which the NAT services are.
      --state strings          The states of the NAT services.
                               Possible values: available, deleted, deleting, pending
      --subnet-id strings      The IDs of the Subnets in which the NAT services are.
      --tag strings            The key/value combination of the tags associated with the NAT services, in the following format: "Filters":{"Tags":["TAGKEY=TAGVALUE"]}.
      --tag-key strings        The keys of the tags associated with the NAT services.
      --tag-value strings      The values of the tags associated with the NAT services.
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

* [octl iaas natservice](octl_iaas_natservice.md)	 - Manage NatService resources

