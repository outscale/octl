/*
SPDX-FileCopyrightText: 2026 Outscale SAS <opensource@outscale.com>

SPDX-License-Identifier: BSD-3-Clause
*/
package cmd_test

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const hello = "Hello world !"

func file(t *testing.T, name, content string) (path string) {
	t.Helper()
	path = filepath.Join(t.TempDir(), name)
	err := os.WriteFile(path, []byte(content), 0o600)
	require.NoError(t, err)
	return
}

func fileIn(t *testing.T, dir, name, content string) string {
	t.Helper()

	path := filepath.Join(dir, name)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	return path
}

func TestStorageCRUD(t *testing.T) {
	sum := sha1.Sum([]byte(t.TempDir()))
	bucket := hex.EncodeToString(sum[:])

	object := "object.txt"
	path := file(t, object, hello)

	t.Run("Create/Update/Delete works", func(t *testing.T) {
		_ = run(t, []string{"storage", "bucket", "create", "--bucket", bucket}, nil)
		defer func() {
			_ = run(t, []string{"storage", "bucket", "del", bucket, "-y"}, nil)
		}()

		var res s3.PutObjectOutput
		runJSON(t, []string{"storage", "object", "put", object, "--bucket", bucket, "--body", path, "--output", "json"}, nil, &res)
		defer func() {
			_ = run(t, []string{"storage", "object", "del", object, "--bucket", bucket, "-y"}, nil)
		}()
		assert.NotNil(t, res.ETag)

		var lres s3.ListObjectsV2Output
		runJSON(t, []string{"storage", "object", "list", "--bucket", bucket, "-o", "json", "--raw"}, nil, &lres)
		require.Len(t, lres.Contents, 1)
		require.NotNil(t, object, lres.Contents[0].Key)
		assert.Equal(t, object, *lres.Contents[0].Key)
	})
}

func TestObjectDownload(t *testing.T) {
	sum := sha1.Sum([]byte(t.TempDir()))
	bucket := hex.EncodeToString(sum[:])

	_ = run(t, []string{"storage", "bucket", "create", "--bucket", bucket}, nil)
	defer func() {
		_ = run(t, []string{"storage", "bucket", "del", bucket, "-y"}, nil)
	}()

	t.Run("An small object can be downloaded", func(t *testing.T) {
		payload := hello
		small := "small.txt"
		smallPath := file(t, small, payload)
		_ = run(t, []string{"storage", "object", "put", small, "--bucket", bucket, "--body", smallPath, "--output", "json"}, nil)
		defer func() {
			_ = run(t, []string{"storage", "object", "del", small, "--bucket", bucket, "-y"}, nil)
		}()

		content := run(t, []string{"storage", "object", "download", small, "--bucket", bucket}, nil)
		assert.Equal(t, payload, string(content))
		_ = run(t, []string{"storage", "object", "download", small, "--bucket", bucket, "-O", smallPath}, nil)
		content, err := os.ReadFile(smallPath)
		require.NoError(t, err)
		assert.Equal(t, payload, string(content))
	})
	t.Run("An large object can be downloaded", func(t *testing.T) {
		payload := strings.Repeat(hello, 100)
		large := "large.txt"
		largePath := file(t, large, payload)

		_ = run(t, []string{"storage", "object", "put", large, "--bucket", bucket, "--body", largePath, "--output", "json"}, nil)
		defer func() {
			_ = run(t, []string{"storage", "object", "del", large, "--bucket", bucket, "-y"}, nil)
		}()

		content := run(t, []string{"storage", "object", "download", large, "--bucket", bucket}, nil)
		assert.Equal(t, payload, string(content))
		_ = run(t, []string{"storage", "object", "download", large, "--bucket", bucket, "-O", largePath}, nil)
		content, err := os.ReadFile(largePath)
		require.NoError(t, err)
		assert.Equal(t, payload, string(content))
	})
}

