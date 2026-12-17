## octl kube api

Call kube API

### Options

```
  -h, --help   help for api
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
* [octl kube api CreateCluster](octl_kube_api_CreateCluster.md)	 - Creates a cluster with the provided configuration.
* [octl kube api CreateEimUser](octl_kube_api_CreateEimUser.md)	 - Creates an EIM user.
* [octl kube api CreateProject](octl_kube_api_CreateProject.md)	 - Creates a new project.
* [octl kube api DeleteCluster](octl_kube_api_DeleteCluster.md)	 - Deletes a specific cluster.
* [octl kube api DeleteEimUser](octl_kube_api_DeleteEimUser.md)	 - Deletes a specific EIM user.
* [octl kube api DeleteProject](octl_kube_api_DeleteProject.md)	 - Deletes a specific project.
* [octl kube api GetAdmissionPlugins](octl_kube_api_GetAdmissionPlugins.md)	 - Gets the list of admission plugins available for cluster configuration.
* [octl kube api GetCPSubregions](octl_kube_api_GetCPSubregions.md)	 - Gets the Subregions where you can deploy control planes for your clusters.
* [octl kube api GetCluster](octl_kube_api_GetCluster.md)	 - Gets information about a specific cluster.
* [octl kube api GetClusterTemplate](octl_kube_api_GetClusterTemplate.md)	 - Gets the default cluster template, including the predefined control plane configurations, networking settings, and maintenance schedules.
* [octl kube api GetControlPlanePlans](octl_kube_api_GetControlPlanePlans.md)	 - Gets the control plane types that you can use to create your clusters.
* [octl kube api GetEimUserTypes](octl_kube_api_GetEimUserTypes.md)	 - Gets information about EIM user types.
* [octl kube api GetEimUsers](octl_kube_api_GetEimUsers.md)	 - Gets information about EIM users.
* [octl kube api GetKubeconfig](octl_kube_api_GetKubeconfig.md)	 - 
* [octl kube api GetKubeconfigWithPubkeyNACL](octl_kube_api_GetKubeconfigWithPubkeyNACL.md)	 - Gets the kubeconfig file for a specific cluster, optionally encrypted with a NaCl public key.
* [octl kube api GetKubernetesVersions](octl_kube_api_GetKubernetesVersions.md)	 - Gets the available Kubernetes versions for cluster creation or upgrades.
* [octl kube api GetNetPeeringAcceptanceTemplate](octl_kube_api_GetNetPeeringAcceptanceTemplate.md)	 - Gets the default request template used to accept a Net peering, including the predefined fields and values required to process the acceptance.
* [octl kube api GetNetPeeringRequestTemplate](octl_kube_api_GetNetPeeringRequestTemplate.md)	 - Gets the default request template used to configure a Net peering, including the predefined fields and values required to create the request.
* [octl kube api GetNodepoolTemplate](octl_kube_api_GetNodepoolTemplate.md)	 - Gets the default node pool template, including the predefined configurations for node scaling, storage, and upgrade strategies.
* [octl kube api GetProject](octl_kube_api_GetProject.md)	 - Gets information about a specific project.
* [octl kube api GetProjectNets](octl_kube_api_GetProjectNets.md)	 - 
* [octl kube api GetProjectPublicIps](octl_kube_api_GetProjectPublicIps.md)	 - 
* [octl kube api GetProjectQuotas](octl_kube_api_GetProjectQuotas.md)	 - 
* [octl kube api GetProjectSnapshots](octl_kube_api_GetProjectSnapshots.md)	 - 
* [octl kube api GetProjectTemplate](octl_kube_api_GetProjectTemplate.md)	 - Gets the default project template, including the predefined network configurations, Region, and metadata.
* [octl kube api GetQuotas](octl_kube_api_GetQuotas.md)	 - 
* [octl kube api ListAllClusters](octl_kube_api_ListAllClusters.md)	 - 
* [octl kube api ListClustersByProjectID](octl_kube_api_ListClustersByProjectID.md)	 - 
* [octl kube api ListProjects](octl_kube_api_ListProjects.md)	 - Lists one or more of your projects.
* [octl kube api UpdateCluster](octl_kube_api_UpdateCluster.md)	 - Updates the configuration of an existing cluster.
* [octl kube api UpdateProject](octl_kube_api_UpdateProject.md)	 - Updates the details of an existing project.
* [octl kube api UpgradeCluster](octl_kube_api_UpgradeCluster.md)	 - Upgrades a specific cluster to the latest available version of Kubernetes.

