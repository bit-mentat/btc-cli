package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"btc-cli/cli/rpc"

	"github.com/chzyer/readline"
	"github.com/spf13/cobra"
)

var shellCmd = &cobra.Command{
	Use:   "shell",
	Short: "Interactive session with arrow-key history and tab completion",
	Long: `Start an interactive prompt.

Up/Down cycle through previous commands, Ctrl-R searches history, and Tab
completes method names fetched from the node. History persists in
~/.btc-cli_history between sessions.

A leading "bitcoin-cli" is optional and ignored, so both of these work:

  bitcoin-cli> getblockcount
  bitcoin-cli> bitcoin-cli getblockcount`,
	Args:          cobra.NoArgs,
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE:          runShell,
}

func runShell(cmd *cobra.Command, _ []string) error {
	client, err := clientFromFlags()
	if err != nil {
		return err
	}

	// Best effort -- if the node is unreachable we still open the prompt so
	// the user can see the connection error on their first command.
	var completer readline.AutoCompleter
	if methods, err := client.Methods(); err == nil {
		items := make([]readline.PrefixCompleterInterface, 0, len(methods))
		for _, m := range methods {
			items = append(items, readline.PcItem(m))
		}
		completer = readline.NewPrefixCompleter(items...)
	}

	historyFile := ""
	if home, err := os.UserHomeDir(); err == nil {
		historyFile = filepath.Join(home, ".btc-cli_history")
	}

	// readline puts the terminal in raw mode and handles escape sequences
	// itself. That is what makes Up/Down work instead of leaving ^[[A in the
	// buffer the way a plain line reader does.
	rl, err := readline.NewEx(&readline.Config{
		Prompt:            "bitcoin-cli> ",
		HistoryFile:       historyFile,
		HistoryLimit:      1000,
		AutoComplete:      completer,
		InterruptPrompt:   "^C",
		EOFPrompt:         "exit",
		HistorySearchFold: true,
	})
	if err != nil {
		return err
	}
	defer rl.Close()

	out := cmd.OutOrStdout()

	for {
		line, err := rl.Readline()
		switch err {
		case nil:
		case readline.ErrInterrupt: // Ctrl-C abandons the current line
			continue
		case io.EOF: // Ctrl-D exits
			return nil
		default:
			return err
		}

		args, err := tokenize(strings.TrimSpace(line))
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			continue
		}
		if len(args) == 0 {
			continue
		}

		// Tolerate the binary name being typed at the prompt.
		if args[0] == "bitcoin-cli" || args[0] == "btc-cli" {
			args = args[1:]
			if len(args) == 0 {
				continue
			}
		}

		switch args[0] {
		case "exit", "quit":
			return nil
		}

		result, err := client.Call(args[0], rpc.Positional(args[1:]))
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			continue
		}
		fmt.Fprintln(out, rpc.Format(result))
	}
}

// tokenize splits a line on whitespace, honouring single and double quotes so
// JSON arguments containing spaces survive: '{"foo": 1}' stays one token.
func tokenize(line string) ([]string, error) {
	var (
		tokens  []string
		current strings.Builder
		quote   rune
		active  bool // a token is in progress, possibly an empty "" argument
	)

	for _, r := range line {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				current.WriteRune(r)
			}

		case (r == '\'' || r == '"') && !active:
			// A quote groups only when it opens a token. Mid-token quotes stay
			// literal, so {"verbosity":2} survives without outer quoting --
			// there is no shell here to have stripped them already.
			quote = r
			active = true

		case r == ' ' || r == '\t':
			if active {
				tokens = append(tokens, current.String())
				current.Reset()
				active = false
			}

		default:
			current.WriteRune(r)
			active = true
		}
	}

	if quote != 0 {
		return nil, fmt.Errorf("unclosed %c quote", quote)
	}
	if active {
		tokens = append(tokens, current.String())
	}
	return tokens, nil
}
