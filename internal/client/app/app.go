// Package clientapp is the CLI client application layer (CRUD, sync, edit).
package clientapp

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/MaxDrattcev/GophKeeper/internal/client/crypto"
	"github.com/MaxDrattcev/GophKeeper/internal/client/grpcclient"
	"github.com/MaxDrattcev/GophKeeper/internal/client/payload"
	"github.com/MaxDrattcev/GophKeeper/internal/client/storage/sqlite"
	"github.com/MaxDrattcev/GophKeeper/internal/config"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/google/uuid"
)

var (
	ErrNotLoggedIn = errors.New("not logged in: run 'gophkeeper login -l <user> -p <password>'")
	ErrConflict    = errors.New("sync conflict detected")
)

// App is the CLI client application facade.
type App struct {
	cfg       *config.ClientConfig
	log       *slog.Logger
	storage   *sqlite.Storage
	remote    *grpcclient.Client
	cryptoKey []byte
}

// New creates a client application.
func New(cfg *config.ClientConfig, log *slog.Logger) (*App, error) {
	storage, err := sqlite.Open(cfg.Storage.DBPath, cfg.Storage.FilesDir)
	if err != nil {
		return nil, err
	}

	remote, err := grpcclient.New(cfg)
	if err != nil {
		_ = storage.Close()
		return nil, err
	}

	return &App{
		cfg:     cfg,
		log:     log,
		storage: storage,
		remote:  remote,
	}, nil
}

func (a *App) Close() error {
	if a.remote != nil {
		_ = a.remote.Close()
	}
	if a.storage != nil {
		return a.storage.Close()
	}
	return nil
}

func (a *App) Register(ctx context.Context, login, password string) error {
	if err := a.remote.Register(ctx, login, password); err != nil {
		return err
	}
	return a.Login(ctx, login, password)
}

func (a *App) Login(ctx context.Context, login, password string) error {
	access, refresh, err := a.remote.Login(ctx, login, password)
	if err != nil {
		return err
	}

	key, err := crypto.DeriveKey(password, a.cfg.Storage.CryptoSalt)
	if err != nil {
		return err
	}

	a.cryptoKey = key
	if err := a.storage.SaveLastLogin(ctx, login); err != nil {
		return err
	}
	return a.storage.SaveTokens(ctx, sqlite.Tokens{
		AccessToken:  access,
		RefreshToken: refresh,
		UpdatedAt:    time.Now().UTC(),
	})
}

func (a *App) Logout(ctx context.Context) error {
	a.cryptoKey = nil
	return a.storage.ClearTokens(ctx)
}

func (a *App) IsLoggedIn() bool {
	return a.cryptoKey != nil && a.storage.HasTokens(context.Background())
}

// EnsureSession unlocks an existing session or logs in using stored credentials.
func (a *App) EnsureSession(ctx context.Context, login, password string) error {
	if a.IsLoggedIn() {
		return nil
	}
	if password == "" {
		return ErrNotLoggedIn
	}

	if a.storage.HasTokens(ctx) {
		key, err := crypto.DeriveKey(password, a.cfg.Storage.CryptoSalt)
		if err != nil {
			return err
		}
		a.cryptoKey = key
		return nil
	}

	if login == "" {
		var err error
		login, err = a.storage.GetLastLogin(ctx)
		if err != nil {
			return err
		}
	}
	if login == "" {
		return ErrNotLoggedIn
	}

	return a.Login(ctx, login, password)
}

func (a *App) Sync(ctx context.Context) (SyncReport, error) {
	if err := a.requireLogin(); err != nil {
		return SyncReport{}, err
	}

	access, err := a.getAccessToken(ctx)
	if err != nil {
		return SyncReport{}, err
	}

	dirty, err := a.storage.ListDirty(ctx)
	if err != nil {
		return SyncReport{}, err
	}

	dirtyByID := make(map[uuid.UUID]sqlite.LocalEntry, len(dirty))
	localChanges := make([]models.SyncChange, 0, len(dirty))
	for _, entry := range dirty {
		dirtyByID[entry.ID] = entry
		localChanges = append(localChanges, models.SyncChange{
			ID:              entry.ID,
			Type:            entry.Type,
			Payload:         entry.Payload,
			Metadata:        entry.Metadata,
			BinaryObjectKey: entry.BinaryObjectKey,
			Version:         entry.Version,
			Deleted:         entry.Deleted,
		})
	}

	lastSync, err := a.storage.GetLastSync(ctx)
	if err != nil {
		return SyncReport{}, err
	}

	result, err := a.remote.Sync(ctx, access, lastSync, localChanges)
	if err != nil {
		return SyncReport{}, err
	}

	report := SyncReport{
		Applied:    len(result.Applied),
		Reconciled: len(result.Reconciled),
		Remote:     len(result.RemoteChanges),
	}

	for _, entry := range append(result.Applied, result.Reconciled...) {
		if err := a.markEntrySynced(ctx, access, entry); err != nil {
			return SyncReport{}, err
		}
	}

	for _, conflict := range result.Conflicts {
		local := dirtyByID[conflict.ID]
		report.Conflicts = append(report.Conflicts, ConflictDetail{
			EntryID:       conflict.ID,
			Type:          conflict.Type,
			LocalVersion:  local.Version,
			ServerVersion: conflict.Version,
			Reason:        conflictReason(local, conflict),
		})
		if err := a.saveServerEntry(ctx, conflict); err != nil {
			return SyncReport{}, err
		}
	}

	for _, remote := range result.RemoteChanges {
		if err := a.saveServerEntry(ctx, remote); err != nil {
			return SyncReport{}, err
		}
		if remote.Type == models.EntryTypeBinary && remote.BinaryObjectKey != "" && !remote.Deleted {
			if err := a.ensureBinaryDownloaded(ctx, access, remote.ID); err != nil {
				return SyncReport{}, err
			}
		}
	}

	if !result.ServerTime.IsZero() {
		if err := a.storage.SetLastSync(ctx, result.ServerTime); err != nil {
			return SyncReport{}, err
		}
	}

	return report, nil
}

