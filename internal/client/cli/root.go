package cli

import (
	"context"
	"fmt"
	"os"
	"strings"
	"syscall"

	clientapp "github.com/MaxDrattcev/GophKeeper/internal/client/app"
	"github.com/MaxDrattcev/GophKeeper/internal/client/payload"
	"github.com/MaxDrattcev/GophKeeper/internal/config"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/MaxDrattcev/GophKeeper/internal/environment"
	"github.com/MaxDrattcev/GophKeeper/internal/logger"
	"github.com/google/uuid"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var (
	cfgPath        string
	globalLogin    string
	globalPassword string
	version        string
	buildDate      string
)

// Execute runs the CLI client.
func Execute(v, bd string) {
	version = v
	buildDate = bd

	root := &cobra.Command{
		Use:   "gophkeeper",
		Short: "GophKeeper password manager client",
	}

	root.PersistentFlags().StringVarP(&cfgPath, "config", "c", "", "path to client config file")
	root.PersistentFlags().StringVarP(&globalLogin, "login", "l", "", "account login (optional, for auto re-auth after logout)")
	root.PersistentFlags().StringVarP(&globalPassword, "password", "p", "", "account password for login/unlock (optional)")

	root.AddCommand(
		newVersionCmd(),
		newRegisterCmd(),
		newLoginCmd(),
		newLogoutCmd(),
		newSyncCmd(),
		newListCmd(),
		newGetCmd(),
		newDeleteCmd(),
		newEditCmd(),
		newAddCmd(),
	)

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print client version and build date",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("GophKeeper client %s\n", version)
			fmt.Printf("Build date: %s\n", buildDate)
		},
	}
}

func newRegisterCmd() *cobra.Command {
	var login string
	cmd := &cobra.Command{
		Use:   "register",
		Short: "Register a new user on the server",
		RunE: func(cmd *cobra.Command, args []string) error {
			globalLogin = login
			app, err := initApp()
			if err != nil {
				return err
			}
			defer app.Close()

			password, err := resolvePassword("")
			if err != nil {
				return err
			}

			if err := app.Register(context.Background(), login, password); err != nil {
				return err
			}
			fmt.Println("registered and logged in")
			return nil
		},
	}
	cmd.Flags().StringVarP(&login, "login", "l", "", "user login")
	_ = cmd.MarkFlagRequired("login")
	return cmd
}

func newLoginCmd() *cobra.Command {
	var login string
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Authenticate on the remote server",
		RunE: func(cmd *cobra.Command, args []string) error {
			globalLogin = login
			app, err := initApp()
			if err != nil {
				return err
			}
			defer app.Close()

			password, err := resolvePassword("")
			if err != nil {
				return err
			}

			if err := app.Login(context.Background(), login, password); err != nil {
				return err
			}
			fmt.Println("logged in")
			return nil
		},
	}
	cmd.Flags().StringVarP(&login, "login", "l", "", "user login")
	_ = cmd.MarkFlagRequired("login")
	return cmd
}

func newLogoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Clear local session tokens",
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := initApp()
			if err != nil {
				return err
			}
			defer app.Close()

			if err := app.Logout(context.Background()); err != nil {
				return err
			}
			fmt.Println("logged out")
			return nil
		},
	}
}

func newSyncCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "sync",
		Short: "Synchronize local data with the server",
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := initApp()
			if err != nil {
				return err
			}
			defer app.Close()

			if err := ensureSession(app); err != nil {
				return err
			}

			report, err := app.Sync(context.Background())
			if err != nil {
				return err
			}
			fmt.Println(report.String())
			if report.HasConflicts() {
				return fmt.Errorf("sync finished with %d conflict(s)", len(report.Conflicts))
			}
			return nil
		},
	}
}

func newListCmd() *cobra.Command {
	var entryType string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List local entries",
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := initApp()
			if err != nil {
				return err
			}
			defer app.Close()

			if err := ensureSession(app); err != nil {
				return err
			}

			entries, err := app.List(context.Background(), models.EntryType(entryType))
			if err != nil {
				return err
			}

			if len(entries) == 0 {
				fmt.Println("no entries")
				return nil
			}

			for _, entry := range entries {
				meta, _ := app.DecryptMetadata(entry)
				fmt.Printf("%s  type=%s  version=%d  metadata=%q\n", entry.ID, entry.Type, entry.Version, meta)
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&entryType, "type", "t", "", "filter by type: credentials|text|binary|card")
	return cmd
}

func newGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Show entry details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := initApp()
			if err != nil {
				return err
			}
			defer app.Close()

			if err := ensureSession(app); err != nil {
				return err
			}

			id, err := uuid.Parse(args[0])
			if err != nil {
				return fmt.Errorf("invalid id: %w", err)
			}

			entry, err := app.Get(context.Background(), id)
			if err != nil {
				return err
			}

			raw, err := app.DecryptPayload(entry)
			if err != nil {
				return err
			}
			meta, err := app.DecryptMetadata(entry)
			if err != nil {
				return err
			}

			fmt.Printf("ID: %s\n", entry.ID)
			fmt.Printf("Type: %s\n", entry.Type)
			fmt.Printf("Version: %d\n", entry.Version)
			fmt.Printf("Metadata: %s\n", meta)
			fmt.Printf("Updated: %s\n", entry.UpdatedAt)

			switch entry.Type {
			case models.EntryTypeCredentials:
				v, err := payload.DecodeCredentials(raw)
				if err != nil {
					return err
				}
				fmt.Printf("Login: %s\nPassword: %s\n", v.Login, v.Password)
			case models.EntryTypeText:
				v, err := payload.DecodeText(raw)
				if err != nil {
					return err
				}
				fmt.Printf("Text: %s\n", v.Data)
			case models.EntryTypeCard:
				v, err := payload.DecodeCard(raw)
				if err != nil {
					return err
				}
				fmt.Printf("Number: %s\nHolder: %s\nExp: %s\nCVV: %s\n", v.Number, v.Holder, v.Exp, v.CVV)
			case models.EntryTypeBinary:
				v, err := payload.DecodeBinary(raw)
				if err != nil {
					return err
				}
				fmt.Printf("File: %s\nLocal path: %s\n", v.FileName, entry.BinaryLocalPath)
			}
			return nil
		},
	}
}

func newDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete entry locally (sync required to propagate)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := initApp()
			if err != nil {
				return err
			}
			defer app.Close()

			if err := ensureSession(app); err != nil {
				return err
			}

			id, err := uuid.Parse(args[0])
			if err != nil {
				return fmt.Errorf("invalid id: %w", err)
			}

			if err := app.Delete(context.Background(), id); err != nil {
				return err
			}
			fmt.Println("deleted locally, run sync to propagate")
			return nil
		},
	}
}

func newEditCmd() *cobra.Command {
	var (
		metadata     string
		textData     string
		credLogin    string
		credPassword string
		cardNumber   string
		cardHolder   string
		cardExp      string
		cardCVV      string
		binaryFile   string
	)

	cmd := &cobra.Command{
		Use:   "edit <id>",
		Short: "Edit an existing entry locally (sync required to propagate)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := initApp()
			if err != nil {
				return err
			}
			defer app.Close()

			if err := ensureSession(app); err != nil {
				return err
			}

			id, err := uuid.Parse(args[0])
			if err != nil {
				return fmt.Errorf("invalid id: %w", err)
			}

			input := clientapp.EditInput{}
			if cmd.Flags().Changed("metadata") {
				input.Metadata = &metadata
			}
			if cmd.Flags().Changed("data") {
				input.TextData = &textData
			}
			if cmd.Flags().Changed("cred-login") {
				input.CredLogin = &credLogin
			}
			if cmd.Flags().Changed("cred-password") {
				input.CredPassword = &credPassword
			}
			if cmd.Flags().Changed("number") {
				input.CardNumber = &cardNumber
			}
			if cmd.Flags().Changed("holder") {
				input.CardHolder = &cardHolder
			}
			if cmd.Flags().Changed("exp") {
				input.CardExp = &cardExp
			}
			if cmd.Flags().Changed("cvv") {
				input.CardCVV = &cardCVV
			}
			if cmd.Flags().Changed("file") {
				input.BinaryFile = &binaryFile
			}

			if err := app.EditEntry(context.Background(), id, input); err != nil {
				return err
			}
			fmt.Println("updated locally, run sync to propagate")
			return nil
		},
	}

	cmd.Flags().StringVar(&metadata, "metadata", "", "new metadata label")
	cmd.Flags().StringVar(&textData, "data", "", "new text data")
	cmd.Flags().StringVar(&credLogin, "cred-login", "", "new credential login")
	cmd.Flags().StringVar(&credPassword, "cred-password", "", "new credential password")
	cmd.Flags().StringVar(&cardNumber, "number", "", "new card number")
	cmd.Flags().StringVar(&cardHolder, "holder", "", "new card holder")
	cmd.Flags().StringVar(&cardExp, "exp", "", "new card expiration MM/YY")
	cmd.Flags().StringVar(&cardCVV, "cvv", "", "new card CVV")
	cmd.Flags().StringVar(&binaryFile, "file", "", "replace binary file from path")

	return cmd
}

func newAddCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add a new entry locally",
	}

	cmd.AddCommand(newAddCredentialsCmd(), newAddTextCmd(), newAddCardCmd(), newAddBinaryCmd())
	return cmd
}

