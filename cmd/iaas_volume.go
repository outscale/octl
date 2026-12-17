package cmd

import (
	"context"
	"strings"

	"github.com/outscale/goutils/sdk/ptr"
	"github.com/outscale/octl/pkg/messages"
	"github.com/outscale/octl/pkg/sdk"
	"github.com/outscale/osc-sdk-go/services/metadata/v3"
	"github.com/outscale/osc-sdk-go/services/osc/v3"
	"github.com/samber/lo"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func deviceToVolumeID(ctx context.Context, cmd *cobra.Command, cl *osc.Client) error {
	if err := doDeviceToVolumeID(ctx, cmd, cl); err != nil {
		return err
	}
	return doDevicesToVolumeIDs(ctx, cmd, cl)
}

func doDeviceToVolumeID(ctx context.Context, cmd *cobra.Command, cl *osc.Client) error {
	f := cmd.Flag("VolumeId")
	if f == nil {
		return nil
	}
	dev := f.Value.String()
	if !strings.HasPrefix(dev, "/dev/") {
		return nil
	}
	cm, err := metadata.NewClient(sdk.SDKOptions(cmd)...)
	if err != nil {
		messages.ExitErr(err)
	}
	vols, err := fetchVolumeIDs(ctx, cm, cl, dev)
	switch {
	case err != nil:
		return err
	case len(vols) > 0:
		_ = f.Value.Set(vols[0])
	}
	return nil
}

func doDevicesToVolumeIDs(ctx context.Context, cmd *cobra.Command, cl *osc.Client) error {
	f := cmd.Flag("Filters.VolumeIds")
	if f == nil {
		return nil
	}
	fs, ok := f.Value.(pflag.SliceValue)
	if !ok {
		return nil
	}
	devs := lo.Filter(fs.GetSlice(), func(dev string, _ int) bool {
		return strings.HasPrefix(dev, "/dev/")
	})
	if len(devs) == 0 {
		return nil
	}
	cm, err := metadata.NewClient(sdk.SDKOptions(cmd)...)
	if err != nil {
		messages.ExitErr(err)
	}
	vols, err := fetchVolumeIDs(ctx, cm, cl, devs...)
	switch {
	case err != nil:
		return err
	case len(vols) > 0:
		keep := lo.Filter(fs.GetSlice(), func(dev string, _ int) bool {
			return !strings.HasPrefix(dev, "/dev/")
		})
		keep = append(keep, vols...)
		_ = fs.Replace(keep)
	}
	return nil
}

func fetchVolumeIDs(ctx context.Context, cm *metadata.Client, cl *osc.Client, devs ...string) ([]string, error) {
	vm, err := cm.GetInstanceID(ctx)
	if err != nil {
		return nil, err
	}
	messages.Info("Fetching device(s) %s from instance %s", strings.Join(devs, ", "), vm)
	resp, err := cl.ReadVolumes(ctx, osc.ReadVolumesRequest{
		Filters: &osc.FiltersVolume{
			LinkVolumeDeviceNames: &devs,
			LinkVolumeVmIds:       &[]string{vm},
		},
	})
	switch {
	case err != nil:
		return nil, err
	case len(ptr.From(resp.Volumes)) > 0:
		vols := lo.Map(*resp.Volumes, func(v osc.Volume, _ int) string {
			return v.VolumeId
		})
		messages.Info("Using volume ID(s) %s", strings.Join(vols, ", "))
		return vols, nil
	default:
		return nil, nil
	}
}