func TestBucketVersioning(t *testing.T) {
	sum := sha1.Sum([]byte(t.TempDir()))
	bucket := hex.EncodeToString(sum[:])

	_ = run(t, []string{"storage", "bucket", "create", "--bucket", bucket}, nil)
	defer func() {
		_ = run(t, []string{"storage", "bucket", "del", bucket, "-y"}, nil)
	}()

	t.Run("Versioning can be enabled and disabled", func(t *testing.T) {
		var resp s3.GetBucketVersioningOutput

		runJSON(t, []string{"storage", "bucket", "versioning", "describe", bucket, "-o", "json"}, nil, &resp)
		assert.Equal(t, types.BucketVersioningStatus(""), resp.Status)

		_ = run(t, []string{"storage", "bucket", "versioning", "enable", bucket}, nil)

		runJSON(t, []string{"storage", "bucket", "versioning", "describe", bucket, "-o", "json"}, nil, &resp)
		assert.Equal(t, types.BucketVersioningStatusEnabled, resp.Status)

		_ = run(t, []string{"storage", "bucket", "versioning", "disable", bucket}, nil)

		runJSON(t, []string{"storage", "bucket", "versioning", "describe", bucket, "-o", "json"}, nil, &resp)
		assert.Equal(t, types.BucketVersioningStatusSuspended, resp.Status)
	})
}

func TestBucketEncryption(t *testing.T) {
	sum := sha1.Sum([]byte(t.TempDir()))
	bucket := hex.EncodeToString(sum[:])

	_ = run(t, []string{"storage", "bucket", "create", "--bucket", bucket}, nil)
	defer func() {
		_ = run(t, []string{"storage", "bucket", "del", bucket, "-y"}, nil)
	}()

	t.Run("Encryption can be enabled and disabled", func(t *testing.T) {
		_ = run(t, []string{"storage", "bucket", "encryption", "enable", bucket}, nil)

		var resp types.ServerSideEncryptionConfiguration
		runJSON(t, []string{"storage", "bucket", "encryption", "describe", bucket, "-o", "json"}, nil, &resp)
		require.Len(t, resp.Rules, 1)
		assert.Equal(t, types.ServerSideEncryptionAes256, resp.Rules[0].ApplyServerSideEncryptionByDefault.SSEAlgorithm)

		_ = run(t, []string{"storage", "bucket", "encryption", "disable", bucket}, nil)
	})
}

func TestBucketCORS(t *testing.T) {
	sum := sha1.Sum([]byte(t.TempDir()))
	bucket := hex.EncodeToString(sum[:])

	_ = run(t, []string{"storage", "bucket", "create", "--bucket", bucket}, nil)
	defer func() {
		_ = run(t, []string{"storage", "bucket", "del", bucket, "-y"}, nil)
	}()

	t.Run("CORS can be enabled and disabled (from-file)", func(t *testing.T) {
		runWithError(t, []string{"storage", "bucket", "cors", "describe", bucket, "-o", "json"}, nil)

		_ = run(t, []string{"storage", "bucket", "cors", "configure", bucket, "--from-file", "testdata/storage/cors.json"}, nil)

		var resp []types.CORSRule
		runJSON(t, []string{"storage", "bucket", "cors", "describe", bucket, "-o", "json"}, nil, &resp)
		assert.NotEmpty(t, resp)

		_ = run(t, []string{"storage", "bucket", "cors", "disable", bucket}, nil)

		runWithError(t, []string{"storage", "bucket", "cors", "describe", bucket, "-o", "json"}, nil)
	})

	t.Run("CORS can be enabled (from-string)", func(t *testing.T) {
		runWithError(t, []string{"storage", "bucket", "cors", "describe", bucket, "-o", "json"}, nil)

		cors, err := os.ReadFile("testdata/storage/cors.json")
		require.NoError(t, err)

		_ = run(t, []string{"storage", "bucket", "cors", "configure", bucket, "--from-string", string(cors)}, nil)

		var resp []types.CORSRule
		runJSON(t, []string{"storage", "bucket", "cors", "describe", bucket, "-o", "json"}, nil, &resp)
		assert.NotEmpty(t, resp)
	})
}

