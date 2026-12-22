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
	"slices"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/outscale/goutils/sdk/ptr"
	"github.com/outscale/octl/pkg/debug"
	"github.com/outscale/octl/pkg/messages"
	"github.com/outscale/octl/pkg/progress"
	"github.com/outscale/octl/pkg/runner"
	"github.com/outscale/octl/pkg/sdk"
	"github.com/outscale/osc-sdk-go/services/oos/v3"
	"github.com/outscale/osc-sdk-go/v3/pkg/profile"
	"github.com/samber/lo"
	"github.com/spf13/cobra"
	"golang.org/x/sync/errgroup"
)

var syncCmd = &cobra.Command{
	Use:   "sync source destination",
	Short: "Synchronize files between local directories and OOS buckets, or between OOS buckets.",
	Args:  cobra.ExactArgs(2),
	Run:   runner.WithSingleProfile(sync),
}

type syncAction string

const (
	upload   syncAction = "Uploading"
	download syncAction = "Downloading"
	cp       syncAction = "Copying"
)

type object struct {
	path    string
	size    int64
	modTime time.Time
}

func sync(ctx context.Context, cmd *cobra.Command, args []string, p *profile.Profile) error {
	debug.Println(cmd.Name(), "from", args[0], "to", args[1])

	cl, err := oos.NewClient(ctx, p, sdk.AWSOptions(cmd)...)
	if err != nil {
		return err
	}

	src := args[0]
	dst := args[1]
	pageSize, _ := cmd.Flags().GetInt32("page-size")
	followSymlinks, _ := cmd.Flags().GetBool("follow-symlinks")
	deleteNonMatching, _ := cmd.Flags().GetBool("delete")
	sizeOnly, _ := cmd.Flags().GetBool("size-only")

	groupLimit, _ := cmd.Flags().GetInt("parallel")
	if groupLimit < 1 {
		return errors.New("--parallel must be greater than 0")
	}

	if src == dst {
		return errors.New("source and destination must differ")
	}

	dstBucket, dstPrefix, dstIsS3 := parseS3Path(dst)
	srcBucket, srcPrefix, srcIsS3 := parseS3Path(src)

	var syncAct syncAction
	switch {
	case !srcIsS3 && !dstIsS3:
		return errors.New("sync command does not allow local to local transfer")
	case !srcIsS3:
		syncAct = upload
	case !dstIsS3:
		syncAct = download
	default:
		syncAct = cp
		if srcBucket == dstBucket &&
			(strings.HasPrefix(srcPrefix, dstPrefix) || strings.HasPrefix(dstPrefix, srcPrefix)) {
			return errors.New("source and destination prefixes must not overlap")
		}
	}

	srcObjects := make(map[string]object)
	dstObjects := make(map[string]object)
	groupGet, ctxGroup := errgroup.WithContext(ctx)
	groupGet.Go(func() error {
		if dstIsS3 {
			return fetchRemote(ctxGroup, cl, dstBucket, dstPrefix, dstObjects, pageSize)
		}

		err := os.MkdirAll(dst, 0o700)
		if err != nil {
			return err
		}

		return fetchLocal(dst, dstObjects, followSymlinks)
	})

	groupGet.Go(func() error {
		if srcIsS3 {
			return fetchRemote(ctxGroup, cl, srcBucket, srcPrefix, srcObjects, pageSize)
		}

		fileInfo, err := os.Stat(src)
		if err != nil {
			return err
		}

		if !fileInfo.IsDir() {
			return fmt.Errorf("source %q must be a directory", src)
		}

		return fetchLocal(src, srcObjects, followSymlinks)
	})
	err = groupGet.Wait()
	if err != nil {
		return err
	}

	toSync := lo.PickBy(srcObjects, func(rel string, src object) bool {
		dst, exists := dstObjects[rel]
		if !exists {
			debug.Println("selected to sync: " + rel + ", missing at the destination")
			return true
		}

		selected := shouldSync(src, dst, sizeOnly)
		debug.Println(lo.Ternary(selected, "selected to sync:", "skipped to sync:"), rel)

		return selected
	})
	var toDelete map[string]object
	if deleteNonMatching {
		toDelete = lo.PickBy(dstObjects, func(rel string, _ object) bool {
			_, exists := srcObjects[rel]
			debug.Println(lo.Ternary(!exists, "selected to delete:", "skipped to delete:"), rel)
			return !exists
		})
	}
	if len(toSync) == 0 && len(toDelete) == 0 {
		messages.Success("Nothing to sync...")
		return nil
	}

	unit := lo.Ternary(dstIsS3, "objects", "files")
	if yes, _ := cmd.Flags().GetBool("yes"); !yes {
		details := fmt.Sprintf("%s %d %s", strings.ToLower(string(syncAct)), len(toSync), unit)
		if deleteNonMatching {
			details += fmt.Sprintf(", deleting %d %s", len(toDelete), unit)
		}

		if !messages.Prompt(ctx, fmt.Sprintf("Are you sure you want to proceed with the sync (%s) ?", details)) {
			return nil
		}
	}

	if len(toSync) > 0 {
		err = progress.Run(ctx, len(toSync), func(ctx context.Context, p *progress.Updater) error {
			switch syncAct {
			case upload:
				return syncUpload(ctx, cl, dstBucket, dstPrefix, toSync, groupLimit, p)
			case download:
				return syncDownload(ctx, cl, srcBucket, srcPrefix, dst, toSync, groupLimit, p)
			case cp:
				return syncCopy(ctx, cl, srcBucket, srcPrefix, dstBucket, dstPrefix, toSync, groupLimit, p)
			default:
				return nil
			}
		}, progress.WithTitle(string(syncAct)), progress.WithCount(unit))
		if err != nil {
			return err
		}
	}

	if len(toDelete) > 0 {
		err = progress.Run(ctx, len(toDelete), func(ctx context.Context, p *progress.Updater) error {
			if dstIsS3 {
				return syncDeleteRemote(ctx, cl, dstBucket, dstPrefix, toDelete, p)
			}

			return syncDeleteLocal(ctx, dst, toDelete, p)
		}, progress.WithTitle("Deleting"), progress.WithCount(unit))
		if err != nil {
			return err
		}
	}

	messages.Success("Sync complete!")

	return nil
}

