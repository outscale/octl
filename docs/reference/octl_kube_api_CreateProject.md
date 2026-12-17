## octl kube api CreateProject

Creates a new project.

### Synopsis

Creates a new project.

```
octl kube api CreateProject [flags]
```

### Options

```
      --Cidr string                            [REQUIRED] The CIDR block to associate with the Net of the project.
      --Description string                     A description for the project.
      --DisableApiTermination                  If true, project deletion through the API is disabled.
      --Name string                            [REQUIRED] A unique name for the project.
      --NetSpecific.DisableLanSecurityGroups   The value used to modify the firewall behavior within the VPC.
      --Quirks strings                         A list of special configurations or behaviors for the project.
      --Region string                          [REQUIRED] The Region on which the project is deployed.
      --Tags stringToString                    The key/value combinations of the tags associated with the resource, in the following format&#58; "tags":{"TAGKEY1":"TAGVALUE1","TAGKEY2":"TAGVALUE2"}. (default [])
  -h, --help                                   help for CreateProject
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

* [octl kube api](octl_kube_api.md)	 - Call kube API

