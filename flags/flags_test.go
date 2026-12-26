package flags

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// settingsRead holds what the flags of newProgram last set.
type settingsRead struct {
	debug    bool
	watch    bool
	wait     time.Duration
	pause    time.Duration
	capacity int64
	ran      bool
}

// newProgram returns a root command and a nested one with a flag of every kind.
func newProgram() (*cobra.Command, *settingsRead) {
	chosen := &settingsRead{}
	root := &cobra.Command{Use: "orders", Version: "1.0.0", SilenceErrors: true, SilenceUsage: true}
	root.PersistentFlags().BoolVar(&chosen.debug, "debug", false, "log more")
	group := &cobra.Command{Use: "import"}
	start := &cobra.Command{
		Use:  "start",
		Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			chosen.ran = true
			return nil
		},
	}
	start.Flags().BoolVarP(&chosen.watch, "watch", "w", true, "keep running")
	start.Flags().DurationVar(&chosen.wait, "wait", 90*time.Second, "how long to wait")
	start.Flags().DurationVar(&chosen.pause, "pause", 0, "how long to pause")
	SizeVar(start.Flags(), &chosen.capacity, "capacity", 32*1024*1024*1024, "how much to store")
	group.AddCommand(start)
	root.AddCommand(group)
	return root, chosen
}

// TestApply runs a program with accepted flags and checks what it receives.
func TestApply(t *testing.T) {
	defaults := settingsRead{watch: true, wait: 90 * time.Second, capacity: 32 * 1024 * 1024 * 1024, ran: true}
	for _, test := range []struct {
		args   string
		change func(*settingsRead)
	}{
		{"", func(*settingsRead) {}},
		{"--debug", func(o *settingsRead) { o.debug = true }},
		{"--debug=YES", func(o *settingsRead) { o.debug = true }},
		{"--debug=1 --debug=off", func(*settingsRead) {}},
		{"--watch=false", func(o *settingsRead) { o.watch = false }},
		{"--watch=no -w", func(*settingsRead) {}},
		{"-w=n", func(o *settingsRead) { o.watch = false }},
		{"--wait 7d", func(o *settingsRead) { o.wait = 7 * 24 * time.Hour }},
		{"--wait=-0.5h --pause 1w2d3h", func(o *settingsRead) { o.wait, o.pause = -30*time.Minute, 219*time.Hour }},
		{"--wait 9223372036854775807ns", func(o *settingsRead) { o.wait = 1<<63 - 1 }},
		{"--wait 0", func(o *settingsRead) { o.wait = 0 }},
		{"--capacity 1.5k", func(o *settingsRead) { o.capacity = 1500 }},
		{"--capacity 0", func(o *settingsRead) { o.capacity = 0 }},
	} {
		root, chosen := newProgram()
		Apply(root)
		Apply(root)
		root.SetArgs(append([]string{"import", "start"}, strings.Fields(test.args)...))
		want := defaults
		test.change(&want)
		if err := root.Execute(); err != nil || *chosen != want {
			t.Errorf("start %s: got %+v, %v, want %+v", test.args, *chosen, err, want)
		}
	}
}

// TestApplyRejects checks that a bad flag stops the command before it runs.
func TestApplyRejects(t *testing.T) {
	for _, argument := range []string{
		"--debug=flase", "--debug=", "--watch=2", "--wait=60", "--wait=1y", "--wait=",
		"--capacity=32GB", "--capacity=-1", "--capacity=",
	} {
		root, chosen := newProgram()
		Apply(root)
		root.SetArgs([]string{"import", "start", argument})
		if err := root.Execute(); err == nil || chosen.ran {
			t.Errorf("start %s: error %v and ran %t, want an error before running", argument, err, chosen.ran)
		}
	}
}

