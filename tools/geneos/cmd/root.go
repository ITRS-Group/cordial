/*
Copyright © 2022 ITRS Group

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.

You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Package cmd contains all the main commands for the `geneos` program
package cmd

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/itrs-group/cordial"
	"github.com/itrs-group/cordial/pkg/config"
	"github.com/itrs-group/cordial/pkg/logger"
	"github.com/itrs-group/cordial/pkg/reporter"

	"github.com/itrs-group/cordial/tools/geneos/internal/geneos"
	"github.com/itrs-group/cordial/tools/geneos/internal/instance"
	"github.com/itrs-group/cordial/tools/geneos/internal/profile"
	"github.com/itrs-group/cordial/tools/geneos/internal/responses"
)

const (
	packageName = "cordial"
)

// local vars and flag
var (
	cfgFile      string
	profilesFile string
	profilesErr  error
	debug        bool
	quiet        bool
	log          = logger.Logger
)

// exported vars
var (
	// "global" profiles configuration
	Profiles *config.Config

	// Hostname is the cmd package global host selected ny the `--host`/`-H` option
	Hostname string

	// UserKeyFile is the path to the user's key file. It starts as DefaultUserKeyFile but can be changed.
	UserKeyFile = geneos.DefaultUserKeyfile

	AllowRoot bool
)

// ProfilesOverride reports whether the command selected a profiles file explicitly.
func ProfilesOverride() bool {
	return profilesFile != ""
}

// GeneosUnsetError is returned when no existing Geneos environment is
// found. It is rendered through a simple markdown renderer for TTY
// output.
var GeneosUnsetError = errors.New(RenderHelpMarkdownTTY(strings.ReplaceAll(

	`No existing Geneos environment found.

You can do one of the following:

* For a new environment, run one of the |geneos init| commands. For more details use |geneos help init|

* To adopt an existing environment, which you currently manage using scripts like |gatewayctl| and |netprobectl|, use

	# Replace "/opt/itrs/geneos" with the actual location of the Geneos installation.
    geneos config set geneos=/opt/itrs/geneos
	
  You may also consider using |geneos migrate -X| to replace those script with symbolic links to the this program.

* Another option, for advanced use cases is to set the |GENEOS_HOME| (or the older, legacy |ITRS_HOME|) environment variables, either once or in your |${HOME}/.profile| or |${HOME}/.bash_profile|:

	# Replace "/opt/itrs/geneos" with the actual location of the Geneos installation.
    export GENEOS_HOME=/opt/itrs/geneos


`, "|", "`"), 76))

func init() {
	Cmd.SetFlagErrorFunc(func(command *cobra.Command, err error) error {
		writeToolkitSamplingStatus(command, err)
		return err
	})

	cobra.OnInitialize(func() {
		// initialise standard logging before loading global config
		logger.Init(packageName)

		_, err := initGlobalConfig()
		if err != nil {
			log.Error("failed to initialize global config", slog.Any("error", err))
		}

		Profiles, profilesErr = profile.ReadConfig(profilesFile)

		// if we are initialising and environment via init, deploy etc.
		// then this is not run, do it in those separately
		if err := geneos.InitGlobalAudit(); err != nil {
			log.Error("failed to initialize global audit", slog.Any("error", err))
		}
		geneos.Init(cordial.ExecutableName())
	})

	// config.DefaultKeyDelimiter("::")
	// config.ResetConfig(config.KeyDelimiter("::"))

	Cmd.PersistentFlags().StringVarP(&cfgFile, "config", "G", "", "config file (defaults are "+
		config.AbbreviateHome(
			config.Path(cordial.ExecutableName(),
				config.SkipSystemDir(),
				config.SkipWorkingDir(),
			),
		)+
		", "+
		config.Path(cordial.ExecutableName(),
			config.SkipUserConfDir(),
			config.SkipWorkingDir())+
		")")

	Cmd.PersistentFlags().StringVar(&profilesFile, "profiles", "", "profiles configuration (defaults are "+
		config.AbbreviateHome(
			config.Path("profiles",
				config.AppName(cordial.ExecutableName()),
				config.Format("yaml"),
				config.SkipSystemDir(),
				config.SkipWorkingDir(),
			),
		)+
		", "+
		config.Path("profiles",
			config.AppName(cordial.ExecutableName()),
			config.Format("yaml"),
			config.SkipUserConfDir(),
			config.SkipWorkingDir())+
		")")
	Cmd.PersistentFlags().StringVar(&profilesFile, "profile", "", "profiles configuration")
	Cmd.PersistentFlags().MarkHidden("profile")

	Cmd.PersistentFlags().BoolVar(&AllowRoot, "allow-root", false, "allow running as root (not recommended)\nCan also be set with `geneos config set allow-root=true`")
	Cmd.PersistentFlags().StringVarP(&Hostname, "host", "H", "all", "Limit actions to `HOSTNAME` (not for commands given instance@host parameters)")
	Cmd.PersistentFlags().BoolVarP(&debug, "debug", "d", false, "enable extra debug output")
	Cmd.PersistentFlags().MarkHidden("debug")
	Cmd.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, "quiet mode")
	Cmd.PersistentFlags().MarkHidden("quiet")

	// how to remove the help flag help text from the help output! Sigh...
	Cmd.PersistentFlags().BoolP("help", "h", false, "Print usage")
	Cmd.PersistentFlags().MarkHidden("help")

	// catch common abbreviations and typos
	Cmd.PersistentFlags().SetNormalizeFunc(cmdNormalizeFunc)

	// this doesn't work as expected, define sort = false in each command
	// RootCmd.PersistentFlags().SortFlags = false
	Cmd.Flags().SortFlags = false

	// save orig help func, check if this is a --help call or a help command
	helpfunc := Cmd.HelpFunc()
	Cmd.SetHelpFunc(func(c *cobra.Command, s []string) {
		if b, _ := c.Flags().GetBool("help"); b {
			c.Usage()
			fmt.Println("")
			fmt.Println("💡 Use the `help` command to get more detailed help, instead of the `-h` flag, e.g. `" + strings.Replace(c.CommandPath(), cordial.ExecutableName(), cordial.ExecutableName()+" help", 1) + "`")
		} else {
			// the help function gets no args
			helpfunc(c, []string{})
		}
	})

	// run initialisers on internal packages, set the executable name
	// this has moves to the function called from cobra.OnInitialize
	// geneos.Init(cordial.ExecutableName())
}

//go:embed _docs/geneos.md
var geneosCmdDescription string

// CmdKeyType TODO: Describe its purpose and intended use.
type CmdKeyType string

// CmdKey TODO: Describe its purpose and intended use.
const CmdKey = CmdKeyType("data")

// CmdValType is the struct used to store the results of parsing the
// command line arguments in a PreRun function and pass them to the main
// RunE function.
type CmdValType struct {
	sync.Mutex

	// the resolved component type, nil if none found
	component *geneos.Component

	// if true the absence of instance names or patterns means all instances
	globals bool

	// the list of instance names, build based on wildcarding and globs as applicable
	names []string

	// the list of non-instance names on the command line (invalid names, not match failures)
	params []string

	// the package variant, e.g. `EXCH` for `md-gateway-EXCH`, for
	// commands with the CmdPackageVariants annotation
	variant string
}

// profileExpandHost returns the host used for profile expansion
// lookups such as `${hostname}`. Commands without a host flag (e.g.
// `init`) have no host, which would otherwise expand to an empty name.
//
// The fallback to the local host must not be used to hide an invalid
// `-H` value, which is rejected by [validateHostFlag] first.
func profileExpandHost(name string) *geneos.Host {
	if h := geneos.GetHost(name); h != nil && h != geneos.ALL && h != geneos.UNKNOWN {
		return h
	}
	return geneos.LOCAL
}

// validateHostFlag returns an error if name, the value of the `-H`
// flag, is not empty or one of the known hosts. An empty name means no
// host was selected, which is "all hosts" for commands that document it.
func validateHostFlag(name string) error {
	if name == "" {
		return nil
	}
	if h := geneos.GetHost(name); h == nil || h == geneos.UNKNOWN {
		return fmt.Errorf("unknown host %q", name)
	}
	return nil
}

// defaultHost returns the host selected by the `-H` flag for commands
// that work on a single host, which is the local host if none or all
// hosts are selected.
func defaultHost() *geneos.Host {
	if h := geneos.GetHost(Hostname); h != nil && h != geneos.ALL && h != geneos.UNKNOWN {
		return h
	}
	return geneos.LOCAL
}

// checkNameHost returns an error if the host part of an instance name
// in the format [TYPE:]NAME[@HOST], or the default host if there is
// none, is not a known host.
func checkNameHost(name string, h *geneos.Host) error {
	if eh, _, _ := instance.ParseName(name, h); eh == nil || eh == geneos.UNKNOWN {
		return fmt.Errorf("unknown host in %q", name)
	}
	return nil
}

// ConfigFile returns the path given with the global `--config`/`-G`
// flag, which is empty if the flag was not used.
func ConfigFile() string {
	return cfgFile
}

// cmdContext returns the context of the command, or the background
// context if it has none.
func cmdContext(command *cobra.Command) context.Context {
	if ctx := command.Context(); ctx != nil {
		return ctx
	}
	return context.Background()
}

// cmddata is a helper to get the command data struct from the command
// context. It returns nil if not found or of the wrong type.
func cmddata(command *cobra.Command) *CmdValType {
	ctx := command.Context()
	if ctx == nil {
		return nil
	}
	if a := ctx.Value(CmdKey); a != nil {
		if b, ok := a.(*CmdValType); ok {
			return b
		}
	}
	return nil
}

// ErrReported is returned by commands that have already written an
// error for each item that failed, for example for each instance. It
// causes a non-zero exit status without a further error message and
// without the usage, as the details are already known to the user.
var ErrReported = responses.ErrReported

// ReportFailure writes the failure err of the item called name, for
// example an instance, to standard error and returns ErrReported. It is
// for commands that carry on with the remaining items after a failure
// and are not using [responses.GeneralResponses.Report], which does
// the same, to return when they have finished. The name is not written
// if it is empty.
func ReportFailure(name string, err error) error {
	if errors.Is(err, ErrReported) {
		// already reported, for example for each of the items in err
		return ErrReported
	}
	if name == "" {
		fmt.Fprintln(os.Stderr, err)
	} else {
		fmt.Fprintf(os.Stderr, "%s: %s\n", name, err)
	}
	return ErrReported
}

// silenced records the original silence settings of commands that were
// changed because they returned ErrReported.
var silenced = map[*cobra.Command][2]bool{}

// silenceReportedRunE is the function that wraps the RunE of a command.
func silenceReportedRunE(run func(*cobra.Command, []string) error) func(*cobra.Command, []string) error {
	return func(c *cobra.Command, args []string) error {
		err := run(c, args)
		writeToolkitSamplingStatus(c, err)
		if errors.Is(err, ErrReported) {
			if _, ok := silenced[c]; !ok {
				silenced[c] = [2]bool{c.SilenceErrors, c.SilenceUsage}
			}
			c.SilenceErrors = true
			c.SilenceUsage = true
		}
		return err
	}
}

func writeToolkitSamplingStatus(command *cobra.Command, err error) {
	if !toolkitOutputRequested(command) {
		return
	}
	switch {
	case err == nil:
		_ = reporter.WriteToolkitHeadline(os.Stdout, "samplingStatus", "OK")
	case !errors.Is(err, ErrReported):
		_ = reporter.WriteToolkitHeadline(os.Stdout, "samplingStatus", err.Error())
	default:
		status := nonReportedErrorText(err)
		if status != "" {
			_ = reporter.WriteToolkitHeadline(os.Stdout, "samplingStatus", status)
		}
	}
}

func toolkitOutputRequested(command *cobra.Command) bool {
	if flag := command.Flags().Lookup("toolkit"); flag != nil {
		toolkit, _ := strconv.ParseBool(flag.Value.String())
		if toolkit {
			return true
		}
	}
	if flag := command.Flags().Lookup("format"); flag != nil {
		return flag.Value.String() == "toolkit" || flag.Value.String() == "toolkit-multi"
	}
	return false
}

func nonReportedErrorText(err error) string {
	if err == nil || errors.Is(err, ErrReported) && err == ErrReported {
		return ""
	}
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		var messages []string
		for _, child := range joined.Unwrap() {
			if text := nonReportedErrorText(child); text != "" {
				messages = append(messages, text)
			}
		}
		return strings.Join(messages, "; ")
	}
	if errors.Is(err, ErrReported) {
		return ""
	}
	return err.Error()
}

func toolkitWrappedRun(run func(*cobra.Command, []string)) func(*cobra.Command, []string) {
	return func(c *cobra.Command, args []string) {
		run(c, args)
		writeToolkitSamplingStatus(c, nil)
	}
}

var toolkitRunPC = reflect.ValueOf(toolkitWrappedRun(nil)).Pointer()

func wrapToolkitRun(command *cobra.Command) {
	if command.RunE != nil || command.Run == nil || reflect.ValueOf(command.Run).Pointer() == toolkitRunPC {
		return
	}
	command.Run = toolkitWrappedRun(command.Run)
}

// reportedRunEPC is the code address of silenceReportedRunE closures,
// used to avoid wrapping a RunE more than once.
var reportedRunEPC = reflect.ValueOf(silenceReportedRunE(nil)).Pointer()

// silenceReported wraps the RunE function of command so that if it
// returns ErrReported then neither cobra's error message nor the usage
// are written. The change is undone by restoreSilence before the
// command is run again, as can happen in tests.
func silenceReported(command *cobra.Command) {
	if command.RunE == nil || reflect.ValueOf(command.RunE).Pointer() == reportedRunEPC {
		return
	}
	command.RunE = silenceReportedRunE(command.RunE)
}

// restoreSilence undoes the changes made when command last returned
// ErrReported.
func restoreSilence(command *cobra.Command) {
	if orig, ok := silenced[command]; ok {
		command.SilenceErrors, command.SilenceUsage = orig[0], orig[1]
		delete(silenced, command)
	}
}

// Cmd represents the base command when called without any subcommands
var Cmd = &cobra.Command{
	Use:   cordial.ExecutableName() + " COMMAND [flags] [TYPE] [NAME...] [parameters...]",
	Short: "Take control of your Geneos environments",
	Long:  geneosCmdDescription,
	Example: strings.ReplaceAll(`
geneos init demo -u email@example.com -l
geneos ps
geneos restart
`, "|", "`"),
	// SilenceUsage: true,
	Annotations: map[string]string{
		CmdRequireHome:  "true",
		CmdAllowRoot:    "true",
		CmdAuditCommand: "never",
		CmdAuditActions: "never",
	},
	CompletionOptions: cobra.CompletionOptions{
		DisableDefaultCmd: true,
	},
	Version:               cordial.VERSION,
	DisableAutoGenTag:     true,
	DisableSuggestions:    true,
	DisableFlagsInUseLine: true,
	// SilenceErrors:      true, - this blocks all child errors too, don't uncomment it
	PersistentPreRunE: func(command *cobra.Command, args []string) (err error) {
		defer func() {
			if err != nil {
				writeToolkitSamplingStatus(command, err)
			}
		}()
		restoreSilence(command)

		if profilesErr != nil {
			return fmt.Errorf("failed to initialize profiles config: %w", profilesErr)
		}
		if command.Parent() == nil || command.Parent().Name() != "config" {
			if err := geneos.ValidateSite(config.Get[string](config.Global(), "site")); err != nil {
				return err
			}
		}

		ctx := context.WithValue(cmdContext(command), CmdKey, &CmdValType{})
		command.SetContext(ctx)

		// check for CmdReplacedBy annotation, warn the user, run the new
		// command later (after prerun) but if the help flag is set
		// output the help for the new command and cleanly exit. The
		// flags and arguments of the legacy command are parsed using the
		// replacement command, as they were not parsed for the legacy
		// command (DisableFlagParsing).
		var realcmd *cobra.Command
		flagCmd, flagArgs := command, args

		if r, ok := command.Annotations[CmdReplacedBy]; ok {
			var newargs []string
			realcmd, newargs, err = command.Root().Find(append(strings.Fields(r), args...))
			if err != nil {
				log.Error("error finding replacement command", slog.Any("error", err))
				return err
			}
			if realcmd != nil {
				realcmd.SetContext(ctx)
				if err = realcmd.ParseFlags(newargs); err != nil {
					return err
				}
				flagCmd, flagArgs = realcmd, realcmd.Flags().Args()
			}
		}

		// validate the host before it is used for anything, including
		// the profile expansion defaults below
		if err = validateHostFlag(Hostname); err != nil {
			return err
		}

		// boot-strap profile function map, no that flags are parsed
		// set defaults for all profile expansion

		profile.SetExpandOptions(profileExpandHost(Hostname), Profiles, profile.PflagSetToMap(flagCmd.Flags(), profile.IncludeFlags...), flagArgs)

		// check if user is root, and only proceed if conditions are met:
		// * the command has the `allow-root` annotation set to "true", or
		// * the command is `help`, or
		// * the `--allow-root` flag is set, or
		// * the global configuration option `allow-root` is true, set
		//   with `geneos config set allow-root=true`
		// otherwise return an error
		if os.Geteuid() == 0 && !rootAllowed(command) {
			return fmt.Errorf("running as root is not allowed, use --allow-root or `geneos config set allow-root=true` to override")
		}

		if realcmd != nil {
			fmt.Printf("*** Please note that the %q command has been replaced by %q\n\n", command.CommandPath(), realcmd.CommandPath())
			if t, _ := realcmd.Flags().GetBool("help"); t {
				command.RunE = nil
				// Run cannot be nil
				command.Run = func(cmd *cobra.Command, args []string) {
					realcmd.Usage()
				}
				return nil
			}
			command.RunE = func(cmd *cobra.Command, args []string) error {
				if realcmd.RunE == nil {
					if realcmd.Run != nil {
						realcmd.Run(realcmd, realcmd.Flags().Args())
					}
					return nil
				}
				return realcmd.RunE(realcmd, realcmd.Flags().Args())
			}
		}

		if t, _ := command.Flags().GetBool("help"); t { // || command.Name() == "help" {
			command.RunE = nil
			// Run cannot be nil
			command.Run = func(cmd *cobra.Command, args []string) {
				command.Usage()
			}
			return nil
		}

		// the failures of the items acted on are reported by the
		// command, so do not repeat them in the error or usage
		silenceReported(command)
		wrapToolkitRun(command)

		// check initialisation
		if command.Annotations[CmdRequireHome] == "true" && geneos.LocalRoot() == "" && len(geneos.RemoteHosts(false)) == 0 {
			command.SetUsageTemplate(" ")
			return GeneosUnsetError
		}

		if command.Name() == "help" {
			// don't parse args if the command is a help
			return nil
		}

		if realcmd != nil {
			return ParseArgs(realcmd, flagArgs)
		}

		return ParseArgs(command, args)
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the RootCmd.
func Execute() {
	installGeneosMarkdownHelp(Cmd)

	err := Cmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

// catch misspelling and abbreviations of common flags
func cmdNormalizeFunc(f *pflag.FlagSet, name string) pflag.NormalizedName {
	switch name {
	case "license":
		name = "licence"
	case "attr":
		name = "attribute"
	case "var":
		name = "variable"
	}
	return pflag.NormalizedName(name)
}

var configPath string

// initGlobalConfig reads in global config file and and ENV variables if
// set.
func initGlobalConfig() (cf *config.Config, err error) {
	if debug {
		logger.LogLevel.Set(slog.LevelDebug)
	}

	log.Debug("cordial 'geneos' running", slog.String("executable", cordial.ExecutableName()), slog.String("version", cordial.VERSION))

	// `oldConfDir` is the original path to the user configuration,
	// typically directly in `~/geneos`. The LoadConfig() function
	// already looks in standardised user and global directories. If
	// user lookup fails we get an empty path, which is fine - so ignore
	// errors.
	oldConfDir, _ := config.UserConfigPath()

	cf, err = config.Read(cordial.ExecutableName(),
		config.FilePath(cfgFile),
		config.UseGlobal(),
		config.SearchDirs(oldConfDir),
		config.MergeSources(),
		config.SkipWorkingDir(),
		config.WithEnvs("ITRS", "_"),
		config.UseDefaults(false),
	)
	if err != nil {
		log.Error("error reading configuration", slog.Any("error", err))
	}

	configPath = config.Path(cordial.ExecutableName(),
		config.FilePath(cfgFile),
		config.UseGlobal(),
		config.SearchDirs(oldConfDir),
		config.MergeSources(),
		config.SkipWorkingDir(),
		config.WithEnvs("ITRS", "_"),
		config.UseDefaults(false),
		config.MustExist(),
	)

	if configPath != "" {
		log.Debug("configuration loaded", slog.String("path", configPath))
		// make sure there's a profile config, once we know the config can be loaded
		if profile.Initialise(cordial.ExecutableName()) {
			log.Debug("profiles file created")
		}
	} else {
		log.Debug("no configuration file found, using defaults and environment variables")
	}

	// bind the global executable name, normally `geneos` to environment
	// variables, to support alternative or legacy set-ups
	cf.BindEnv(cordial.ExecutableName(), "GENEOS_HOME", "ITRS_HOME")

	// manual alias+remove as the config.RegisterAlias doesn't work as expected
	if ih, ok := config.Lookup[string](cf, "itrshome"); ok {
		if _, ok := config.Lookup[string](cf, cordial.ExecutableName()); !ok {
			config.Set(cf, cordial.ExecutableName(), ih)
		}
		config.Delete(cf, "itrshome")
	}

	// initialise after config loaded
	geneos.InitHosts(cordial.ExecutableName())
	log.Debug("hosts loaded")

	return
}

// rootAllowed returns true if command may run as root: the command has
// the CmdAllowRoot annotation set to "true", the command is `help`, the
// `--allow-root` flag is set or the global configuration option
// `allow-root` is true.
func rootAllowed(command *cobra.Command) bool {
	return AllowRoot ||
		command.Annotations[CmdAllowRoot] == "true" ||
		command.Name() == "help" ||
		config.Get[bool](config.Global(), "allow-root")
}