func syncDeleteRemote(ctx context.Context, cl *oos.Client, bucket, prefix string, objects map[string]object, p *progress.Updater) error {
	ids := lo.MapToSlice(objects, func(rel string, _ object) s3types.ObjectIdentifier {
		return s3types.ObjectIdentifier{
			Key: new(prefix + rel),
		}
	})

	for batch := range slices.Chunk(ids, int(objectDeleteBatchSize)) {
		err := deleteObjectsBatch(ctx, cl, bucket, batch)
		if err != nil {
			return err
		}

		p.Add(len(batch))
	}

	return nil
}

func syncDeleteLocal(ctx context.Context, dst string, objects map[string]object, p *progress.Updater) error {
	root, err := os.OpenRoot(dst)
	if err != nil {
		return err
	}
	defer root.Close() //nolint:errcheck

	for rel := range objects {
		name, err := filepath.Localize(rel)
		if err != nil {
			return fmt.Errorf("invalid local file name %q: %w", rel, err)
		}

		debug.Println("deleting: " + filepath.Join(dst, name))
		err = root.Remove(name)
		if err != nil {
			return fmt.Errorf("delete %q: %w", name, err)
		}

		p.Inc()
	}

	return nil
}

func syncUpload(ctx context.Context, cl *oos.Client, bucket, prefix string, objects map[string]object, groupLimit int, p *progress.Updater) error {
	uploader := oos.NewUploader(cl)
	group, groupCtx := errgroup.WithContext(ctx)
	group.SetLimit(groupLimit)

	for rel, obj := range objects {
		group.Go(func() error {
			if err := groupCtx.Err(); err != nil {
				return err
			}

			key := prefix + rel
			file, err := os.Open(obj.path)
			if err != nil {
				return err
			}
			defer file.Close() //nolint:errcheck

			done := p.Track(key)
			defer done()

			debug.Println("uploading: " + obj.path + " to s3://" + bucket + "/" + key)
			_, err = uploader.Upload(groupCtx, &s3.PutObjectInput{
				Body:   file,
				Bucket: &bucket,
				Key:    &key,
			})
			if err != nil {
				return fmt.Errorf("upload %q: %w", key, err)
			}
			p.Inc()

			return nil
		})
	}

	return group.Wait()
}

