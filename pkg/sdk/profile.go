package sdk

import (
	"github.com/outscale/osc-sdk-go/v3/pkg/profile"
	"github.com/samber/lo"
	"github.com/spf13/cobra"
)

func LoadProfile(cmd *cobra.Command) ([]*profile.Profile, []profile.Explanation, error) {
	path, _ := cmd.Flags().GetString("config")
	all, _ := cmd.Flags().GetBool("all-profiles")
	profs, _ := cmd.Flags().GetStringSlice("profile")
	switch {
	case all:
		o := profile.NewOptions()
		if path != "" {
			o.FilePath = &path
		}
		cf, err := profile.LoadConfigFile(o)
		if err != nil {
			return nil, nil, err
		}
		ps, err := cf.ListProfiles()
		if err != nil {
			return nil, nil, err
		}
		profs = lo.Map(ps, func(p profile.Profile, _ int) string { return p.Name })
	case len(profs) == 0:
		profs = []string{""}
	}
	ps := make([]*profile.Profile, 0, len(profs))
	exps := make([]profile.Explanation, 0, len(profs))
	for _, prof := range profs {
		var exp profile.Explanation
		p, err := profile.NewWith(func(o *profile.Options) error {
			if path != "" {
				o.FilePath = &path
			}
			if prof != "" {
				o.ProfileName = &prof
			}
			return nil
		}, profile.ExplainTo(&exp))
		if err != nil {
			return nil, nil, err
		}
		ps = append(ps, p)
		exps = append(exps, exp)
	}
	return ps, exps, nil
}
