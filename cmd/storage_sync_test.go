/*
SPDX-FileCopyrightText: 2026 Outscale SAS <opensource@outscale.com>

SPDX-License-Identifier: BSD-3-Clause
*/
package cmd_test

import (
	"crypto/sha1"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/require"
)

func TestStorageSync(t *testing.T) {
	sum := sha1.Sum([]byte(t.TempDir()))
	bucket := hex.EncodeToString(sum[:])
	remote := "s3://" + bucket

	_ = run(t, []string{"storage", "bucket", "create", "--bucket", bucket}, nil)
	defer func() {
		_ = run(t, []string{"storage", "bucket", "teardown", bucket, "-y"}, nil)
	}()

	t.Run("upload and download keeps the local path", func(t *testing.T) {
		src := t.TempDir()
		fileIn(t, src, "one.txt", hello)
		fileIn(t, src, "nested/two.txt", "second")

		_ = run(t, []string{"storage", "sync", src, remote + "/files", "-y"}, nil)

		dst := filepath.Join(t.TempDir(), "download")
		_ = run(t, []string{"storage", "sync", remote + "/files/", dst, "--page-size", "1", "-y"}, nil)

		content, err := os.ReadFile(filepath.Join(dst, "one.txt"))
		require.NoError(t, err)
		require.Equal(t, hello, string(content))
		content, err = os.ReadFile(filepath.Join(dst, "nested", "two.txt"))
		require.NoError(t, err)
		require.Equal(t, "second", string(content))
	})
	t.Run("copy does not target multiple buckets with the same prefix", func(t *testing.T) {
		dst := bucket + "-copy"
		_ = run(t, []string{"storage", "bucket", "create", "--bucket", dst}, nil)
		defer func() {
			_ = run(t, []string{"storage", "bucket", "teardown", dst, "-y"}, nil)
		}()

		path := file(t, "object.txt", hello)
		_ = run(t, []string{"storage", "object", "put", "src/nested/object.txt", "--bucket", bucket, "--body", path}, nil)
		_ = run(t, []string{"storage", "object", "put", "src-other/object.txt", "--bucket", bucket, "--body", path}, nil)

		_ = run(t, []string{"storage", "sync", remote + "/src", "s3://" + dst, "-y"}, nil)

		var objects s3.ListObjectsV2Output
		runJSON(t, []string{"storage", "object", "list", "--bucket", dst, "-o", "json", "--raw"}, nil, &objects)
		require.Len(t, objects.Contents, 1)
		content := run(t, []string{"storage", "object", "download", "nested/object.txt", "--bucket", dst}, nil)
		require.Equal(t, hello, string(content))
	})
	t.Run("size-only skips newer files unless their size changes", func(t *testing.T) {
		src := t.TempDir()
		fileIn(t, src, "object.txt", "old")
		dst := remote + "/updates"
		download := []string{"storage", "object", "download", "updates/object.txt", "--bucket", bucket}
		_ = run(t, []string{"storage", "sync", src, dst, "-y"}, nil)

		// a newer file with the same size is ignored when using --size-only
		path := fileIn(t, src, "object.txt", "new")
		newer := time.Now().Add(time.Hour)
		require.NoError(t, os.Chtimes(path, newer, newer))
		_ = run(t, []string{"storage", "sync", src, dst, "--size-only", "-y"}, nil)
		require.Equal(t, "old", string(run(t, download, nil)))

		// by default without size-only, a newer file is synced
		_ = run(t, []string{"storage", "sync", src, dst, "-y"}, nil)
		require.Equal(t, "new", string(run(t, download, nil)))

		// a file in src with a different size is synced with --size-only
		fileIn(t, src, "object.txt", hello)
		_ = run(t, []string{"storage", "sync", src, dst, "--size-only", "-y"}, nil)
		require.Equal(t, hello, string(run(t, download, nil)))
	})
	t.Run("symlinks are followed", func(t *testing.T) {
		src := t.TempDir()
		require.NoError(t, os.Symlink(file(t, "target.txt", hello), filepath.Join(src, "link.txt")))

		_ = run(t, []string{"storage", "sync", src, remote + "/links", "-y"}, nil)
		runWithError(t, []string{"storage", "object", "describe", "links/link.txt", "--bucket", bucket}, nil)

		_ = run(t, []string{"storage", "sync", src, remote + "/links", "--follow-symlinks", "-y"}, nil)
		content := run(t, []string{"storage", "object", "download", "links/link.txt", "--bucket", bucket}, nil)
		require.Equal(t, hello, string(content))
	})
	t.Run("directory symlinks are followed", func(t *testing.T) {
		src := t.TempDir()
		docs := t.TempDir()
		other := t.TempDir()
		fileIn(t, src, "file.txt", "root")
		fileIn(t, docs, "file.txt", hello)
		fileIn(t, other, "file.txt", "second")
		// src/docs -> docs/, src/docs/sub -> other/
		require.NoError(t, os.Symlink(docs, filepath.Join(src, "docs")))
		require.NoError(t, os.Symlink(other, filepath.Join(docs, "sub")))

		_ = run(t, []string{"storage", "sync", src, remote + "/dir-links", "-y"}, nil)
		runWithError(t, []string{"storage", "object", "describe", "dir-links/docs/file.txt", "--bucket", bucket}, nil)
		runWithError(t, []string{"storage", "object", "describe", "dir-links/docs/sub/file.txt", "--bucket", bucket}, nil)

		_ = run(t, []string{"storage", "sync", src, remote + "/dir-links", "--follow-symlinks", "-y"}, nil)
		content := run(t, []string{"storage", "object", "download", "dir-links/file.txt", "--bucket", bucket}, nil)
		require.Equal(t, "root", string(content))
		content = run(t, []string{"storage", "object", "download", "dir-links/docs/file.txt", "--bucket", bucket}, nil)
		require.Equal(t, hello, string(content))
		content = run(t, []string{"storage", "object", "download", "dir-links/docs/sub/file.txt", "--bucket", bucket}, nil)
		require.Equal(t, "second", string(content))
	})
	t.Run("a symlinked source dir is followed", func(t *testing.T) {
		src := t.TempDir()
		fileIn(t, src, "nested/one.txt", hello)
		link := filepath.Join(t.TempDir(), "link")
		require.NoError(t, os.Symlink(src, link))

		_ = run(t, []string{"storage", "sync", link, remote + "/root-link", "--follow-symlinks", "-y"}, nil)

		content := run(t, []string{"storage", "object", "download", "root-link/nested/one.txt", "--bucket", bucket}, nil)
		require.Equal(t, hello, string(content))
	})
	t.Run("reject same bucket and local to local transfer", func(t *testing.T) {
		runWithError(t, []string{"storage", "sync", remote, remote, "-y"}, nil)
		runWithError(t, []string{"storage", "sync", t.TempDir(), t.TempDir(), "-y"}, nil)
	})
	t.Run("delete removes unmatched objects from the destination prefix", func(t *testing.T) {
		src := t.TempDir()
		fileIn(t, src, "keep.txt", hello)
		dst := remote + "/delete-upload"

		path := file(t, "file.txt", hello)
		_ = run(t, []string{"storage", "object", "put", "delete-upload/file.txt", "--bucket", bucket, "--body", path}, nil)
		_ = run(t, []string{"storage", "object", "put", "delete-upload-other/file.txt", "--bucket", bucket, "--body", path}, nil)

		_ = run(t, []string{"storage", "sync", src, dst, "-y"}, nil)
		_ = run(t, []string{"storage", "object", "describe", "delete-upload/file.txt", "--bucket", bucket}, nil)
		_ = run(t, []string{"storage", "object", "describe", "delete-upload-other/file.txt", "--bucket", bucket}, nil)
		_ = run(t, []string{"storage", "object", "describe", "delete-upload/keep.txt", "--bucket", bucket}, nil)

		// with --delete, only keep.txt and objects with non-matching prefix should be kept
		_ = run(t, []string{"storage", "sync", src, dst, "--delete", "-y"}, nil)

		_ = run(t, []string{"storage", "object", "describe", "delete-upload/keep.txt", "--bucket", bucket}, nil)
		_ = run(t, []string{"storage", "object", "describe", "delete-upload-other/file.txt", "--bucket", bucket}, nil)
		runWithError(t, []string{"storage", "object", "describe", "delete-upload/file.txt", "--bucket", bucket}, nil)
	})
	t.Run("delete removes unmatched local files", func(t *testing.T) {
		src := remote + "/delete-download"
		dst := t.TempDir()

		path := file(t, "keep.txt", hello)
		_ = run(t, []string{"storage", "object", "put", "delete-download/keep.txt", "--bucket", bucket, "--body", path}, nil)

		extra := fileIn(t, dst, "file.txt", hello)
		nested := fileIn(t, dst, "nested/file.txt", hello)

		_ = run(t, []string{"storage", "sync", src, dst, "-y"}, nil)

		require.FileExists(t, extra)
		require.FileExists(t, nested)

		// with --delete, only the src keep.txt should remain in the dst local folder
		_ = run(t, []string{"storage", "sync", src, dst, "--delete", "-y"}, nil)

		require.NoFileExists(t, extra)
		require.NoFileExists(t, nested)

		content, err := os.ReadFile(filepath.Join(dst, "keep.txt"))
		require.NoError(t, err)
		require.Equal(t, hello, string(content))
	})
	t.Run("delete removes unmatched objects when copying", func(t *testing.T) {
		src := remote + "/delete-src"
		dst := remote + "/delete-dst"

		path := file(t, "object.txt", hello)
		_ = run(t, []string{"storage", "object", "put", "delete-src/keep.txt", "--bucket", bucket, "--body", path}, nil)
		_ = run(t, []string{"storage", "object", "put", "delete-dst/file.txt", "--bucket", bucket, "--body", path}, nil)

		// --delete will clean the non-matching object with the same prefix, and keep if not same preix
		_ = run(t, []string{"storage", "sync", src, dst, "--delete", "-y"}, nil)

		_ = run(t, []string{"storage", "object", "describe", "delete-src/keep.txt", "--bucket", bucket}, nil)
		_ = run(t, []string{"storage", "object", "describe", "delete-dst/keep.txt", "--bucket", bucket}, nil)
		runWithError(t, []string{"storage", "object", "describe", "delete-dst/file.txt", "--bucket", bucket}, nil)
	})
}
