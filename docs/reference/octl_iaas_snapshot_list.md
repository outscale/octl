## octl iaas snapshot list

Lists one or more snapshots that are available to you and the permissions to create volumes from them.

### Synopsis

Lists one or more snapshots that are available to you and the permissions to create volumes from them.

> alias for ReadSnapshots

```
octl iaas snapshot list [flags]
```

### Options

```
      --account-alias strings                            The account aliases of the owners of the snapshots.
      --account-id strings                               The OUTSCALE account IDs of the owners of the snapshots.
      --client-token strings                             The idempotency tokens provided when creating the snapshots.
      --description strings                              The descriptions of the snapshots.
      --effective-snapshot-mode strings                  The snapshot mode in effect (crash-consistent | application-consistent | Not Applicable).
                                                         Possible values: application-consistent, crash-consistent, not-applicable
      --from-creation-date string                        The beginning of the time period, in ISO 8601 date-time format (for example, 2020-06-14T00:00:00.000Z).
  -h, --help                                             help for list
      --id strings                                       The IDs of the snapshots.
      --permission-to-create-volume-account-id strings   The OUTSCALE account IDs which have permissions to create volumes.
      --permission-to-create-volume-global-permission    If true, lists all public volumes.
      --progress ints                                    The progresses of the snapshots, as a percentage.
      --state strings                                    The states of the snapshots.
                                                         Possible values: completed, deleting, error, in-queue, pending
      --tag strings                                      The key/value combination of the tags associated with the snapshots, in the following format: "Filters":{"Tags":["TAGKEY=TAGVALUE"]}.
      --tag-key strings                                  The keys of the tags associated with the snapshots.
      --tag-value strings                                The values of the tags associated with the snapshots.
      --to-creation-date string                          The end of the time period, in ISO 8601 date-time format (for example, 2020-06-30T00:00:00.000Z).
      --volume-id strings                                The IDs of the volumes used to create the snapshots.
      --volume-size ints                                 The sizes of the volumes used to create the snapshots, in gibibytes (GiB).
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

* [octl iaas snapshot](octl_iaas_snapshot.md)	 - Manage Snapshot resources