// TestApplyKeepsParsing checks that Cobra still answers help and version before a subcommand runs,
// and that flags with a format of their own keep it.
func TestApplyKeepsParsing(t *testing.T) {
	for _, traverse := range []bool{false, true} {
		for _, argument := range []string{"--help", "--version", "-v"} {
			root, _ := newProgram()
			ran := false
			remove := &cobra.Command{Use: "remove", Run: func(*cobra.Command, []string) { ran = true }}
			remove.Flags().BoolP("verbose", "v", false, "say more")
			remove.Flags().StringP("host", "h", "", "a shorthand that Cobra uses for help")
			root.AddCommand(remove)
			root.TraverseChildren = traverse
			root.SetOut(io.Discard)
			Apply(root)
			root.SetArgs([]string{argument, "remove"})
			if err := root.Execute(); err != nil || ran {
				t.Errorf("orders %s remove: error %v and ran %t, want only an answer", argument, err, ran)
			}
		}
	}
	root, _ := newProgram()
	custom := new(numericSwitch)
	flag := root.PersistentFlags().VarPF(custom, "custom", "", "a flag that only knows 0 and 1")
	flag.NoOptDefVal = "1"
	Apply(root)
	root.SetArgs([]string{"import", "start", "--custom"})
	if err := root.Execute(); err != nil || *custom != "1" || flag.Value != pflag.Value(custom) {
		t.Errorf("a custom flag has %q after a bare use, %v", *custom, err)
	}
}

// numericSwitch is an on/off flag that only accepts 0 and 1.
type numericSwitch string

// Set accepts 0 and 1.
func (n *numericSwitch) Set(text string) error {
	if text != "0" && text != "1" {
		return errors.New("must be 0 or 1")
	}
	*n = numericSwitch(text)
	return nil
}

// String returns the text last set.
func (n *numericSwitch) String() string { return string(*n) }

// Type names the flag like pflag's own.
func (n *numericSwitch) Type() string { return "bool" }

// TestApplyKeepsHelp compares help with and without Apply.
func TestApplyKeepsHelp(t *testing.T) {
	help := func(apply bool) string {
		root, _ := newProgram()
		if apply {
			Apply(root)
		}
		var page bytes.Buffer
		root.SetOut(&page)
		root.SetArgs([]string{"import", "start", "--help"})
		if err := root.Execute(); err != nil {
			t.Fatal(err)
		}
		return page.String()
	}
	stock, applied := help(false), help(true)
	stock = strings.Replace(stock, "how long to pause", "how long to pause (default 0s)", 1)
	if stock != applied {
		t.Errorf("Apply changed help from:\n%s\nto:\n%s", stock, applied)
	}
	if !strings.Contains(applied, "--capacity size    how much to store (default 32Gi)") {
		t.Errorf("help doesn't show the size flag and its default:\n%s", applied)
	}
}

// TestApplyKeepsAccessors checks the typed lookups that commands use for flags without a variable.
func TestApplyKeepsAccessors(t *testing.T) {
	root, _ := newProgram()
	Apply(root)
	command, _, err := root.Find([]string{"import", "start"})
	if err != nil {
		t.Fatal(err)
	}
	if err := command.ParseFlags([]string{"--watch=off", "--wait=2w"}); err != nil {
		t.Fatal(err)
	}
	watch, watchErr := command.Flags().GetBool("watch")
	wait, waitErr := command.Flags().GetDuration("wait")
	if watch || watchErr != nil || wait != 14*24*time.Hour || waitErr != nil {
		t.Errorf("got watch %t, %v and wait %v, %v", watch, watchErr, wait, waitErr)
	}
}

// TestByteSizeString checks that a default in help reads back as the same size.
func TestByteSizeString(t *testing.T) {
	for size, want := range map[int64]string{
		0:                  "0",
		1:                  "1",
		1500:               "1500",
		32_000:             "32k",
		16 * 1024 * 1024:   "16Mi",
		10_000_000_000:     "10G",
		1536 * 1024 * 1024: "1536Mi",
		1<<63 - 1:          "9223372036854775807",
	} {
		text := (*byteSize)(&size).String()
		var reread byteSize
		if err := reread.Set(text); err != nil || text != want || int64(reread) != size {
			t.Errorf("size %d is %q and reads back as %d, %v, want %q", size, text, reread, err, want)
		}
	}
}
