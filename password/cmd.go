package password

import (
	"fmt"
	"strconv"

	"github.com/gd-tools/gd-tools/app"
	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/protocol"
	"github.com/gd-tools/gd-tools/ui"
	"github.com/spf13/cobra"
)

const passwordDescribe = `The password command generates a random password or passphrase.

By default, a random 20-character password is generated without visually
ambiguous characters.

Use --phrase to generate a passphrase of 1 to 6 words (default 3).
Use --phrase=6 to specify the word count. The limit keeps passphrases
within bcrypt's 72-byte limit.
Passphrase words are selected independently from a built-in list of 7,776
German Diceware words and joined with hyphens.

The --bcrypt and --argon2id flags additionally generate password hashes.
The Argon2id output uses PHC format and is compatible with Dovecot.`

const maxPhraseWords = 6

var (
	generatePassword   = protocol.CreatePassword
	generatePassphrase = protocol.CreatePassphrase
	generateBcrypt     = protocol.GenerateBcrypt
	generateArgon2id   = app.Argon2id
)

func PasswordCommand(_ *layout.Layout) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "password",
		Short: "Generate a random password or passphrase",
		Long:  passwordDescribe,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return passwordRun(cmd)
		},
		ValidArgsFunction: cobra.NoFileCompletions,
	}

	cmd.Flags().Int("length", 20, "password length (8–64)")
	cmd.Flags().String("phrase", "", fmt.Sprintf("generate a passphrase of 1 to %d words (default 3)", maxPhraseWords))
	cmd.Flags().Lookup("phrase").NoOptDefVal = "3"

	cmd.Flags().Bool("bcrypt", false, "also generate a bcrypt hash")
	cmd.Flags().Bool("argon2id", false, "also generate a Dovecot-compatible Argon2id hash")

	return cmd
}

func passwordRun(cmd *cobra.Command) error {
	length, err := cmd.Flags().GetInt("length")
	if err != nil {
		return fmt.Errorf("read length flag: %w", err)
	}

	if length < protocol.MinLength || length > protocol.MaxLength {
		return fmt.Errorf(
			"length must be between %d and %d",
			protocol.MinLength,
			protocol.MaxLength,
		)
	}

	var password string

	if cmd.Flags().Changed("phrase") {
		value, err := cmd.Flags().GetString("phrase")
		if err != nil {
			return fmt.Errorf("read phrase flag: %w", err)
		}

		count, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("invalid phrase word count %q", value)
		}

		if count < 1 || count > maxPhraseWords {
			return fmt.Errorf("phrase word count must be between 1 and %d", maxPhraseWords)
		}

		password = generatePassphrase(count)
	} else {
		password = generatePassword(length)
	}

	output := []string{password}

	bcryptFlag, err := cmd.Flags().GetBool("bcrypt")
	if err != nil {
		return fmt.Errorf("read bcrypt flag: %w", err)
	}

	if bcryptFlag {
		hash, err := generateBcrypt(password)
		if err != nil {
			return fmt.Errorf("generate bcrypt hash: %w", err)
		}

		output = append(output, hash)
	}

	argon2idFlag, err := cmd.Flags().GetBool("argon2id")
	if err != nil {
		return fmt.Errorf("read argon2id flag: %w", err)
	}

	if argon2idFlag {
		hash, err := generateArgon2id(password)
		if err != nil {
			return fmt.Errorf("generate argon2id hash: %w", err)
		}

		output = append(output, hash)
	}

	for _, line := range output {
		ui.Println(line)
	}

	return nil
}
