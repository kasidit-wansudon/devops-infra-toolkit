package cmd

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

const secretsFileName = ".infra-secrets.json"

var secretsCmd = &cobra.Command{
	Use:   "secrets",
	Short: "Manage encrypted secrets",
	Long:  `Set, get, list, and delete encrypted secrets using AES-256-GCM.`,
}

var secretsSetCmd = &cobra.Command{
	Use:   "set [name] [value]",
	Short: "Set a secret",
	Args:  cobra.ExactArgs(2),
	RunE:  runSecretsSet,
}

var secretsGetCmd = &cobra.Command{
	Use:   "get [name]",
	Short: "Get a secret value",
	Args:  cobra.ExactArgs(1),
	RunE:  runSecretsGet,
}

var secretsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all secret names",
	RunE:  runSecretsList,
}

var secretsDeleteCmd = &cobra.Command{
	Use:   "delete [name]",
	Short: "Delete a secret",
	Args:  cobra.ExactArgs(1),
	RunE:  runSecretsDelete,
}

func init() {
	secretsCmd.PersistentFlags().String("key-file", "", "path to the encryption key file (32 bytes, hex-encoded)")
	_ = secretsCmd.MarkPersistentFlagRequired("key-file")

	secretsCmd.AddCommand(secretsSetCmd)
	secretsCmd.AddCommand(secretsGetCmd)
	secretsCmd.AddCommand(secretsListCmd)
	secretsCmd.AddCommand(secretsDeleteCmd)

	rootCmd.AddCommand(secretsCmd)
}

// secretStore represents the on-disk secrets file.
type secretStore map[string]string

func loadSecretStore() (secretStore, error) {
	store := make(secretStore)
	data, err := os.ReadFile(secretsFileName)
	if err != nil {
		if os.IsNotExist(err) {
			return store, nil
		}
		return nil, fmt.Errorf("failed to read secrets file: %w", err)
	}
	if err := json.Unmarshal(data, &store); err != nil {
		return nil, fmt.Errorf("failed to parse secrets file: %w", err)
	}
	return store, nil
}

func saveSecretStore(store secretStore) error {
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal secrets: %w", err)
	}
	if err := os.WriteFile(secretsFileName, data, 0600); err != nil {
		return fmt.Errorf("failed to write secrets file: %w", err)
	}
	return nil
}

// loadKey reads the AES-256 key from the key file. The file must contain
// exactly 32 bytes (64 hex characters).
func loadKey(keyFilePath string) ([]byte, error) {
	expanded := keyFilePath
	if len(keyFilePath) > 0 && keyFilePath[0] == '~' {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("cannot expand home dir: %w", err)
		}
		expanded = filepath.Join(home, keyFilePath[1:])
	}

	data, err := os.ReadFile(expanded)
	if err != nil {
		return nil, fmt.Errorf("failed to read key file: %w", err)
	}

	// Trim whitespace/newlines.
	hexStr := string(data)
	for len(hexStr) > 0 && (hexStr[len(hexStr)-1] == '\n' || hexStr[len(hexStr)-1] == '\r' || hexStr[len(hexStr)-1] == ' ') {
		hexStr = hexStr[:len(hexStr)-1]
	}

	key, err := hex.DecodeString(hexStr)
	if err != nil {
		return nil, fmt.Errorf("key file must contain hex-encoded bytes: %w", err)
	}
	if len(key) != 32 {
		return nil, fmt.Errorf("key must be 32 bytes (256 bits), got %d bytes", len(key))
	}
	return key, nil
}

// encrypt encrypts plaintext using AES-256-GCM and returns the hex-encoded
// ciphertext (nonce prepended).
func encrypt(key []byte, plaintext string) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	nonce := make([]byte, aesGCM.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("failed to generate nonce: %w", err)
	}

	ciphertext := aesGCM.Seal(nonce, nonce, []byte(plaintext), nil)
	return hex.EncodeToString(ciphertext), nil
}

// decrypt decrypts hex-encoded ciphertext (with prepended nonce) using
// AES-256-GCM.
func decrypt(key []byte, ciphertextHex string) (string, error) {
	ciphertext, err := hex.DecodeString(ciphertextHex)
	if err != nil {
		return "", fmt.Errorf("invalid ciphertext encoding: %w", err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	nonceSize := aesGCM.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := aesGCM.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt: %w", err)
	}
	return string(plaintext), nil
}

func runSecretsSet(cmd *cobra.Command, args []string) error {
	keyFile, _ := cmd.Flags().GetString("key-file")
	name := args[0]
	value := args[1]

	key, err := loadKey(keyFile)
	if err != nil {
		return err
	}

	store, err := loadSecretStore()
	if err != nil {
		return err
	}

	encrypted, err := encrypt(key, value)
	if err != nil {
		return fmt.Errorf("encryption failed: %w", err)
	}

	store[name] = encrypted
	if err := saveSecretStore(store); err != nil {
		return err
	}

	fmt.Printf("Secret %q saved successfully.\n", name)
	return nil
}

func runSecretsGet(cmd *cobra.Command, args []string) error {
	keyFile, _ := cmd.Flags().GetString("key-file")
	name := args[0]

	key, err := loadKey(keyFile)
	if err != nil {
		return err
	}

	store, err := loadSecretStore()
	if err != nil {
		return err
	}

	ciphertext, ok := store[name]
	if !ok {
		return fmt.Errorf("secret %q not found", name)
	}

	plaintext, err := decrypt(key, ciphertext)
	if err != nil {
		return fmt.Errorf("decryption failed: %w", err)
	}

	fmt.Println(plaintext)
	return nil
}

func runSecretsList(cmd *cobra.Command, args []string) error {
	store, err := loadSecretStore()
	if err != nil {
		return err
	}

	if len(store) == 0 {
		fmt.Println("No secrets stored.")
		return nil
	}

	fmt.Println("Stored secrets:")
	for name := range store {
		fmt.Printf("  - %s\n", name)
	}
	return nil
}

func runSecretsDelete(cmd *cobra.Command, args []string) error {
	name := args[0]

	store, err := loadSecretStore()
	if err != nil {
		return err
	}

	if _, ok := store[name]; !ok {
		return fmt.Errorf("secret %q not found", name)
	}

	delete(store, name)
	if err := saveSecretStore(store); err != nil {
		return err
	}

	fmt.Printf("Secret %q deleted.\n", name)
	return nil
}
