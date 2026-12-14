// Ported from intervention/validation v4.7.0 (MIT).

// Package laravelvalidation adapts intervention/validation rules to
// [go.laravel.com/validation] for Laravel for Go forms.
//
// Add the constructors to a form's Rules method and use the framework's
// rule.Required for mandatory fields. Install [New] in laravel.Options.Packages
// to set HTTP validation messages, or use [WithContext] for standalone calls.
package laravelvalidation
