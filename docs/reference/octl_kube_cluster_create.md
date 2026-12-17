## octl kube cluster create

Creates a cluster with the provided configuration.

### Synopsis

Creates a cluster with the provided configuration.

> alias for CreateCluster

```
octl kube cluster create [flags]
```

### Options

```
      --admin-whitelist strings             The list of CIDR blocks or IPs allowed to access the cluster via the Kubernetes API.
      --cidr-pods string                    [REQUIRED] The CIDR block for Kubernetes pods' network.
      --cidr-services string                [REQUIRED] The CIDR block for the Kubernetes services' network.
      --control-plane string                The size of control plane deployment for the cluster.
      --description string                  A description of the cluster.
      --disable-admission-plugins strings   The list of Kubernetes admission plugins to disable.
      --disable-api-termination             If true, cluster deletion through the API is disabled.
      --enable-admission-plugins strings    The list of Kubernetes admission plugins to enable.
  -h, --help                                help for create
      --maintenance-duration-hour int       The duration of the maintenance window, in hours.
      --maintenance-start-hour int          The starting time of the maintenance window, in hours.
      --maintenance-tz string               The timezone for the maintenance window.
      --maintenance-week-day string         The weekday on which the maintenance window begins.
                                            Possible values: Fri, Mon, Sat, string, Sun, Thu, Tue, Wed
      --multi-az                            If true, multi-Subregion deployment is enabled for the control plane.
      --name string                         [REQUIRED] A unique name for the cluster within the project.
      --oidc-client-id string               The client ID provided by the OIDC provider.
      --oidc-group-claim strings            A JSON Web Token (JWT) claim provided by the OIDC provider.
      --oidc-group-prefix string            A prefix added to the Kubernetes group, to prevent clashing with existing names (for example, oidc:).
      --oidc-issuer-url string              The server URL of the OIDC provider, using the HTTPS protocol (https://).
      --oidc-username-claim string          A JSON Web Token (JWT) claim provided by the OIDC provider.
      --oidc-username-prefix string         A prefix added to the Kubernetes username, to prevent clashing with existing names (for example, oidc:).
      --project string                      [REQUIRED] The ID of the project in which you want to create a cluster.
      --quirk strings                       The list of special configurations or behaviors for the cluster.
      --subregions strings                  The list of Subregions where control plane components are deployed.
      --tags stringToString                 Tags (key=value,key=value) (default [])
      --upgrade-minor-duration-hour int     The duration of the maintenance window, in hours.
      --upgrade-minor-enabled               If true, a maintenance window is enabled.
      --upgrade-minor-start-hour int        The starting time of the maintenance window, in hours.
      --upgrade-minor-tz string             The timezone for the maintenance window.
      --upgrade-minor-week-day string       The weekday on which the maintenance window begins.
                                            Possible values: Fri, Mon, Sat, string, Sun, Thu, Tue, Wed
      --upgrade-patch-duration-hour int     The duration of the maintenance window, in hours.
      --upgrade-patch-enabled               If true, a maintenance window is enabled.
      --upgrade-patch-start-hour int        The starting time of the maintenance window, in hours.
      --upgrade-patch-tz string             The timezone for the maintenance window.
      --upgrade-patch-week-day string       The weekday on which the maintenance window begins.
                                            Possible values: Fri, Mon, Sat, string, Sun, Thu, Tue, Wed
      --version string                      [REQUIRED] The Kubernetes version to be deployed for the cluster.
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

* [octl kube cluster](octl_kube_cluster.md)	 - Manage Cluster resources

