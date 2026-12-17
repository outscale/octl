## octl storage object put



### Synopsis



> alias for PutObject --Key key

```
octl storage object put key [key]... [flags]
```

### Options

```
      --acl string                         The canned ACL to apply to the object.
      --body string                        Object data.
      --bucket string                      [REQUIRED] The bucket name to which the PUT action was initiated.
      --bucket-key-enabled                 Specifies whether Amazon S3 should use an S3 Bucket Key for object encryption with server-side encryption using Key Management Service (KMS) keys (SSE-KMS).
      --cache-control string               Can be used to specify caching behavior along the request/reply chain.
      --content-disposition string         Specifies presentational information for the object.
      --content-encoding string            Specifies what content encodings have been applied to the object and thus what decoding mechanisms must be applied to obtain the media-type referenced by the Content-Type header field.
      --content-language string            The language the content is in.
      --content-length int                 Size of the body in bytes.
      --content-type string                A standard MIME type describing the format of the contents.
      --expected-bucket-owner string       The account ID of the expected bucket owner.
      --expire string                      The date and time at which the object is no longer cacheable.
      --grant-full-control string          Gives the grantee READ, READ_ACP, and WRITE_ACP permissions on the object.
      --grant-read string                  Allows grantee to read the object data and its metadata.
      --grant-read-acp string              Allows grantee to read the object ACL.
      --grant-write-acp string             Allows grantee to write the ACL for the applicable object.
  -h, --help                               help for put
      --if-match string                    Uploads the object only if the ETag (entity tag) value provided during the WRITE operation matches the ETag of the object in S3.
      --if-none-match string               Uploads the object only if the object key name does not already exist in the bucket specified.
      --lock-legal-hold-status string      Specifies whether a legal hold will be applied to this object.
      --lock-mode string                   The Object Lock mode that you want to apply to this object.
      --lock-retain-until-date string      The date and time when you want this object's Object Lock to expire.
      --metadatum stringToString           A map of metadata to store with the object in S3. (default [])
      --server-side-encryption string      The server-side encryption algorithm that was used when you store this object in Amazon S3 (for example, AES256 , aws:kms , aws:kms:dsse ).
      --tagging string                     The tag-set for the object.
      --website-redirect-location string   If the bucket is configured as a website, redirects requests for this object to another object in the same bucket or to an external URL.
      --write-offset-byte int              Specifies the offset for appending data to existing objects in bytes.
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

* [octl storage object](octl_storage_object.md)	 - Manage Object resources

