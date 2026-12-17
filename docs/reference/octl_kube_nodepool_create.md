## octl kube nodepool create

Create a nodepool

### Synopsis

Create a nodepool

> alias for Create

```
octl kube nodepool create [flags]
```

### Options

```
      --auto-healing                       
      --auto-upgrade-enabled               
      --autoscaling                        
      --cluster string                     [REQUIRED] Name or ID of cluster
      --desired-nodes int                  
      --fgpu-model string                  Possible values: nvidia-a100, nvidia-a100-80, nvidia-h100, nvidia-l40, nvidia-m60, nvidia-p100, nvidia-p6, nvidia-v100
      --fgpu-operator                      
      --flavour string                     Possible values: oks.debian12, oks.debian12_nvidia, oks.ubuntu22
      --helms strings                      Possible values: gpu-operator, ingress-nginx, ollama, prometheus
  -h, --help                               help for create
      --ip-pool string                     
      --max-nodes int                      
      --min-nodes int                      
      --name string                        
      --node-annotations stringToString     (default [])
      --node-labels stringToString          (default [])
      --node-type string                   
      --placement-attract-cluster string   
      --placement-attract-server string    
      --placement-repulse-cluster string   
      --placement-repulse-server string    
      --project string                     Name or ID of project
      --taint                              
      --upgrade-duration-hour int          
      --upgrade-max-surge int              
      --upgrade-max-unavailable int        
      --upgrade-rrule string               
      --upgrade-start-hour int             
      --upgrade-week-day string            Possible values: Fri, Mon, Sat, Sun, Thu, Tue, Wed
      --zones strings                      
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

* [octl kube nodepool](octl_kube_nodepool.md)	 - Manage nodepool resources

