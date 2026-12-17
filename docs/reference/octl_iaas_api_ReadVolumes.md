## octl iaas api ReadVolumes

Lists one or more specified Block Storage Unit (BSU) volumes.

### Synopsis

Lists one or more specified Block Storage Unit (BSU) volumes.

```
octl iaas api ReadVolumes [flags]
```

### Options

```
      --DryRun                                  If true, checks whether you have the required permissions to perform the action.
      --Filters.ClientTokens strings            The idempotency tokens provided when creating the volumes.
      --Filters.CreationDates osctime           The dates and times at which the volumes were created, in ISO 8601 date-time format (for example, 2020-06-30T00:00:00.000Z).
      --Filters.LinkVolumeDeleteOnVmDeletion    Whether the volumes are deleted or not when terminating the VMs.
      --Filters.LinkVolumeDeviceNames strings   The VM device names.
      --Filters.LinkVolumeLinkDates osctime     The dates and times at which the volumes were attached, in ISO 8601 date-time format (for example, 2020-06-30T00:00:00.000Z).
      --Filters.LinkVolumeLinkStates strings    The attachment states of the volumes.
                                                Possible values: attached, attaching, detached, detaching
      --Filters.LinkVolumeVmIds strings         One or more IDs of VMs.
      --Filters.SnapshotIds strings             The snapshots from which the volumes were created.
      --Filters.SubregionNames strings          The names of the Subregions in which the volumes were created.
      --Filters.TagKeys strings                 The keys of the tags associated with the volumes.
      --Filters.TagValues strings               The values of the tags associated with the volumes.
      --Filters.Tags strings                    The key/value combination of the tags associated with the volumes, in the following format: "Filters":{"Tags":["TAGKEY=TAGVALUE"]}.
      --Filters.VolumeIds strings               The IDs of the volumes.
      --Filters.VolumeSizes ints                The sizes of the volumes, in gibibytes (GiB).
      --Filters.VolumeStates strings            The states of the volumes.
                                                Possible values: available, creating, deleting, error, in-use
      --Filters.VolumeTypes strings             The types of the volumes.
                                                Possible values: gp2, io1, standard
  -h, --help                                    help for ReadVolumes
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

