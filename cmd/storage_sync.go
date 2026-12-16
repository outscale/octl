/*
SPDX-FileCopyrightText: 2026 Outscale SAS <opensource@outscale.com>

SPDX-License-Identifier: BSD-3-Clause
*/
package cmd

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/outscale/goutils/sdk/ptr"
	"github.com/outscale/octl/pkg/debug"
	"github.com/outscale/octl/pkg/messages"
	"github.com/outscale/osc-sdk-go/services/oos/v3"
	"github.com/samber/lo"
	"github.com/spf13/cobra"
)

var syncCmd = &cobra.Command{
	Use:   "sync objects",
	Short: "todo",
	Args:  cobra.ExactArgs(2),
	Run:   sync,
}

type object struct {
	path    string
	size    int64
	modTime time.Time
}

type syncAction int

const (
	cp syncAction = iota
	upload
	download
)

func sync(cmd *cobra.Command, args []string) {
	debug.Println(cmd.Name(), "from", args[0], "to", args[1])

	if yes, _ := cmd.Flags().GetBool("yes"); !yes {
	}

	ctx := cmd.Context()

	p := loadProfile(cmd)
	cl, err := oos.NewClient(ctx, p, awsOptions(cmd)...)
	if err != nil {
		messages.ExitErr(err)
	}

	src := args[0]
	dst := args[1]
	pageSize, _ := cmd.Flags().GetInt32("page-size")
	followSymlinks, _ := cmd.Flags().GetBool("follow-symlinks")
	deleteNonMatching, _ := cmd.Flags().GetBool("delete")
	sizeOnly, _ := cmd.Flags().GetBool("size-only")

	if src == dst {
		messages.Err("Unable to sync, source and destination should differ")
		return
	}

	dstBucket, dstPrefix, dstIsS3 := parseS3Path(dst)
	srcBucket, srcPrefix, srcIsS3 := parseS3Path(src)

	var syncAct syncAction
	switch {
	case !srcIsS3 && !dstIsS3:
		panic("local->local not possible")
	case !srcIsS3:
		syncAct = upload
	case !dstIsS3:
		syncAct = download
	default:
		syncAct = cp
	}

	var dstObjects map[string]object
	switch {
	case dstIsS3:
		dstObjects = fetchRemote(ctx, cl, dstBucket, dstPrefix, pageSize)
	default:
		_, err := os.Stat(dst)
		if errors.Is(err, fs.ErrNotExist) {
			err := os.MkdirAll(dst, 0o700)
			if err != nil {
				panic(err)
			}
		}

		dstObjects = fetchLocal(dst, followSymlinks)
	}

	var srcObjects map[string]object
	switch {
	case srcIsS3:
		srcObjects = fetchRemote(ctx, cl, srcBucket, srcPrefix, pageSize)
	default:
		fileInfo, err := os.Stat(src)
		if errors.Is(err, fs.ErrNotExist) {
			messages.Err("Unable to open source: %w", err)
			return
		}
		if err != nil {
			panic(err)
		}
		if !fileInfo.IsDir() {
			messages.Err("Source should be a directory: %w", err)
			return
		}

		srcObjects = fetchLocal(src, followSymlinks)
	}

	toSync := lo.PickBy(srcObjects, func(rel string, src object) bool {
		dst, exists := dstObjects[rel]
		if !exists {
			debug.Println("selecting: " + rel + ", missing at the destination")
			return true
		}

		selected := shouldSync(src, dst, sizeOnly)
		debug.Println(lo.Ternary(selected, "selecting:", "skipping:"), rel)

		return selected
	})
	if len(toSync) == 0 {
		messages.Success("Nothing to sync...")
		return
	}

	switch syncAct {
	case upload:
		uploader := oos.NewUploader(cl)

		for rel, obj := range toSync {
			key := dstPrefix + rel
			file, err := os.Open(obj.path)
			if err != nil {
				_ = file.Close()
				panic(err)
			}

			input := &s3.PutObjectInput{
				Body:   file,
				Bucket: &dstBucket,
				Key:    &key,
			}

			debug.Println("uploading: " + obj.path + " to " + "s3://" + dstBucket + "/" + key)

			output, err := uploader.Upload(ctx, input)
			_ = file.Close()
			switch {
			case err != nil:
				panic(err)
			case output == nil:
				panic(err)
			}
		}
		messages.Success("Upload complete")
	case download:
		root, err := os.OpenRoot(dst)
		if err != nil {
			panic(err)
		}
		defer root.Close()

		downloader := oos.NewDownloader(cl)

		for rel := range toSync {
			key := srcPrefix + rel
			name, err := filepath.Localize(rel)
			if err != nil {
				panic(fmt.Errorf("invalid local file name for key %q", key))
			}
			err = root.MkdirAll(filepath.Dir(name), 0o700)
			if err != nil {
				panic(err)
			}

			file, err := root.Create(name)
			if err != nil {
				_ = file.Close()
				panic(err)
			}

			input := &s3.GetObjectInput{
				Bucket: &srcBucket,
				Key:    &key,
			}

			debug.Println("downloading: s3://" + srcBucket + "/" + key + " to " + filepath.Join(dst, name))

			_, err = downloader.Download(ctx, file, input)
			_ = file.Close()
			if err != nil {
				panic(err)
			}
		}
		messages.Success("Download complete")
	case cp:
		for rel := range toSync {
			srcKey := srcPrefix + rel
			dstKey := dstPrefix + rel

			input := &s3.CopyObjectInput{
				CopySource: new(srcBucket + "/" + srcKey),
				Bucket:     &dstBucket,
				Key:        &dstKey,
			}

			debug.Println("copying: s3://" + srcBucket + "/" + srcKey + " to s3://" + dstBucket + "/" + dstKey)

			output, err := cl.CopyObject(ctx, input)
			switch {
			case err != nil:
				panic(err)
			case output == nil:
				panic(err)
			}
		}

		messages.Success("Copy complete")
	}
	if deleteNonMatching {
		toDelete := lo.PickBy(dstObjects, func(rel string, _ object) bool {
			_, exists := srcObjects[rel]
			return !exists
		})
		panic(toDelete)
	}
}

