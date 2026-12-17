## octl kube project

Manage Project resources

### Options

```
  -h, --help   help for project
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

* [octl kube](octl_kube.md)	 - OUTSCALE Kubernetes as a Service (OKS) management
* [octl kube project clusters](octl_kube_project_clusters.md)	 - 
* [octl kube project create](octl_kube_project_create.md)	 - Creates a new project.
* [octl kube project delete](octl_kube_project_delete.md)	 - Deletes a specific project.
* [octl kube project describe](octl_kube_project_describe.md)	 - Gets information about a specific project.
* [octl kube project list](octl_kube_project_list.md)	 - Lists one or more of your projects.
* [octl kube project nets](octl_kube_project_nets.md)	 - 
* [octl kube project public-ips](octl_kube_project_public-ips.md)	 - 
* [octl kube project quotas](octl_kube_project_quotas.md)	 - 
* [octl kube project snapshots](octl_kube_project_snapshots.md)	 - 
* [octl kube project update](octl_kube_project_update.md)	 - Updates the details of an existing project.
* [octl kube project use](octl_kube_project_use.md)	 - Set a default project for cluster commands, reset it without args