func TestBucketPolicy(t *testing.T) {
	sum := sha1.Sum([]byte(t.TempDir()))
	bucket := hex.EncodeToString(sum[:])

	_ = run(t, []string{"storage", "bucket", "create", "--bucket", bucket}, nil)
	defer func() {
		_ = run(t, []string{"storage", "bucket", "del", bucket, "-y"}, nil)
	}()

	file := filepath.Join(t.TempDir(), "policy.json")
	data := `{
    "Version": "2012-10-17",
    "Statement": [
        {
            "Effect": "Deny",
            "Principal": "*",
            "Action": "s3:PutObject",
            "Resource": "arn:aws:s3:::` + bucket + `/forbidden/*"
        }
    ]
}
`
	err := os.WriteFile(file, []byte(data), 0o600)
	require.NoError(t, err)

	t.Run("A policy can be configured and removed (from-file)", func(t *testing.T) {
		runWithError(t, []string{"storage", "bucket", "policy", "describe", bucket, "-o", "json"}, nil)

		_ = run(t, []string{"storage", "bucket", "policy", "configure", bucket, "--from-file", file}, nil)

		resp := run(t, []string{"storage", "bucket", "policy", "describe", bucket, "-o", "json"}, nil)
		assert.NotEmpty(t, resp)

		_ = run(t, []string{"storage", "bucket", "policy", "disable", bucket}, nil)

		runWithError(t, []string{"storage", "bucket", "policy", "describe", bucket, "-o", "json"}, nil)
	})

	t.Run("A policy can be configured (from-string)", func(t *testing.T) {
		runWithError(t, []string{"storage", "bucket", "policy", "describe", bucket, "-o", "json"}, nil)

		_ = run(t, []string{"storage", "bucket", "policy", "configure", bucket, "--from-string", string(data)}, nil)

		resp := run(t, []string{"storage", "bucket", "policy", "describe", bucket, "-o", "json"}, nil)
		assert.NotEmpty(t, resp)
	})
}

func TestBucketWebsite(t *testing.T) {
	sum := sha1.Sum([]byte(t.TempDir()))
	bucket := hex.EncodeToString(sum[:])

	_ = run(t, []string{"storage", "bucket", "create", "--bucket", bucket}, nil)
	defer func() {
		_ = run(t, []string{"storage", "bucket", "del", bucket, "-y"}, nil)
	}()

	t.Run("A website can be configured and disabled (from-file)", func(t *testing.T) {
		runWithError(t, []string{"storage", "bucket", "website", "describe", bucket, "-o", "json"}, nil)

		_ = run(t, []string{"storage", "bucket", "website", "configure", bucket, "--from-file", "testdata/storage/website.json"}, nil)

		var resp s3.GetBucketWebsiteOutput
		runJSON(t, []string{"storage", "bucket", "website", "describe", bucket, "-o", "json"}, nil, &resp)
		assert.NotNil(t, resp.IndexDocument)
		assert.NotNil(t, resp.IndexDocument.Suffix)
		assert.Equal(t, "index.html", *resp.IndexDocument.Suffix)

		_ = run(t, []string{"storage", "bucket", "website", "disable", bucket}, nil)

		runWithError(t, []string{"storage", "bucket", "website", "describe", bucket, "-o", "json"}, nil)
	})

	t.Run("A website can be configured (from-string)", func(t *testing.T) {
		runWithError(t, []string{"storage", "bucket", "website", "describe", bucket, "-o", "json"}, nil)

		website, err := os.ReadFile("testdata/storage/website.json")
		require.NoError(t, err)

		_ = run(t, []string{"storage", "bucket", "website", "configure", bucket, "--from-string", string(website)}, nil)

		var resp s3.GetBucketWebsiteOutput
		runJSON(t, []string{"storage", "bucket", "website", "describe", bucket, "-o", "json"}, nil, &resp)
		assert.NotNil(t, resp.IndexDocument)
		assert.NotNil(t, resp.IndexDocument.Suffix)
		assert.Equal(t, "index.html", *resp.IndexDocument.Suffix)
	})
}

