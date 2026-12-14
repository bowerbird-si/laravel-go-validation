package laravelvalidation

import (
	"context"
	"maps"
	"slices"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/web"
)

// Package installs HTTP validation message settings. PHP equivalent:
// Intervention\Validation\Laravel\ValidationServiceProvider.
// For example, install New(WithLocale("de")) in laravel.Options.Packages.
type Package struct {
	settings settings
}

var _ laravel.Package = Package{}

type settings struct {
	locale   string
	messages map[string]string
}

type settingsKey uint8

const (
	packageKey settingsKey = iota
	overrideKey
)

// Option configures [New] or [WithContext]. For example, WithLocale("de")
// selects the German PHP message catalog.
type Option interface {
	apply(*settings)
}

type optionFunc func(*settings)

func (f optionFunc) apply(s *settings) { f(s) }

// WithLocale selects the default locale for PHP's AbstractRule::message().
// For example, WithLocale("de") selects the German translations.
func WithLocale(locale string) Option {
	return optionFunc(func(s *settings) { s.locale = locale })
}

// WithMessages sets custom templates by case-insensitive PHP rule short name,
// using PHP's Laravel validator custom-message convention. The input map is
// copied when this option is made. Empty templates use the usual fallback.
// For example, WithMessages(map[string]string{"IBAN": "Check the :attribute."})
// overrides the IBAN translation.
func WithMessages(messages map[string]string) Option {
	normalized := make(map[string]string, len(messages))
	for _, name := range slices.Sorted(maps.Keys(messages)) {
		normalized[strings.ToLower(name)] = messages[name]
	}
	return optionFunc(func(s *settings) { s.messages = normalized })
}

// New constructs a package to install in laravel.Options.Packages, like PHP's
// Intervention\Validation\Laravel\ValidationServiceProvider.
// For example, New(WithLocale("de")) installs German HTTP validation messages.
func New(opts ...Option) Package {
	var p Package
	applyOptions(&p.settings, opts)
	return p
}

// Register attaches the package's message settings to request contexts.
// It is called by Laravel during application setup, like PHP's
// ValidationServiceProvider::register() when the provider is installed.
func (p Package) Register(app *laravel.Registrar) error {
	app.Middleware(func(m *laravel.Middleware) {
		m.Global.Append(web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
			ctx := context.WithValue(r.Context(), packageKey, p.settings)
			return next(r.WithContext(ctx))
		}))
	})
	return nil
}

// WithContext returns a context with message settings for standalone
// validation. Settings supplied here take precedence over package settings.
// For example, validate a form with validation.Validate(WithContext(ctx,
// WithLocale("de")), &form).
func WithContext(ctx context.Context, opts ...Option) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	override, _ := ctx.Value(overrideKey).(settings)
	applyOptions(&override, opts)
	return context.WithValue(ctx, overrideKey, override)
}

func applyOptions(s *settings, opts []Option) {
	for _, opt := range opts {
		if opt != nil {
			opt.apply(s)
		}
	}
}
