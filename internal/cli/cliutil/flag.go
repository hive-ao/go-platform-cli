// @author Seok Kyun. Choi.
// @since 2026-07-02
package cliutil

import "github.com/spf13/pflag"

// OverrideString returns the flag value when explicitly set, otherwise base.
// Used by "create"-style commands where every field always has a concrete
// value (config default or override).
func OverrideString(flags *pflag.FlagSet, name, base string) string {
	if flags.Changed(name) {
		v, _ := flags.GetString(name)
		return v
	}
	return base
}

// OverrideBool returns the flag value when explicitly set, otherwise base.
func OverrideBool(flags *pflag.FlagSet, name string, base bool) bool {
	if flags.Changed(name) {
		v, _ := flags.GetBool(name)
		return v
	}
	return base
}

// OverrideInt returns the flag value when explicitly set, otherwise base.
func OverrideInt(flags *pflag.FlagSet, name string, base int) int {
	if flags.Changed(name) {
		v, _ := flags.GetInt(name)
		return v
	}
	return base
}

// OptionalString returns a pointer to the flag value only when explicitly
// set. Used by "update"-style commands so unset flags leave the existing
// GitLab value untouched instead of being overwritten with a zero value.
func OptionalString(flags *pflag.FlagSet, name string) *string {
	if !flags.Changed(name) {
		return nil
	}
	v, _ := flags.GetString(name)
	return &v
}

// OptionalBool returns a pointer to the flag value only when explicitly set.
func OptionalBool(flags *pflag.FlagSet, name string) *bool {
	if !flags.Changed(name) {
		return nil
	}
	v, _ := flags.GetBool(name)
	return &v
}

// OptionalInt returns a pointer to the flag value only when explicitly set.
func OptionalInt(flags *pflag.FlagSet, name string) *int {
	if !flags.Changed(name) {
		return nil
	}
	v, _ := flags.GetInt(name)
	return &v
}

// OptionalStringSlice returns a pointer to the flag value only when
// explicitly set.
func OptionalStringSlice(flags *pflag.FlagSet, name string) *[]string {
	if !flags.Changed(name) {
		return nil
	}
	v, _ := flags.GetStringSlice(name)
	return &v
}
