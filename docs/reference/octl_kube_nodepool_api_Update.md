## octl kube nodepool api Update



```
octl kube nodepool api Update [flags]
```

### Options

```
      --DryRun strings                                                  
      --FieldManager string                                             
      --FieldValidation string                                          
      --ObjectMeta.Annotations stringToString                            (default [])
      --ObjectMeta.DeletionGracePeriodSeconds int                       
      --ObjectMeta.DeletionTimestamp fileOrJson                         
      --ObjectMeta.Finalizers strings                                   
      --ObjectMeta.GenerateName string                                  
      --ObjectMeta.Labels stringToString                                 (default [])
      --ObjectMeta.Name string                                          
      --ObjectMeta.Namespace string                                     
      --ObjectMeta.ResourceVersion string                               
      --ObjectMeta.SelfLink string                                      
      --ObjectMeta.UID string                                           
      --Spec.AutoHealing                                                
      --Spec.Autoscaling                                                
      --Spec.DesiredNodes int                                           
      --Spec.Fgpu.K8sOperator                                           
      --Spec.Fgpu.Model string                                          Possible values: nvidia-a100, nvidia-a100-80, nvidia-h100, nvidia-l40, nvidia-m60, nvidia-p100, nvidia-p6, nvidia-v100
      --Spec.Flavour string                                             Possible values: oks.debian12, oks.debian12_nvidia, oks.ubuntu22
      --Spec.Helms strings                                              Possible values: gpu-operator, ingress-nginx, ollama, prometheus
      --Spec.IpPoolName string                                          
      --Spec.MaxNodes int                                               
      --Spec.MinNodes int                                               
      --Spec.NodeAnnotations stringToString                              (default [])
      --Spec.NodeLabels stringToString                                   (default [])
      --Spec.NodeType string                                            
      --Spec.PhysicalPlacement.NodeAttractCluster string                
      --Spec.PhysicalPlacement.NodeAttractServer string                 
      --Spec.PhysicalPlacement.NodeRepulseCluster string                
      --Spec.PhysicalPlacement.NodeRepulseServer string                 
      --Spec.Taint                                                      
      --Spec.UpgradeStrategy.AutoUpgradeEnabled                         
      --Spec.UpgradeStrategy.AutoUpgradeMaintenance.DurationHours int   
      --Spec.UpgradeStrategy.AutoUpgradeMaintenance.Rrule string        
      --Spec.UpgradeStrategy.AutoUpgradeMaintenance.StartHour int       
      --Spec.UpgradeStrategy.AutoUpgradeMaintenance.WeekDay string      Possible values: Fri, Mon, Sat, Sun, Thu, Tue, Wed
      --Spec.UpgradeStrategy.MaxSurge int                               
      --Spec.UpgradeStrategy.MaxUnavailable int                         
      --Spec.Volumes.0.Device string                                    
      --Spec.Volumes.0.Dir string                                       
      --Spec.Volumes.0.Iops int                                         
      --Spec.Volumes.0.Name string                                      
      --Spec.Volumes.0.Size int                                         
      --Spec.Volumes.0.Snapshot string                                  
      --Spec.Volumes.0.Type string                                      Possible values: gp2, io1, standard
      --Spec.Zones strings                                              
  -h, --help                                                            help for Update
```

### Options inherited from parent commands

```
  -A, --all-profiles               Run command on all profiles
      --cluster string             [REQUIRED] ID of cluster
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

* [octl kube nodepool api](octl_kube_nodepool_api.md)	 - Call nodepool API

