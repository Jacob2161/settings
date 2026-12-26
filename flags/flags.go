// Package flags makes the flags of a Cobra program follow the formats of package settings.
package flags

import (
	"reflect"
	"strconv"

	"github.com/jacob2161/settings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// Apply makes the on/off and duration flags of root and its subcommands use [settings.ParseBool]
// and [settings.ParseDuration]. Call it once all commands and flags are registered, right before
// executing root. Defaults, bare flags such as --watch and accessors such as GetBool keep
// working. Calling it again changes nothing.
//
// Apply covers the flags registered with pflag's Bool and Duration functions, including global
// flags that Cobra already merged into a command. Flags with their own [pflag.Value] and lists
// such as BoolSlice keep the format they had. So does everything Cobra adds only while it
// executes, which is normally its help, version and completion flags and a command given to
// SetHelpCommand. Help shows the default of a duration flag even when it is 0s, which pflag
// otherwise leaves out.
//
// The error for a bad flag quotes its text, because pflag adds it.
func Apply(root *cobra.Command) {
	// Don't add Cobra's own flags here to cover them too. When they exist this early, Cobra can
	// run the subcommand in "orders --help import" instead of showing help.
	root.PersistentFlags().VisitAll(applyFormat)
	root.Flags().VisitAll(applyFormat)
	for _, command := range root.Commands() {
		Apply(command)
	}
}

// onOffType and durationType are the unexported types behind pflag's own flags.
var onOffType, durationType = func() (reflect.Type, reflect.Type) {
	stock := pflag.NewFlagSet("", pflag.ContinueOnError)
	stock.Bool("bool", false, "")
	stock.Duration("duration", 0, "")
	return reflect.TypeOf(stock.Lookup("bool").Value),
		reflect.TypeOf(stock.Lookup("duration").Value)
}()

// applyFormat replaces how one flag reads its text when pflag made it for a bool or a duration.
func applyFormat(flag *pflag.Flag) {
	switch reflect.TypeOf(flag.Value) {
	case onOffType:
		flag.Value = &onOff{flag.Value}
	case durationType:
		flag.Value = &duration{flag.Value}
	}
}

// onOff reads the text for an existing on/off flag.
type onOff struct {
	pflag.Value
}

// Set accepts every spelling that settings.ParseBool does.
func (o *onOff) Set(text string) error {
	enabled, err := settings.ParseBool(text)
	if err != nil {
		return err
	}
	return o.Value.Set(strconv.FormatBool(enabled))
}

// String also works without a flag, which the standard flag package relies on for help.
func (o *onOff) String() string {
	if o.Value == nil {
		return "false"
	}
	return o.Value.String()
}

// IsBoolFlag lets pflag treat the flag as one that has no argument.
func (o *onOff) IsBoolFlag() bool {
	return true
}

// duration reads the text for an existing duration flag.
type duration struct {
	pflag.Value
}

// Set accepts every duration that settings.ParseDuration does.
func (d *duration) Set(text string) error {
	length, err := settings.ParseDuration(text)
	if err != nil {
		return err
	}
	// Whole nanoseconds pass through the flag's own parser without rounding.
	return d.Value.Set(strconv.FormatInt(int64(length), 10) + "ns")
}

// String also works without a flag, which the standard flag package relies on for help.
func (d *duration) String() string {
	if d.Value == nil {
		return "0s"
	}
	return d.Value.String()
}

// SizeVar registers a flag that reads a number of bytes with [settings.ParseSize] and stores it
// in target.
func SizeVar(registry *pflag.FlagSet, target *int64, name string, size int64, usage string) {
	*target = size
	registry.Var((*byteSize)(target), name, usage)
}

// byteSize is the number of bytes behind a size flag.
type byteSize int64

// Set accepts every size that settings.ParseSize does.
func (b *byteSize) Set(text string) error {
	size, err := settings.ParseSize(text)
	if err != nil {
		return err
	}
	*b = byteSize(size)
	return nil
}

// String returns the size with the largest unit that divides it, such as 32Gi or 1G.
func (b *byteSize) String() string {
	size := int64(*b)
	if size == 0 {
		return "0"
	}
	for _, unit := range []struct {
		suffix string
		bytes  int64
	}{
		{"Ti", 1024 * 1024 * 1024 * 1024},
		{"T", 1000 * 1000 * 1000 * 1000},
		{"Gi", 1024 * 1024 * 1024},
		{"G", 1000 * 1000 * 1000},
		{"Mi", 1024 * 1024},
		{"M", 1000 * 1000},
		{"Ki", 1024},
		{"k", 1000},
	} {
		if size%unit.bytes == 0 {
			return strconv.FormatInt(size/unit.bytes, 10) + unit.suffix
		}
	}
	return strconv.FormatInt(size, 10)
}

// Type names the flag's argument in help.
func (b *byteSize) Type() string {
	return "size"
}
