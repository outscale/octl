## octl iaas api CreateSnapshotExportTask

Exports a snapshot to an OUTSCALE Object Storage (OOS) bucket that belongs to you.

### Synopsis

Exports a snapshot to an OUTSCALE Object Storage (OOS) bucket that belongs to you. This action enables you to create a backup of your snapshot.


You can share this snapshot with others OUTSCALE accounts by granting permission to read it via pre-signed URLs. For more information, see [Creating a Pre-Signed URL](https://docs.outscale.com/en/userguide/Creating-a-Pre-Signed-URL.html).


**[IMPORTANT]**

Export tasks can only be canceled while in the `pending/queued` state.


For more information, see [About Snapshots](https://docs.outscale.com/en/userguide/About-Snapshots.html).

```
octl iaas api CreateSnapshotExportTask [flags]
```

### Options

```
      --DryRun                                 If true, checks whether you have the required permissions to perform the action.
      --OsuExport.DiskImageFormat string       [REQUIRED] The format of the export disk (qcow2 | raw).
      --OsuExport.OsuApiKey.ApiKeyId string    The API key of the OOS account that enables you to access the bucket.
      --OsuExport.OsuApiKey.SecretKey string   The secret key of the OOS account that enables you to access the bucket.
      --OsuExport.OsuBucket string             [REQUIRED] The name of the OOS bucket where you want to export the object.
      --OsuExport.OsuManifestUrl string        The URL of the manifest file.
      --OsuExport.OsuPrefix string             The prefix for the key of the OOS object.
      --SnapshotId string                      [REQUIRED] The ID of the snapshot to export.
  -h, --help                                   help for CreateSnapshotExportTask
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

* [octl iaas api](octl_iaas_api.md)	 - Call iaas API