func parseS3Path(s string) (bucket, prefix string, ok bool) {
	rest, ok := strings.CutPrefix(s, "s3://")
	if !ok {
		return "", "", false
	}

	bucket, prefix, _ = strings.Cut(rest, "/")
	if bucket == "" {
		return "", "", false
	}

	// add trailing / to not match keys with the same prefix
	if prefix != "" && !strings.HasSuffix(prefix, "/") {
		prefix += "/"
	}

	return bucket, prefix, true
}

func fetchRemote(ctx context.Context, cl *oos.Client, bucket, prefix string, pageSize int32) map[string]object {
	debug.Println("listing bucket: " + bucket + lo.Ternary(prefix != "", ", with prefix: "+prefix, ""))

	objs := make(map[string]object)
	input := &s3.ListObjectsV2Input{
		Bucket:  &bucket,
		Prefix:  &prefix,
		MaxKeys: &pageSize,
	}

	paginator := s3.NewListObjectsV2Paginator(cl, input)
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			panic(err)
		}
		if len(page.Contents) == 0 {
			debug.Println("empty bucket: " + bucket)
		}

		for _, obj := range page.Contents {
			if strings.HasSuffix(*obj.Key, "/") {
				debug.Println("skipping directory marker: " + *obj.Key)
				continue
			}

			rel := strings.TrimPrefix(*obj.Key, prefix)
			debug.Println("remote key: " + *obj.Key + ", relative name: " + rel)
			objs[rel] = object{
				size:    ptr.From(obj.Size),
				modTime: ptr.From(obj.LastModified),
			}
		}
	}

	return objs
}

func fetchLocal(root string, followSymlinks bool) map[string]object {
	objs := make(map[string]object)

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&os.ModeSymlink != 0 {
			if !followSymlinks {
				debug.Println("symlink: " + path + ", skipping...")
				return nil
			}
			debug.Println("symlink: " + path)
		}

		if d.IsDir() {
			return nil
		}

		key, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel := filepath.ToSlash(key)
		debug.Println("local file: " + path + ", relative name: " + rel)

		meta, err := os.Stat(path)
		if err != nil {
			return err
		}

		objs[rel] = object{
			path:    path,
			size:    meta.Size(),
			modTime: meta.ModTime(),
		}

		return nil
	})
	if err != nil {
		panic(err)
	}

	return objs
}

func shouldSync(src, dst object, sizeOnly bool) bool {
	if src.size != dst.size {
		return true
	}

	return !sizeOnly && src.modTime.After(dst.modTime)
}
