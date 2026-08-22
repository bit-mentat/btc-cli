package cmd

import (
	"fmt"
	"os"
	"strings"

	"btc-cli/cli/rpc"

	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
)

var (
	flagURL      string
	flagUser     string
	flagPassword string
	flagWallet   string
	flagEnvFile  string
	flagNamed    bool
)

var rootCmd = &cobra.Command{
	Use:   "bitcoin-cli <method> [params...]",
	Short: "Send JSON-RPC commands to a Bitcoin Core node",
	Long: `Send JSON-RPC commands to a Bitcoin Core node.

Any method the node exposes can be called directly:

  bitcoin-cli getblockcount
  bitcoin-cli getblockhash 800000
  bitcoin-cli getblock 000000...9a2f 2
  bitcoin-cli --named getblock blockhash=000000...9a2f verbosity=2

Arguments are sent as JSON when they parse as JSON and as strings otherwise,
so "2" arrives as the number 2 and an address arrives as a string.

Run "bitcoin-cli shell" for an interactive session with command history.`,

	// Everything after the flags is method + params, not subcommands.
	Args: cobra.ArbitraryArgs,

	// We print our own error line in main; don't let Cobra dump usage on an
	// RPC failure -- a wrong block hash isn't a usage problem.
	SilenceUsage:  true,
	SilenceErrors: true,

	ValidArgsFunction: completeMethods,

	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return runShell(cmd, nil)
		}

		client, err := clientFromFlags()
		if err != nil {
			return err
		}

		params, err := buildParams(args[1:])
		if err != nil {
			return err
		}

		result, err := client.Call(args[0], params)
		if err != nil {
			return err
		}

		fmt.Fprintln(cmd.OutOrStdout(), rpc.Format(result))
		return nil
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	f := rootCmd.PersistentFlags()
	f.StringVar(&flagURL, "rpcurl", "", "node RPC endpoint (env BTC_RPC_URL)")
	f.StringVar(&flagUser, "rpcuser", "", "RPC username (env BTC_RPC_USER)")
	f.StringVar(&flagPassword, "rpcpassword", "", "RPC password (env BTC_RPC_PASSWORD)")
	f.StringVar(&flagWallet, "rpcwallet", "", "wallet name for wallet-scoped methods (env BTC_RPC_WALLET)")
	f.StringVar(&flagEnvFile, "env", "", "path to a .env file (default: ./.env if present)")
	f.BoolVar(&flagNamed, "named", false, "pass arguments as key=value named parameters")

	// Stop flag parsing at the first positional arg. Without this,
	// `bitcoin-cli getblockstats -1` would be read as a flag, and RPC methods
	// legitimately take negative numbers.
	rootCmd.Flags().SetInterspersed(false)

	// Bitcoin Core has a `help` RPC method. Cobra registers its own `help`
	// subcommand by default, which would shadow it. Replace it with a hidden
	// no-op so `bitcoin-cli help` reaches the node; `--help` still works.
	rootCmd.SetHelpCommand(&cobra.Command{Use: "no-op-help", Hidden: true})

	rootCmd.AddCommand(shellCmd)
}

// clientFromFlags resolves config with precedence: flag > environment > .env.
func clientFromFlags() (*rpc.Client, error) {
	loadEnvFile()

	url := pick(flagURL, "BTC_RPC_URL")
	user := pick(flagUser, "BTC_RPC_USER")
	password := pick(flagPassword, "BTC_RPC_PASSWORD")
	wallet := pick(flagWallet, "BTC_RPC_WALLET")

	if url == "" {
		return nil, fmt.Errorf("no RPC URL configured: set BTC_RPC_URL or pass --rpcurl")
	}
	return rpc.New(url, user, password, wallet), nil
}

func loadEnvFile() {
	if flagEnvFile != "" {
		if err := godotenv.Load(flagEnvFile); err != nil {
			fmt.Fprintf(os.Stderr, "warning: could not read %s: %v\n", flagEnvFile, err)
		}
		return
	}
	// Silently ignore a missing default .env -- plain environment variables
	// are a perfectly good way to configure this.
	_ = godotenv.Load()
}

func pick(flagValue, envKey string) string {
	if flagValue != "" {
		return flagValue
	}
	return os.Getenv(envKey)
}

func buildParams(args []string) (any, error) {
	if flagNamed {
		return rpc.Named(args)
	}
	return rpc.Positional(args), nil
}

// completeMethods powers shell tab-completion by asking the node what it
// supports. Only completes the first argument -- the method name.
func completeMethods(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	client, err := clientFromFlags()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	methods, err := client.Methods()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var matches []string
	for _, m := range methods {
		if strings.HasPrefix(m, toComplete) {
			matches = append(matches, m)
		}
	}
	return matches, cobra.ShellCompDirectiveNoFileComp
}
