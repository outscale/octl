/*
SPDX-FileCopyrightText: 2026 Outscale SAS <opensource@outscale.com>

SPDX-License-Identifier: BSD-3-Clause
*/
package cmd

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"reflect"

	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gabriel-vasile/mimetype"
	commandbuilder "github.com/outscale/octl/pkg/builder/command"
	"github.com/outscale/octl/pkg/config"
	"github.com/outscale/octl/pkg/messages"
	"github.com/outscale/octl/pkg/runner"
	"github.com/outscale/octl/pkg/sdk"
	"github.com/outscale/osc-sdk-go/services/oos/v3"
	"github.com/outscale/osc-sdk-go/v3/pkg/profile"
	"github.com/samber/lo"
	"github.com/spf13/cobra"
)

// storageCmd represents the kubecommand
var storageCmd = &cobra.Command{
	GroupID: "services",
	Use:     "storage",
	Short:   "OUTSCALE Object Storage (OOS) management",
	Aliases: []string{"oos"},
}

var presignCmd = &cobra.Command{
	// GroupID: "object",
	Use:   "presign key",
	Short: "Create a pre-signed URL",
	Args:  cobra.ExactArgs(1),
	Run:   runner.WithMultipleProfiles(presign),
}

func init() {
	rootCmd.AddCommand(storageCmd)
	b := commandbuilder.NewBuilder("storage", "")
	b.Build(storageCmd, callOOS)

	objectCmd, _ := lo.Find(storageCmd.Commands(), func(c *cobra.Command) bool { return c.Name() == "object" })
	objectCmd.AddCommand(presignCmd)
	presignCmd.Flags().String("bucket", "", "bucket")
	_ = presignCmd.MarkFlagRequired("bucket")
	presignCmd.Flags().Duration("expires", 0, "URL expiration (e.g. 30s, 1h)")
	presignCmd.Flags().String("method", http.MethodGet, "Method used to access the presigned URL (GET, PUT, DELETE)")
	_ = presignCmd.RegisterFlagCompletionFunc(
		"method",
		cobra.FixedCompletions([]cobra.Completion{http.MethodGet, http.MethodPut, http.MethodDelete}, cobra.ShellCompDirectiveDefault),
	)

	bucketCmd, _ := lo.Find(storageCmd.Commands(), func(c *cobra.Command) bool { return c.Name() == "bucket" })
	bucketCmd.AddCommand(bucketTeardownCmd)

	objectTeardownCmd.Flags().String("bucket", "", "bucket")
	_ = objectTeardownCmd.MarkFlagRequired("bucket")
	objectCmd.AddCommand(objectTeardownCmd)

	syncCmd.Flags().Bool("size-only", false, "Directs the command to only use file size, not last-modified time, to determine if a file should be copied")
	syncCmd.Flags().Bool("delete", false, "Removes files from the destination bucket that do not have counterparts in the source directory, ensuring that the destination exactly mirrors the source")
	syncCmd.Flags().Bool("follow-symlinks", false, "Follows symbolic links in the source directory, uploading the target content to the bucket under the symlink’s name, as OOS does not support symlinks")
	syncCmd.Flags().Int32("page-size", 1000, "Determines the number of requests made in a call to retrieve all objects")
	syncCmd.Flags().IntP("parallel", "p", 5, "Sets the maximum number of concurrent transfer operations during synchronization")
	storageCmd.AddCommand(syncCmd)

	storageCmd.PersistentFlags().Bool("no-auto-content-type", false, "Disable automatic content-type detection")
}

func callOOS(ctx context.Context, cmd *cobra.Command, args []string, p *profile.Profile) error {
	cl, err := oos.NewClient(ctx, p, sdk.AWSOptions(cmd)...)
	if err != nil {
		return err
	}
	var hooks []runner.Hook
	if noAuto, _ := cmd.Flags().GetBool("no-auto-content-type"); !noAuto {
		hooks = []runner.Hook{guessContentType}
	}
	return runner.Run[*oos.Client, oos.Error](ctx, cmd, args, cl, config.For("storage"), hooks...)
}

func presign(ctx context.Context, cmd *cobra.Command, args []string, p *profile.Profile) error {
	s3cl, err := oos.NewClient(ctx, p, sdk.AWSOptions(cmd)...)
	if err != nil {
		messages.ExitErr(err)
	}
	cl := oos.NewPresignClient(s3cl)
	if err != nil {
		messages.ExitErr(err)
	}
	dur, _ := cmd.Flags().GetDuration("expires")
	var opts []func(*s3.PresignOptions)
	if dur > 0 {
		opts = append(opts, s3.WithPresignExpires(dur))
	}
	key := args[0]
	bucket, _ := cmd.Flags().GetString("bucket")
	method, _ := cmd.Flags().GetString("method")
	var req *v4.PresignedHTTPRequest
	switch method {
	case http.MethodGet:
		req, err = cl.PresignGetObject(ctx, &s3.GetObjectInput{
			Key:    new(key),
			Bucket: new(bucket),
		}, opts...)
	case http.MethodPut:
		req, err = cl.PresignPutObject(ctx, &s3.PutObjectInput{
			Key:    new(key),
			Bucket: new(bucket),
		}, opts...)
	case http.MethodDelete:
		req, err = cl.PresignDeleteObject(ctx, &s3.DeleteObjectInput{
			Key:    new(key),
			Bucket: new(bucket),
		}, opts...)
	}
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(os.Stdout, req.URL)
	return err
}

const detectionBufferSize = 32 * 1024

func guessContentType(arg reflect.Value) {
	if !arg.CanInterface() {
		return
	}
	if po, ok := reflect.TypeAssert[*s3.PutObjectInput](arg); ok {
		if po.ContentType != nil && *po.ContentType != "" {
			return
		}
		seeker, ok := po.Body.(io.ReadSeeker)
		if !ok {
			messages.Info("cannot compute content-type")
			return
		}
		body, err := io.ReadAll(io.LimitReader(seeker, detectionBufferSize))
		if err != nil {
			_, _ = seeker.Seek(0, io.SeekStart) // in case something was read...
			messages.Info("cannot compute content-type: %v", err)
			return
		}
		_, err = seeker.Seek(0, io.SeekStart)
		if err != nil {
			messages.ExitErr(fmt.Errorf("cannot compute content-type: %w", err))
			return
		}
		mimetype.SetLimit(detectionBufferSize)
		mime := mimetype.Detect(body)
		messages.Info("Detected mime-type: %s", mime.String())
		po.ContentType = new(mime.String())
	}
}
