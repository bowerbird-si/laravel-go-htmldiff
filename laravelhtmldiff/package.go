package laravelhtmldiff

import (
	"context"
	"errors"
	"fmt"
	"slices"

	laravel "go.laravel.com"
)

// Differ is a concurrency-safe service for PHP's Diff::build. Construct it
// with [NewDiffer], [Config.Differ], or by registering [Package].
type Differ struct {
	config Config
}

// NewDiffer validates cfg and creates a service with its own copy of cfg.
func NewDiffer(cfg Config) (*Differ, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Differ{config: cfg.Clone()}, nil
}

// Config returns an independent copy of the service's Diff settings, or the
// zero Config on a nil receiver.
func (d *Differ) Config() Config {
	if d == nil {
		return Config{}
	}
	return d.config.Clone()
}

// Diff runs PHP's Diff::build equivalent with the service's settings. It is
// safe to call concurrently and returns an error on a nil receiver. Sanitize
// untrusted HTML before displaying the result.
func (d *Differ) Diff(oldHTML, newHTML string) (string, error) {
	if d == nil {
		return "", errors.New("laravelhtmldiff: differ is nil")
	}
	return d.config.Diff(oldHTML, newHTML)
}

// Package installs a shared [Differ] into a Laravel for Go application. The
// zero value uses [DefaultConfig] with environment overrides.
type Package struct {
	configure []func(cfg *Config)
}

// New returns a package to install in laravel.Options.Packages. Each non-nil
// callback runs in order after the HTMLDIFF_* environment has been read.
func New(configure ...func(cfg *Config)) *Package {
	return &Package{configure: slices.Clone(configure)}
}

// Register installs a validated [Differ] in app. Invalid environment or
// callback settings stop application startup.
func (p *Package) Register(app *laravel.Registrar) error {
	if p == nil {
		return errors.New("laravelhtmldiff: package is nil")
	}
	if app == nil {
		return errors.New("laravelhtmldiff: registrar is nil")
	}

	cfg := DefaultConfig()
	env := app.Env()
	if env == nil {
		return errors.New("laravelhtmldiff: registrar environment is nil")
	}
	cfg.readFrom(env)
	if err := env.Err(); err != nil {
		return fmt.Errorf("laravelhtmldiff: %w", err)
	}
	for _, change := range p.configure {
		if change != nil {
			change(&cfg)
		}
	}

	svc, err := cfg.Differ()
	if err != nil {
		return fmt.Errorf("laravelhtmldiff: %w", err)
	}
	app.Services(svc)
	return nil
}

// From returns the application's registered [Differ]. Like [laravel.ServicesOf],
// it panics if ctx has no application scope or the service is missing.
func From(ctx context.Context) *Differ {
	return laravel.ServicesOf[*Differ](ctx)
}

// ConfigFrom returns an independent copy of the application's Diff settings.
// It requires the same application context as [From].
func ConfigFrom(ctx context.Context) Config {
	return From(ctx).Config()
}

// Diff runs PHP's Diff::build equivalent using the service from [From].
// Sanitize untrusted HTML before displaying the result.
func Diff(ctx context.Context, oldHTML, newHTML string) (string, error) {
	return From(ctx).Diff(oldHTML, newHTML)
}