func (a *App) markEntrySynced(ctx context.Context, access string, entry models.Entry) error {
	local, getErr := a.storage.GetEntry(ctx, entry.ID)
	if getErr == nil && local.BinaryLocalPath != "" && entry.BinaryObjectKey == "" {
		entry.BinaryObjectKey = local.BinaryObjectKey
	}
	if err := a.storage.MarkClean(ctx, entry.ID, entry.Version, entry.BinaryObjectKey); err != nil {
		return err
	}

	if entry.Type != models.EntryTypeBinary || entry.Deleted {
		return nil
	}

	local, err := a.storage.GetEntry(ctx, entry.ID)
	if err != nil {
		return err
	}
	if local.BinaryLocalPath == "" || local.BinaryObjectKey != "" {
		return nil
	}

	file, err := os.Open(local.BinaryLocalPath)
	if err != nil {
		return err
	}
	key, err := a.remote.UploadBinary(ctx, access, entry.ID, file)
	_ = file.Close()
	if err != nil {
		return err
	}
	return a.storage.MarkClean(ctx, entry.ID, entry.Version, key)
}

func (a *App) saveServerEntry(ctx context.Context, entry models.Entry) error {
	local := sqlite.LocalEntry{Entry: entry, Dirty: false}
	existing, err := a.storage.GetEntry(ctx, entry.ID)
	if err == nil {
		local.BinaryLocalPath = existing.BinaryLocalPath
		if entry.BinaryObjectKey == "" {
			local.BinaryObjectKey = existing.BinaryObjectKey
		}
	}
	return a.storage.SaveEntry(ctx, local)
}

func (a *App) ensureBinaryDownloaded(ctx context.Context, access string, entryID uuid.UUID) error {
	local, err := a.storage.GetEntry(ctx, entryID)
	if err != nil {
		return err
	}
	if local.BinaryLocalPath != "" {
		if _, err := os.Stat(local.BinaryLocalPath); err == nil {
			return nil
		}
	}
	path, err := a.downloadBinary(ctx, access, entryID)
	if err != nil {
		return err
	}
	local.BinaryLocalPath = path
	local.Dirty = false
	return a.storage.SaveEntry(ctx, local)
}

func conflictReason(local sqlite.LocalEntry, server models.Entry) string {
	switch {
	case local.Deleted && !server.Deleted:
		return "local delete conflicts with active server entry"
	case !local.Deleted && server.Deleted:
		return "local changes conflict with deleted server entry"
	case local.Version == 0 && server.Version > 0:
		return "local unsynced copy differs from server entry"
	default:
		return "concurrent edits detected"
	}
}

func (a *App) List(ctx context.Context, entryType models.EntryType) ([]sqlite.LocalEntry, error) {
	if err := a.requireLogin(); err != nil {
		return nil, err
	}
	return a.storage.ListEntries(ctx, entryType, false)
}

func (a *App) Get(ctx context.Context, id uuid.UUID) (sqlite.LocalEntry, error) {
	if err := a.requireLogin(); err != nil {
		return sqlite.LocalEntry{}, err
	}
	entry, err := a.storage.GetEntry(ctx, id)
	if err != nil {
		return sqlite.LocalEntry{}, err
	}
	if entry.Deleted {
		return sqlite.LocalEntry{}, errors.New("entry not found")
	}
	return entry, nil
}

func (a *App) Delete(ctx context.Context, id uuid.UUID) error {
	if err := a.requireLogin(); err != nil {
		return err
	}
	return a.storage.DeleteEntryLocal(ctx, id)
}

func (a *App) AddCredentials(ctx context.Context, login, password, metadata string) (uuid.UUID, error) {
	raw, err := payload.EncodeCredentials(payload.Credentials{Login: login, Password: password})
	if err != nil {
		return uuid.Nil, err
	}
	return a.addEntry(ctx, models.EntryTypeCredentials, raw, metadata, "", uuid.Nil)
}

func (a *App) AddText(ctx context.Context, text, metadata string) (uuid.UUID, error) {
	raw, err := payload.EncodeText(payload.Text{Data: text})
	if err != nil {
		return uuid.Nil, err
	}
	return a.addEntry(ctx, models.EntryTypeText, raw, metadata, "", uuid.Nil)
}

