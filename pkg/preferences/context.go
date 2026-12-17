package preferences

import (
	"context"

	"github.com/outscale/octl/pkg/messages"
	"github.com/outscale/osc-sdk-go/v3/pkg/profile"
)

type preferenceKey struct{}

func FromContext(ctx context.Context) Preferences {
	p := ctx.Value(preferenceKey{})
	if p == nil {
		return Preferences{}
	}
	return p.(Preferences)
}

func ContextFromProfile(ctx context.Context, p *profile.Profile) context.Context {
	prefs, err := Get(p.Name)
	if err != nil {
		messages.Err(err.Error())
	}
	return context.WithValue(ctx, preferenceKey{}, prefs)
}