func TestBucketLifecycle(t *testing.T) {
	sum := sha1.Sum([]byte(t.TempDir()))
	bucket := hex.EncodeToString(sum[:])

	_ = run(t, []string{"storage", "bucket", "create", "--bucket", bucket}, nil)
	defer func() {
		_ = run(t, []string{"storage", "bucket", "del", bucket, "-y"}, nil)
	}()

	t.Run("Lifecycle can be configured and disabled (from-file)", func(t *testing.T) {
		runWithError(t, []string{"storage", "bucket", "lifecycle", "describe", bucket, "-o", "json"}, nil)

		_ = run(t, []string{"storage", "bucket", "lifecycle", "configure", bucket, "--from-file", "testdata/storage/lifecycle.json"}, nil)

		var resp s3.GetBucketLifecycleConfigurationOutput
		runJSON(t, []string{"storage", "bucket", "lifecycle", "describe", bucket, "-o", "json"}, nil, &resp)
		assert.NotEmpty(t, resp.Rules)

		_ = run(t, []string{"storage", "bucket", "lifecycle", "disable", bucket}, nil)

		runWithError(t, []string{"storage", "bucket", "lifecycle", "describe", bucket, "-o", "json"}, nil)
	})

	t.Run("Lifecycle can be configured (from-string)", func(t *testing.T) {
		runWithError(t, []string{"storage", "bucket", "lifecycle", "describe", bucket, "-o", "json"}, nil)

		lifecycle, err := os.ReadFile("testdata/storage/lifecycle.json")
		require.NoError(t, err)

		_ = run(t, []string{"storage", "bucket", "lifecycle", "configure", bucket, "--from-string", string(lifecycle)}, nil)

		var resp s3.GetBucketLifecycleConfigurationOutput
		runJSON(t, []string{"storage", "bucket", "lifecycle", "describe", bucket, "-o", "json"}, nil, &resp)
		assert.NotEmpty(t, resp.Rules)
	})
}

func TestBucketObjectLock(t *testing.T) {
	t.Skip("This test creates non deletable buckets, it is disabled but kept to be runned manually")

	sum := sha1.Sum([]byte(t.TempDir()))
	bucket := hex.EncodeToString(sum[:])

	_ = run(t, []string{"storage", "bucket", "create", "--bucket", bucket, "--object-lock-enabled-for-bucket"}, nil)

	t.Run("Object lock can be configured", func(t *testing.T) {
		_ = run(t, []string{"storage", "bucket", "objectlock", "configure", bucket, "--from-file", "testdata/storage/objectlock.json"}, nil)

		var resp types.ObjectLockConfiguration
		runJSON(t, []string{"storage", "bucket", "objectlock", "describe", bucket, "-o", "json"}, nil, &resp)
		assert.Equal(t, types.ObjectLockEnabledEnabled, resp.ObjectLockEnabled)
	})

	t.Run("Retention can be configured on objects", func(t *testing.T) {
		object := "object.txt"
		path := file(t, object, hello)
		_ = run(t, []string{"storage", "object", "put", object, "--body", path, "--bucket", bucket}, nil)
		defer func() {
			_ = run(t, []string{"storage", "object", "del", object, "--bucket", bucket, "-y"}, nil)
		}()

		_ = run(t, []string{"storage", "object", "retention", "configure", object, "--retain-until", time.Now().AddDate(0, 0, 2).Format(time.RFC3339), "--bucket", bucket}, nil)
	})
}

