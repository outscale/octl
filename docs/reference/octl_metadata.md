## octl metadata

Metadata server queries

### Synopsis

Query the metadata server

### Options

```
  -h, --help   help for metadata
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

* [octl](octl.md)	 - A modern CLI for Outscale services
* [octl metadata all](octl_metadata_all.md)	 - query all metadata from the metadata server
* [octl metadata availability_zone](octl_metadata_availability_zone.md)	 - query availability_zone from the metadata server
* [octl metadata device_mapping](octl_metadata_device_mapping.md)	 - query device_mapping from the metadata server
* [octl metadata instance_id](octl_metadata_instance_id.md)	 - query instance_id from the metadata server
* [octl metadata instance_type](octl_metadata_instance_type.md)	 - query instance_type from the metadata server
* [octl metadata mac](octl_metadata_mac.md)	 - query mac from the metadata server
* [octl metadata placement_cluster](octl_metadata_placement_cluster.md)	 - query placement_cluster from the metadata server
* [octl metadata placement_server](octl_metadata_placement_server.md)	 - query placement_server from the metadata server
* [octl metadata region](octl_metadata_region.md)	 - query region from the metadata server
* [octl metadata tags](octl_metadata_tags.md)	 - query tags from the metadata server

