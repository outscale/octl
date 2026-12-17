## octl storage api PutObject



```
octl storage api PutObject [flags]
```

### Options

```
      --ACL string                          The canned ACL to apply to the object.
      --Body streamedFile                   Object data.
      --Bucket string                       [REQUIRED] The bucket name to which the PUT action was initiated.
      --BucketKeyEnabled                    Specifies whether Amazon S3 should use an S3 Bucket Key for object encryption with server-side encryption using Key Management Service (KMS) keys (SSE-KMS).
      --CacheControl string                 Can be used to specify caching behavior along the request/reply chain.
      --ContentDisposition string           Specifies presentational information for the object.
      --ContentEncoding string              Specifies what content encodings have been applied to the object and thus what decoding mechanisms must be applied to obtain the media-type referenced by the Content-Type header field.
      --ContentLanguage string              The language the content is in.
      --ContentLength int                   Size of the body in bytes.
      --ContentType string                  A standard MIME type describing the format of the contents.
      --ExpectedBucketOwner string          The account ID of the expected bucket owner.
      --Expires osctime                     The date and time at which the object is no longer cacheable.
      --GrantFullControl string             Gives the grantee READ, READ_ACP, and WRITE_ACP permissions on the object.
      --GrantRead string                    Allows grantee to read the object data and its metadata.
      --GrantReadACP string                 Allows grantee to read the object ACL.
      --GrantWriteACP string                Allows grantee to write the ACL for the applicable object.
      --IfMatch string                      Uploads the object only if the ETag (entity tag) value provided during the WRITE operation matches the ETag of the object in S3.
      --IfNoneMatch string                  Uploads the object only if the object key name does not already exist in the bucket specified.
      --Key string                          [REQUIRED] Object key for which the PUT action was initiated.
      --Metadata stringToString             A map of metadata to store with the object in S3. (default [])
      --ObjectLockLegalHoldStatus string    Specifies whether a legal hold will be applied to this object.
      --ObjectLockMode string               The Object Lock mode that you want to apply to this object.
      --ObjectLockRetainUntilDate osctime   The date and time when you want this object's Object Lock to expire.
      --ServerSideEncryption string         The server-side encryption algorithm that was used when you store this object in Amazon S3 (for example, AES256 , aws:kms , aws:kms:dsse ).
      --Tagging string                      The tag-set for the object.
      --WebsiteRedirectLocation string      If the bucket is configured as a website, redirects requests for this object to another object in the same bucket or to an external URL.
      --WriteOffsetBytes int                Specifies the offset for appending data to existing objects in bytes.
  -h, --help                                help for PutObject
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