func TestBucketACL(t *testing.T) {
	sum := sha1.Sum([]byte(t.TempDir()))
	bucket := hex.EncodeToString(sum[:])

	_ = run(t, []string{"storage", "bucket", "create", "--bucket", bucket}, nil)
	defer func() {
		_ = run(t, []string{"storage", "bucket", "del", bucket, "-y"}, nil)
	}()

	t.Run("ACL can be added (from-file)", func(t *testing.T) {
		var resp s3.GetBucketAclOutput
		runJSON(t, []string{"storage", "bucket", "acl", "describe", bucket, "-o", "json"}, nil, &resp)
		assert.NotEmpty(t, resp.Grants)
		before := len(resp.Grants)

		resp.Grants = append(resp.Grants, types.Grant{
			Grantee: &types.Grantee{
				Type: types.TypeGroup,
				URI:  new("http://acs.amazonaws.com/groups/global/AllUsers"),
			},
			Permission: types.PermissionRead,
		})
		file := filepath.Join(t.TempDir(), "acl.json")
		fd, err := os.Create(file)
		require.NoError(t, err)
		err = json.NewEncoder(fd).Encode(resp)
		require.NoError(t, err)

		_ = run(t, []string{"storage", "bucket", "acl", "configure", bucket, "--from-file", file}, nil)

		runJSON(t, []string{"storage", "bucket", "acl", "describe", bucket, "-o", "json"}, nil, &resp)
		assert.Len(t, resp.Grants, before+1)
	})

	t.Run("ACL can be added (from-string)", func(t *testing.T) {
		var resp s3.GetBucketAclOutput
		runJSON(t, []string{"storage", "bucket", "acl", "describe", bucket, "-o", "json"}, nil, &resp)
		assert.NotEmpty(t, resp.Grants)
		before := len(resp.Grants)

		resp.Grants = append(resp.Grants, types.Grant{
			Grantee: &types.Grantee{
				Type: types.TypeGroup,
				URI:  new("http://acs.amazonaws.com/groups/global/AllUsers"),
			},
			Permission: types.PermissionRead,
		})
		buf, err := json.Marshal(resp)
		require.NoError(t, err)

		_ = run(t, []string{"storage", "bucket", "acl", "configure", bucket, "--from-string", string(buf)}, nil)

		runJSON(t, []string{"storage", "bucket", "acl", "describe", bucket, "-o", "json"}, nil, &resp)
		assert.Len(t, resp.Grants, before+1)
	})
}

func TestObjectACL(t *testing.T) {
	sum := sha1.Sum([]byte(t.TempDir()))
	bucket := hex.EncodeToString(sum[:])

	_ = run(t, []string{"storage", "bucket", "create", "--bucket", bucket}, nil)
	defer func() {
		_ = run(t, []string{"storage", "bucket", "del", bucket, "-y"}, nil)
	}()

	object := "object.txt"
	path := file(t, object, hello)
	_ = run(t, []string{"storage", "object", "put", object, "--body", path, "--bucket", bucket}, nil)
	defer func() {
		_ = run(t, []string{"storage", "object", "del", object, "--bucket", bucket, "-y"}, nil)
	}()

	t.Run("ACL can be added (from-file)", func(t *testing.T) {
		var resp s3.GetObjectAclOutput
		runJSON(t, []string{"storage", "object", "acl", "describe", object, "--bucket", bucket, "-o", "json"}, nil, &resp)
		assert.NotEmpty(t, resp.Grants)
		before := len(resp.Grants)

		resp.Grants = append(resp.Grants, types.Grant{
			Grantee: &types.Grantee{
				Type: types.TypeGroup,
				URI:  new("http://acs.amazonaws.com/groups/global/AllUsers"),
			},
			Permission: types.PermissionRead,
		})
		file := filepath.Join(t.TempDir(), "acl.json")
		fd, err := os.Create(file)
		require.NoError(t, err)
		err = json.NewEncoder(fd).Encode(resp)
		require.NoError(t, err)

		_ = run(t, []string{"storage", "object", "acl", "configure", object, "--bucket", bucket, "--from-file", file}, nil)

		runJSON(t, []string{"storage", "object", "acl", "describe", object, "--bucket", bucket, "-o", "json"}, nil, &resp)
		assert.Len(t, resp.Grants, before+1)
	})

	t.Run("ACL can be added (from-string)", func(t *testing.T) {
		var resp s3.GetObjectAclOutput
		runJSON(t, []string{"storage", "object", "acl", "describe", object, "--bucket", bucket, "-o", "json"}, nil, &resp)
		assert.NotEmpty(t, resp.Grants)
		before := len(resp.Grants)

		resp.Grants = append(resp.Grants, types.Grant{
			Grantee: &types.Grantee{
				Type: types.TypeGroup,
				URI:  new("http://acs.amazonaws.com/groups/global/AllUsers"),
			},
			Permission: types.PermissionRead,
		})
		buf, err := json.Marshal(resp)
		require.NoError(t, err)

		_ = run(t, []string{"storage", "object", "acl", "configure", object, "--bucket", bucket, "--from-string", string(buf)}, nil)

		runJSON(t, []string{"storage", "object", "acl", "describe", object, "--bucket", bucket, "-o", "json"}, nil, &resp)
		assert.Len(t, resp.Grants, before+1)
	})
}