func syncDownload(ctx context.Context, cl *oos.Client, bucket, prefix, dst string, objects map[string]object, groupLimit int, p *progress.Updater) error {
	root, err := os.OpenRoot(dst)
	if err != nil {
		return err
	}
	defer root.Close() //nolint:errcheck

	downloader := oos.NewDownloader(cl)
	group, groupCtx := errgroup.WithContext(ctx)
	group.SetLimit(groupLimit)

	for rel := range objects {
		group.Go(func() error {
			if err := groupCtx.Err(); err != nil {
				return err
			}

			key := prefix + rel
			name, err := filepath.Localize(rel)
			if err != nil {
				return fmt.Errorf("invalid local file name for key %q: %w", key, err)
			}
			err = root.MkdirAll(filepath.Dir(name), 0o700)
			if err != nil {
				return err
			}
			file, err := root.Create(name)
			if err != nil {
				return err
			}

			done := p.Track(key)
			defer done()

			debug.Println("downloading: s3://" + bucket + "/" + key + " to " + filepath.Join(dst, name))
			_, err = downloader.Download(groupCtx, file, &s3.GetObjectInput{
				Bucket: &bucket,
				Key:    &key,
			})
			closeErr := file.Close()
			if err != nil {
				return fmt.Errorf("download %q: %w", key, err)
			}
			if closeErr != nil {
				return closeErr
			}

			// TODO REMOVE
			time.Sleep(10 * time.Second)

			p.Inc()

			return nil
		})
	}

	return group.Wait()
}

func syncCopy(ctx context.Context, cl *oos.Client, srcBucket, srcPrefix, dstBucket, dstPrefix string, objects map[string]object, groupLimit int, p *progress.Updater) error {
	group, groupCtx := errgroup.WithContext(ctx)
	group.SetLimit(groupLimit)

	for rel := range objects {
		group.Go(func() error {
			if err := groupCtx.Err(); err != nil {
				return err
			}

			srcKey := srcPrefix + rel
			dstKey := dstPrefix + rel

			done := p.Track(srcKey)
			defer done()

			debug.Println("copying: s3://" + srcBucket + "/" + srcKey + " to s3://" + dstBucket + "/" + dstKey)
			_, err := cl.CopyObject(groupCtx, &s3.CopyObjectInput{
				CopySource: new(srcBucket + "/" + srcKey),
				Bucket:     &dstBucket,
				Key:        &dstKey,
			})
			if err != nil {
				return fmt.Errorf("copy %q to %q: %w", srcKey, dstKey, err)
			}

			p.Inc()

			return nil
		})
	}

	return group.Wait()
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

func fetchRemote(ctx context.Context, cl *oos.Client, bucket, prefix string, objs map[string]object, pageSize int32) error {
	debug.Println("listing bucket: " + bucket + lo.Ternary(prefix != "", ", with prefix: "+prefix, ""))

	input := &s3.ListObjectsV2Input{
		Bucket:  &bucket,
		Prefix:  &prefix,
		MaxKeys: &pageSize,
	}

	paginator := s3.NewListObjectsV2Paginator(cl, input)
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return err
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

	return nil
}

func fetchLocal(root string, objs map[string]object, followSymlinks bool) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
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
}

func shouldSync(src, dst object, sizeOnly bool) bool {
	if src.size != dst.size {
		return true
	}

	return !sizeOnly && src.modTime.After(dst.modTime)
}