func (a *App) AddCard(ctx context.Context, number, holder, exp, cvv, metadata string) (uuid.UUID, error) {
	raw, err := payload.EncodeCard(payload.Card{
		Number: number,
		Holder: holder,
		Exp:    exp,
		CVV:    cvv,
	})
	if err != nil {
		return uuid.Nil, err
	}
	return a.addEntry(ctx, models.EntryTypeCard, raw, metadata, "", uuid.Nil)
}

func (a *App) AddBinary(ctx context.Context, filePath, metadata string) (uuid.UUID, error) {
	info, err := os.Stat(filePath)
	if err != nil {
		return uuid.Nil, err
	}
	if info.IsDir() {
		return uuid.Nil, fmt.Errorf("path is directory: %s", filePath)
	}

	raw, err := payload.EncodeBinary(payload.Binary{FileName: filepath.Base(filePath)})
	if err != nil {
		return uuid.Nil, err
	}

	id := uuid.New()
	dest := filepath.Join(a.cfg.Storage.FilesDir, id.String())
	src, err := os.Open(filePath)
	if err != nil {
		return uuid.Nil, err
	}
	defer src.Close()

	dst, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return uuid.Nil, err
	}
	if _, err := dst.ReadFrom(src); err != nil {
		_ = dst.Close()
		return uuid.Nil, err
	}
	if err := dst.Close(); err != nil {
		return uuid.Nil, err
	}

	return a.addEntry(ctx, models.EntryTypeBinary, raw, metadata, dest, id)
}

func (a *App) DecryptPayload(entry sqlite.LocalEntry) ([]byte, error) {
	if err := a.requireLogin(); err != nil {
		return nil, err
	}
	return crypto.DecryptJSON(a.cryptoKey, entry.Payload)
}

func (a *App) DecryptMetadata(entry sqlite.LocalEntry) (string, error) {
	if err := a.requireLogin(); err != nil {
		return "", err
	}
	if len(entry.Metadata) == 0 {
		return "", nil
	}
	return crypto.DecryptString(a.cryptoKey, entry.Metadata)
}

func (a *App) addEntry(ctx context.Context, entryType models.EntryType, raw []byte, metadata, binaryPath string, id uuid.UUID) (uuid.UUID, error) {
	if err := a.requireLogin(); err != nil {
		return uuid.Nil, err
	}

	encryptedPayload, err := crypto.EncryptJSON(a.cryptoKey, raw)
	if err != nil {
		return uuid.Nil, err
	}

	metaBytes, err := payload.EncodeMetadata(metadata)
	if err != nil {
		return uuid.Nil, err
	}
	var encryptedMetadata []byte
	if len(metaBytes) > 0 {
		encryptedMetadata, err = crypto.EncryptJSON(a.cryptoKey, metaBytes)
		if err != nil {
			return uuid.Nil, err
		}
	}

	now := time.Now().UTC()
	if id == uuid.Nil {
		id = uuid.New()
	}

	entry := sqlite.LocalEntry{
		Entry: models.Entry{
			ID:        id,
			Type:      entryType,
			Payload:   encryptedPayload,
			Metadata:  encryptedMetadata,
			Version:   0,
			Deleted:   false,
			CreatedAt: now,
			UpdatedAt: now,
		},
		Dirty:           true,
		BinaryLocalPath: binaryPath,
	}

	if err := a.storage.SaveEntry(ctx, entry); err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

func (a *App) downloadBinary(ctx context.Context, access string, entryID uuid.UUID) (string, error) {
	path := filepath.Join(a.cfg.Storage.FilesDir, entryID.String())
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", err
	}
	defer file.Close()

	if err := a.remote.DownloadBinary(ctx, access, entryID, file); err != nil {
		return "", err
	}
	return path, nil
}

func (a *App) getAccessToken(ctx context.Context) (string, error) {
	tokens, err := a.storage.GetTokens(ctx)
	if err != nil {
		return "", err
	}

	access, refresh, err := a.remote.Refresh(ctx, tokens.RefreshToken)
	if err != nil {
		return tokens.AccessToken, nil
	}

	if err := a.storage.SaveTokens(ctx, sqlite.Tokens{
		AccessToken:  access,
		RefreshToken: refresh,
		UpdatedAt:    time.Now().UTC(),
	}); err != nil {
		return "", err
	}
	return access, nil
}

func (a *App) requireLogin() error {
	if a.cryptoKey == nil {
		return ErrNotLoggedIn
	}
	return nil
}

// RestoreSession loads tokens from storage. Crypto key requires password at login.
func (a *App) HasStoredSession(ctx context.Context) bool {
	return a.storage.HasTokens(ctx)
}

func (a *App) Unlock(ctx context.Context, password string) error {
	if !a.storage.HasTokens(ctx) {
		return ErrNotLoggedIn
	}
	key, err := crypto.DeriveKey(password, a.cfg.Storage.CryptoSalt)
	if err != nil {
		return err
	}
	a.cryptoKey = key
	return nil
}