func TestObjectTagging(t *testing.T) {
	sum := sha1.Sum([]byte(t.TempDir()))
	bucket := hex.EncodeToString(sum[:])

	_ = run(t, []string{"storage", "bucket", "create", "--bucket", bucket}, nil)
	defer func() {
		_ = run(t, []string{"storage", "bucket", "del", bucket, "-y"}, nil)
	}()

	object := "object.txt"
	path := file(t, object, hello)
	_ = run(t, []string{"storage", "object", "put", object, "--body", path, "--bucket", bucket}, nil)
	defer func() {
		_ = run(t, []string{"storage", "object", "del", object, "--bucket", bucket, "-y"}, nil)
	}()

	t.Run("Tags can be added and removed (from-file)", func(t *testing.T) {
		var resp s3.GetObjectTaggingOutput
		runJSON(t, []string{"storage", "object", "tagging", "describe", object, "--bucket", bucket, "-o", "json"}, nil, &resp)
		assert.Empty(t, resp.TagSet)

		_ = run(t, []string{"storage", "object", "tagging", "configure", object, "--bucket", bucket, "--from-file", "testdata/storage/tagging.json"}, nil)

		runJSON(t, []string{"storage", "object", "tagging", "describe", object, "--bucket", bucket, "-o", "json"}, nil, &resp)
		assert.Equal(t, []types.Tag{{Key: new("key1"), Value: new("value1")}, {Key: new("key2"), Value: new("value2")}}, resp.TagSet)

		_ = run(t, []string{"storage", "object", "tagging", "delete", object, "--bucket", bucket}, nil)

		runJSON(t, []string{"storage", "object", "tagging", "describe", object, "--bucket", bucket, "-o", "json"}, nil, &resp)
		assert.Empty(t, resp.TagSet)
	})

	t.Run("Tags can be added and removed (from-string)", func(t *testing.T) {
		var resp s3.GetObjectTaggingOutput
		runJSON(t, []string{"storage", "object", "tagging", "describe", object, "--bucket", bucket, "-o", "json"}, nil, &resp)
		assert.Empty(t, resp.TagSet)

		tags, err := os.ReadFile("testdata/storage/tagging.json")
		require.NoError(t, err)

		_ = run(t, []string{"storage", "object", "tagging", "configure", object, "--bucket", bucket, "--from-string", string(tags)}, nil)

		runJSON(t, []string{"storage", "object", "tagging", "describe", object, "--bucket", bucket, "-o", "json"}, nil, &resp)
		assert.Equal(t, []types.Tag{{Key: new("key1"), Value: new("value1")}, {Key: new("key2"), Value: new("value2")}}, resp.TagSet)
	})
}

