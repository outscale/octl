## octl storage api PutBucketWebsite



```
octl storage api PutBucketWebsite [flags]
```

### Options

```
      --Bucket string                                                                      [REQUIRED] The bucket name.
      --ExpectedBucketOwner string                                                         The account ID of the expected bucket owner.
      --WebsiteConfiguration.ErrorDocument.Key string                                      The object key name to use when a 4XX class error occurs.
      --WebsiteConfiguration.IndexDocument.Suffix string                                   A suffix that is appended to a request that is for a directory on the website endpoint.
      --WebsiteConfiguration.RedirectAllRequestsTo.HostName string                         Name of the host where requests are redirected.
      --WebsiteConfiguration.RedirectAllRequestsTo.Protocol string                         to use when redirecting requests.
      --WebsiteConfiguration.RoutingRules.0.Condition.HttpErrorCodeReturnedEquals string   The HTTP error code when the redirect is applied.
      --WebsiteConfiguration.RoutingRules.0.Condition.KeyPrefixEquals string               The object key name prefix when the redirect is applied.
      --WebsiteConfiguration.RoutingRules.0.Redirect.HostName string                       The host name to use in the redirect request.
      --WebsiteConfiguration.RoutingRules.0.Redirect.HttpRedirectCode string               The HTTP redirect code to use on the response.
      --WebsiteConfiguration.RoutingRules.0.Redirect.Protocol string                       to use when redirecting requests.
      --WebsiteConfiguration.RoutingRules.0.Redirect.ReplaceKeyPrefixWith string           The object key prefix to use in the redirect request.
      --WebsiteConfiguration.RoutingRules.0.Redirect.ReplaceKeyWith string                 The specific object key to use in the redirect request.
  -h, --help                                                                               help for PutBucketWebsite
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
      --no-auto-content-type       Disable automatic content-type detection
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

* [octl storage api](octl_storage_api.md)	 - Call storage API