func newAddCredentialsCmd() *cobra.Command {
	var login, credPassword, metadata string
	cmd := &cobra.Command{
		Use:   "credentials",
		Short: "Add login/password entry",
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := initApp()
			if err != nil {
				return err
			}
			defer app.Close()

			if err := ensureSession(app); err != nil {
				return err
			}

			id, err := app.AddCredentials(context.Background(), login, credPassword, metadata)
			if err != nil {
				return err
			}
			fmt.Printf("created %s\n", id)
			return nil
		},
	}
	cmd.Flags().StringVar(&login, "login", "", "credential login")
	cmd.Flags().StringVar(&credPassword, "cred-password", "", "credential password")
	cmd.Flags().StringVar(&metadata, "metadata", "", "optional metadata")
	_ = cmd.MarkFlagRequired("login")
	_ = cmd.MarkFlagRequired("cred-password")
	return cmd
}

func newAddTextCmd() *cobra.Command {
	var text, metadata string
	cmd := &cobra.Command{
		Use:   "text",
		Short: "Add text entry",
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := initApp()
			if err != nil {
				return err
			}
			defer app.Close()

			if err := ensureSession(app); err != nil {
				return err
			}

			id, err := app.AddText(context.Background(), text, metadata)
			if err != nil {
				return err
			}
			fmt.Printf("created %s\n", id)
			return nil
		},
	}
	cmd.Flags().StringVar(&text, "data", "", "text data")
	cmd.Flags().StringVar(&metadata, "metadata", "", "optional metadata")
	_ = cmd.MarkFlagRequired("data")
	return cmd
}

func newAddCardCmd() *cobra.Command {
	var number, holder, exp, cvv, metadata string
	cmd := &cobra.Command{
		Use:   "card",
		Short: "Add bank card entry",
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := initApp()
			if err != nil {
				return err
			}
			defer app.Close()

			if err := ensureSession(app); err != nil {
				return err
			}

			id, err := app.AddCard(context.Background(), number, holder, exp, cvv, metadata)
			if err != nil {
				return err
			}
			fmt.Printf("created %s\n", id)
			return nil
		},
	}
	cmd.Flags().StringVar(&number, "number", "", "card number")
	cmd.Flags().StringVar(&holder, "holder", "", "card holder")
	cmd.Flags().StringVar(&exp, "exp", "", "expiration MM/YY")
	cmd.Flags().StringVar(&cvv, "cvv", "", "cvv")
	cmd.Flags().StringVar(&metadata, "metadata", "", "optional metadata")
	_ = cmd.MarkFlagRequired("number")
	_ = cmd.MarkFlagRequired("holder")
	_ = cmd.MarkFlagRequired("exp")
	_ = cmd.MarkFlagRequired("cvv")
	return cmd
}

func newAddBinaryCmd() *cobra.Command {
	var filePath, metadata string
	cmd := &cobra.Command{
		Use:   "binary",
		Short: "Add binary file entry",
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := initApp()
			if err != nil {
				return err
			}
			defer app.Close()

			if err := ensureSession(app); err != nil {
				return err
			}

			id, err := app.AddBinary(context.Background(), filePath, metadata)
			if err != nil {
				return err
			}
			fmt.Printf("created %s\n", id)
			return nil
		},
	}
	cmd.Flags().StringVar(&filePath, "file", "", "path to binary file")
	cmd.Flags().StringVar(&metadata, "metadata", "", "optional metadata")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}

func initApp() (*clientapp.App, error) {
	cfg, err := loadClientConfig()
	if err != nil {
		return nil, err
	}
	log := logger.New(cfg.Logger.Level, cfg.Logger.Format)
	return clientapp.New(cfg, log)
}

func loadClientConfig() (*config.ClientConfig, error) {
	path := cfgPath
	if path == "" {
		path = os.Getenv("CLIENT_CONFIG_PATH")
	}
	if path == "" {
		path = "config/client_config.yaml"
	}

	cfg, err := config.LoadClientConfig(path)
	if err != nil {
		return nil, err
	}

	env, err := environment.LoadEnvVarClient()
	if err != nil {
		return nil, err
	}
	if env.ServerAddress != "" {
		cfg.Server.Address = env.ServerAddress
	}
	if env.DBPath != "" {
		cfg.Storage.DBPath = env.DBPath
	}
	if env.FilesDir != "" {
		cfg.Storage.FilesDir = env.FilesDir
	}
	if env.LogLevel != "" {
		cfg.Logger.Level = env.LogLevel
	}
	if env.LogFormat != "" {
		cfg.Logger.Format = env.LogFormat
	}
	environment.ApplyClientTLS(&cfg.Server.TLS, env)
	return cfg, nil
}

func ensureSession(app *clientapp.App) error {
	password, err := resolvePassword("")
	if err != nil {
		return err
	}
	return app.EnsureSession(context.Background(), globalLogin, password)
}

func resolvePassword(local string) (string, error) {
	if local != "" {
		return local, nil
	}
	if globalPassword != "" {
		return globalPassword, nil
	}
	return readPassword("Password: ")
}

func readPassword(prompt string) (string, error) {
	fmt.Fprint(os.Stdout, prompt)
	b, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Fprintln(os.Stdout)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}