func TestObjectVersioning(t *testing.T) {
	sum := sha1.Sum([]byte(t.TempDir()))
	bucket := hex.EncodeToString(sum[:])

	_ = run(t, []string{"storage", "bucket", "create", "--bucket", bucket}, nil)
	defer func() {
		_ = run(t, []string{"storage", "bucket", "del", bucket, "-y"}, nil)
	}()

	_ = run(t, []string{"storage", "bucket", "versioning", "enable", bucket}, nil)

	object := "object-versioned.txt"
	path := file(t, object, hello)

	t.Run("Objects are versioned in a versioned bucket", func(t *testing.T) {
		var resp1, resp2 s3.PutObjectOutput
		runJSON(t, []string{"storage", "object", "put", object, "--body", path, "--bucket", bucket, "-o", "json"}, nil, &resp1)
		require.NotNil(t, resp1.VersionId)
		require.NotEmpty(t, *resp1.VersionId)
		defer func() {
			_ = run(t, []string{"storage", "object", "del", object, "--bucket", bucket, "--version-id", *resp1.VersionId, "-y"}, nil)
		}()

		runJSON(t, []string{"storage", "object", "put", object, "--body", path, "--bucket", bucket, "-o", "json"}, nil, &resp2)
		require.NotNil(t, resp2.VersionId)
		require.NotEmpty(t, *resp2.VersionId)
		defer func() {
			_ = run(t, []string{"storage", "object", "del", object, "--bucket", bucket, "--version-id", *resp2.VersionId, "-y"}, nil)
		}()
		assert.NotEqual(t, *resp1.VersionId, *resp2.VersionId)

		var respHead s3.HeadObjectOutput
		runJSON(t, []string{"storage", "object", "desc", object, "--bucket", bucket, "--version", *resp1.VersionId, "-o", "json"}, nil, &respHead)
		require.NotNil(t, respHead.VersionId)
		assert.Equal(t, *resp1.VersionId, *respHead.VersionId)

		var respLatest s3.HeadObjectOutput
		runJSON(t, []string{"storage", "object", "desc", object, "--bucket", bucket, "-o", "json"}, nil, &respLatest)
		require.NotNil(t, respLatest.VersionId)
		assert.Equal(t, *resp2.VersionId, *respLatest.VersionId)
	})
}

func TestPresign(t *testing.T) {
	sum := sha1.Sum([]byte(t.TempDir()))
	bucket := hex.EncodeToString(sum[:])

	_ = run(t, []string{"storage", "bucket", "create", "--bucket", bucket}, nil)
	defer func() {
		_ = run(t, []string{"storage", "bucket", "del", bucket, "-y"}, nil)
	}()

	t.Run("Presigning GetObject works", func(t *testing.T) {
		object := "GetObject.txt"
		path := file(t, object, hello)
		_ = run(t, []string{"storage", "object", "put", object, "--bucket", bucket, "--body", path, "--output", "json"}, nil)
		defer func() {
			_ = run(t, []string{"storage", "object", "del", object, "--bucket", bucket, "-y"}, nil)
		}()

		out := run(t, []string{"storage", "object", "presign", object, "--bucket", bucket, "--expires", "2s"}, nil)
		require.True(t, strings.HasPrefix(string(out), "http"))

		resp, err := http.Get(string(out)) //nolint
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		resp.Body.Close() //nolint

		time.Sleep(2 * time.Second)

		resp, err = http.Get(string(out)) //nolint
		require.NoError(t, err)
		assert.NotEqual(t, http.StatusOK, resp.StatusCode)
		resp.Body.Close() //nolint
	})

	t.Run("Presigning PutObject works", func(t *testing.T) {
		object := "PutObject.txt"
		out := run(t, []string{"storage", "object", "presign", object, "--bucket", bucket, "--expires", "2s", "--method", "PUT"}, nil)
		require.True(t, strings.HasPrefix(string(out), "http"))

		req, err := http.NewRequestWithContext(t.Context(), http.MethodPut, string(out), strings.NewReader(hello))
		require.NoError(t, err)
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		resp.Body.Close() //nolint
		defer func() {
			_ = run(t, []string{"storage", "object", "del", object, "--bucket", bucket, "-y"}, nil)
		}()

		res := run(t, []string{"storage", "object", "download", object, "--bucket", bucket}, nil)
		assert.Equal(t, hello, string(res))
	})

	t.Run("Presigning DeleteObject works", func(t *testing.T) {
		object := "DeleteObject.txt"
		path := file(t, object, hello)
		_ = run(t, []string{"storage", "object", "put", object, "--bucket", bucket, "--body", path, "--output", "json"}, nil)

		out := run(t, []string{"storage", "object", "presign", object, "--bucket", bucket, "--expires", "2s", "--method", "DELETE"}, nil)
		require.True(t, strings.HasPrefix(string(out), "http"))

		req, err := http.NewRequestWithContext(t.Context(), http.MethodDelete, string(out), nil)
		require.NoError(t, err)
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusNoContent, resp.StatusCode)
		resp.Body.Close() //nolint

		runWithError(t, []string{"storage", "object", "download", object, "--bucket", bucket}, nil)
	})
}
