## octl kube api CreateCluster

Creates a cluster with the provided configuration.

### Synopsis

Creates a cluster with the provided configuration.

```
octl kube api CreateCluster [flags]
```

### Options

```
      --AdminLbu                                                     If true, load balancer administration is enabled for cluster management.
      --AdminWhitelist strings                                       The list of CIDR blocks or IPs allowed to access the cluster via the Kubernetes API.
      --AdmissionFlags.DisableAdmissionPlugins strings               The list of Kubernetes admission plugins to disable.
      --AdmissionFlags.EnableAdmissionPlugins strings                The list of Kubernetes admission plugins to enable.
      --Auth.Oidc.ClientId string                                    The client ID provided by the OIDC provider.
      --Auth.Oidc.GroupsClaim strings                                A JSON Web Token (JWT) claim provided by the OIDC provider.
      --Auth.Oidc.GroupsPrefix string                                A prefix added to the Kubernetes group, to prevent clashing with existing names (for example, oidc:).
      --Auth.Oidc.IssuerUrl string                                   The server URL of the OIDC provider, using the HTTPS protocol (https://).
      --Auth.Oidc.UsernameClaim string                               A JSON Web Token (JWT) claim provided by the OIDC provider.
      --Auth.Oidc.UsernamePrefix string                              A prefix added to the Kubernetes username, to prevent clashing with existing names (for example, oidc:).
      --AutoMaintenances.MinorUpgradeMaintenance.DurationHours int   The duration of the maintenance window, in hours.
      --AutoMaintenances.MinorUpgradeMaintenance.Enabled             If true, a maintenance window is enabled.
      --AutoMaintenances.MinorUpgradeMaintenance.StartHour int       The starting time of the maintenance window, in hours.
      --AutoMaintenances.MinorUpgradeMaintenance.Tz string           The timezone for the maintenance window.
      --AutoMaintenances.MinorUpgradeMaintenance.WeekDay string      The weekday on which the maintenance window begins.
                                                                     Possible values: Fri, Mon, Sat, string, Sun, Thu, Tue, Wed
      --AutoMaintenances.PatchUpgradeMaintenance.DurationHours int   The duration of the maintenance window, in hours.
      --AutoMaintenances.PatchUpgradeMaintenance.Enabled             If true, a maintenance window is enabled.
      --AutoMaintenances.PatchUpgradeMaintenance.StartHour int       The starting time of the maintenance window, in hours.
      --AutoMaintenances.PatchUpgradeMaintenance.Tz string           The timezone for the maintenance window.
      --AutoMaintenances.PatchUpgradeMaintenance.WeekDay string      The weekday on which the maintenance window begins.
                                                                     Possible values: Fri, Mon, Sat, string, Sun, Thu, Tue, Wed
      --CidrPods string                                              [REQUIRED] The CIDR block for Kubernetes pods' network.
      --CidrService string                                           [REQUIRED] The CIDR block for the Kubernetes services' network.
      --ClusterDns string                                            The IP for the cluster's DNS service.
      --Cni string                                                   The Container Network Interface to use in the cluster
      --ControlPlanes string                                         The size of control plane deployment for the cluster.
      --CpMultiAz                                                    If true, multi-Subregion deployment is enabled for the control plane.
      --CpSubregions strings                                         The list of Subregions where control plane components are deployed.
      --Description string                                           A description of the cluster.
      --DisableApiTermination                                        If true, cluster deletion through the API is disabled.
      --MaintenanceWindow.DurationHours int                          The duration of the maintenance window, in hours.
      --MaintenanceWindow.StartHour int                              The starting time of the maintenance window, in hours.
      --MaintenanceWindow.Tz string                                  The timezone for the maintenance window.
      --MaintenanceWindow.WeekDay string                             The weekday on which the maintenance window begins.
                                                                     Possible values: Fri, Mon, Sat, string, Sun, Thu, Tue, Wed
      --Name string                                                  [REQUIRED] A unique name for the cluster within the project.
      --ProjectId string                                             [REQUIRED] The ID of the project in which you want to create a cluster.
      --Quirks strings                                               The list of special configurations or behaviors for the cluster.
      --Tags stringToString                                          The key/value combinations of the tags associated with the cluster's metadata, in the following format&#58; "tags":{"TAGKEY1":"TAGVALUE1","TAGKEY2":"TAGVALUE2"}. (default [])
      --Version string                                               [REQUIRED] The Kubernetes version to be deployed for the cluster.
  -h, --help                                                         help for CreateCluster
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

