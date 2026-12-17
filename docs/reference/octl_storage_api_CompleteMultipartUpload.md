## octl storage api CompleteMultipartUpload



```
octl storage api CompleteMultipartUpload [flags]
```

### Options

```
      --Bucket string                                   [REQUIRED] Name of the bucket to which the multipart upload was initiated.
      --ExpectedBucketOwner string                      The account ID of the expected bucket owner.
      --IfMatch string                                  Uploads the object only if the ETag (entity tag) value provided during the WRITE operation matches the ETag of the object in S3.
      --IfNoneMatch string                              Uploads the object only if the object key name does not already exist in the bucket specified.
      --Key string                                      [REQUIRED] Object key for which the multipart upload was initiated.
      --MultipartUpload.Parts.0.ChecksumCRC32 string    The base64-encoded, 32-bit CRC-32 checksum of the object.
      --MultipartUpload.Parts.0.ChecksumCRC32C string   The base64-encoded, 32-bit CRC-32C checksum of the object.
      --MultipartUpload.Parts.0.ChecksumSHA1 string     The base64-encoded, 160-bit SHA-1 digest of the object.
      --MultipartUpload.Parts.0.ChecksumSHA256 string   The base64-encoded, 256-bit SHA-256 digest of the object.
      --MultipartUpload.Parts.0.ETag string             Entity tag returned when the part was uploaded.
      --MultipartUpload.Parts.0.PartNumber int32        Part number that identifies the part.
      --UploadId string                                 [REQUIRED] ID for the initiated multipart upload.
  -h, --help                                            help for CompleteMultipartUpload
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

