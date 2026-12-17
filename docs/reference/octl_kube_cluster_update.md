## octl kube cluster update

Updates the configuration of an existing cluster.

### Synopsis

Updates the configuration of an existing cluster.

> alias for UpdateCluster  id_or_name

```
octl kube cluster update id_or_name [id_or_name]... [flags]
```

### Options

```
      --admin-whitelist strings                                        The updated list of CIDR blocks or IPs allowed to access the cluster via the Kubernetes API.
      --admission-flag-disable-admission-plugin strings                The list of Kubernetes admission plugins to disable.
      --admission-flag-enable-admission-plugin strings                 The list of Kubernetes admission plugins to enable.
      --auth-oidc-client-id string                                     The client ID provided by the OIDC provider.
      --auth-oidc-group-claim strings                                  A JSON Web Token (JWT) claim provided by the OIDC provider.
      --auth-oidc-group-prefix string                                  A prefix added to the Kubernetes group, to prevent clashing with existing names (for example, oidc:).
      --auth-oidc-issuer-url string                                    The server URL of the OIDC provider, using the HTTPS protocol (https://).
      --auth-oidc-username-claim string                                A JSON Web Token (JWT) claim provided by the OIDC provider.
      --auth-oidc-username-prefix string                               A prefix added to the Kubernetes username, to prevent clashing with existing names (for example, oidc:).
      --auto-maintenance-minor-upgrade-maintenance-duration-hour int   The duration of the maintenance window, in hours.
      --auto-maintenance-minor-upgrade-maintenance-enabled             If true, a maintenance window is enabled.
      --auto-maintenance-minor-upgrade-maintenance-start-hour int      The starting time of the maintenance window, in hours.
      --auto-maintenance-minor-upgrade-maintenance-tz string           The timezone for the maintenance window.
      --auto-maintenance-minor-upgrade-maintenance-week-day string     The weekday on which the maintenance window begins.
                                                                       Possible values: Fri, Mon, Sat, string, Sun, Thu, Tue, Wed
      --auto-maintenance-patch-upgrade-maintenance-duration-hour int   The duration of the maintenance window, in hours.
      --auto-maintenance-patch-upgrade-maintenance-enabled             If true, a maintenance window is enabled.
      --auto-maintenance-patch-upgrade-maintenance-start-hour int      The starting time of the maintenance window, in hours.
      --auto-maintenance-patch-upgrade-maintenance-tz string           The timezone for the maintenance window.
      --auto-maintenance-patch-upgrade-maintenance-week-day string     The weekday on which the maintenance window begins.
                                                                       Possible values: Fri, Mon, Sat, string, Sun, Thu, Tue, Wed
      --cni string                                                     The updated Container Network Interface (CNI) version for the cluster.
      --control-plane string                                           The size of the control plane deployment for the cluster.
      --description string                                             The updated description of the cluster.
      --disable-api-termination                                        If true, cluster deletion through the API is disabled.
  -h, --help                                                           help for update
      --maintenance-window-duration-hour int                           The duration of the maintenance window, in hours.
      --maintenance-window-start-hour int                              The starting time of the maintenance window, in hours.
      --maintenance-window-tz string                                   The timezone for the maintenance window.
      --maintenance-window-week-day string                             The weekday on which the maintenance window begins.
                                                                       Possible values: Fri, Mon, Sat, string, Sun, Thu, Tue, Wed
      --quirk strings                                                  The updated list of special configurations or behaviors for the cluster.
      --tags stringToString                                            Tags (key=value,key=value) (default [])
      --version string                                                 The updated version of Kubernetes for the cluster.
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
      --project string             Name or ID of project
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

* [octl kube cluster](octl_kube_cluster.md)	 - Manage Cluster resources

