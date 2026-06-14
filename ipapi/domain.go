package ipapi

import (
	"context"
	"strings"
	"time"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

// domain.go exposes ipapi as a kit Domain driver.
//
// A multi-domain host (ant) enables it with a single blank import:
//
//	import _ "github.com/tamnd/ipapi-cli/ipapi"
//
// The same Domain also builds the standalone ipapi binary (see cli.NewApp).
func init() { kit.Register(Domain{}) }

// Domain is the ipapi driver.
type Domain struct{}

// Info describes the scheme, the hostnames a pasted link is matched against,
// and the identity reused for the binary's help and version.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "ipapi",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "ipapi",
			Short:  "IP geolocation via ip-api.com (no API key required)",
			Long: `ipapi looks up geolocation data for IP addresses via ip-api.com.
No API key required. Free tier limited to 45 requests per minute.`,
			Site: Host,
			Repo: "https://github.com/tamnd/ipapi-cli",
		},
	}
}

// Register installs the client factory and every operation onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	// lookup: geolocation for an IP address (single record, optional arg)
	kit.Handle(app, kit.OpMeta{
		Name:    "lookup",
		Group:   "read",
		Single:  true,
		Summary: "Look up geolocation data for an IP address (omit to look up your own IP)",
		Args:    []kit.Arg{{Name: "ip", Help: "IPv4 or IPv6 address (optional; omit to look up your own IP)", Optional: true}},
	}, lookupOp)

	// batch: geolocation for multiple IPs in one POST call
	kit.Handle(app, kit.OpMeta{
		Name:    "batch",
		Group:   "read",
		Summary: "Look up geolocation data for multiple IPs in a single batch request",
		Args:    []kit.Arg{{Name: "ips", Help: "comma-separated IPv4 or IPv6 addresses"}},
	}, batchOp)
}

// newClient builds the client from host-resolved config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := DefaultConfig()
	if cfg.UserAgent != "" {
		c.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		c.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.Timeout = cfg.Timeout
	}
	return NewClient(c), nil
}

// --- inputs ---

type lookupInput struct {
	IP     string        `kit:"arg,optional" help:"IPv4 or IPv6 address (optional; omit to look up your own IP)"`
	Delay  time.Duration `kit:"flag,inherit" help:"minimum spacing between requests"`
	Client *Client       `kit:"inject"`
}

type batchInput struct {
	IPs    string        `kit:"arg" help:"comma-separated IP addresses"`
	Delay  time.Duration `kit:"flag,inherit" help:"minimum spacing between requests"`
	Client *Client       `kit:"inject"`
}

// --- handlers ---

func lookupOp(ctx context.Context, in lookupInput, emit func(IPInfo) error) error {
	info, err := in.Client.Lookup(ctx, in.IP)
	if err != nil {
		return mapErr(err)
	}
	return emit(info)
}

func batchOp(ctx context.Context, in batchInput, emit func(IPInfo) error) error {
	parts := strings.Split(in.IPs, ",")
	ips := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			ips = append(ips, s)
		}
	}
	if len(ips) == 0 {
		return errs.Usage("at least one IP address is required")
	}
	results, err := in.Client.Batch(ctx, ips)
	if err != nil {
		return mapErr(err)
	}
	for _, info := range results {
		if err := emit(info); err != nil {
			return err
		}
	}
	return nil
}

// --- Resolver ---

// Classify turns an input into the canonical (type, id).
func (Domain) Classify(input string) (uriType, id string, err error) {
	if input == "" {
		return "", "", errs.Usage("empty ipapi reference")
	}
	return "ip", input, nil
}

// Locate returns the live http URL for a (type, id).
func (Domain) Locate(uriType, id string) (string, error) {
	switch uriType {
	case "ip":
		return "http://ip-api.com/json/" + id, nil
	default:
		return "", errs.Usage("ipapi has no resource type %q", uriType)
	}
}

// mapErr converts a library error into the kit error kind.
func mapErr(err error) error {
	return err
}
