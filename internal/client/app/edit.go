package clientapp

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/MaxDrattcev/GophKeeper/internal/client/crypto"
	"github.com/MaxDrattcev/GophKeeper/internal/client/payload"
	"github.com/MaxDrattcev/GophKeeper/internal/client/storage/sqlite"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/google/uuid"
)

// EditInput holds optional edit fields. Nil pointer means keep the existing value.
type EditInput struct {
	Metadata     *string
	TextData     *string
	CredLogin    *string
	CredPassword *string
	CardNumber   *string
	CardHolder   *string
	CardExp      *string
	CardCVV      *string
	BinaryFile   *string
}

// EditEntry updates a local entry and marks it dirty for the next sync.
func (a *App) EditEntry(ctx context.Context, id uuid.UUID, input EditInput) error {
	if err := a.requireLogin(); err != nil {
		return err
	}
	if !input.hasChanges() {
		return errors.New("no fields to update")
	}

	entry, err := a.Get(ctx, id)
	if err != nil {
		return err
	}

	updatedRaw, err := a.mergePayload(entry, input)
	if err != nil {
		return err
	}

	metadata, err := a.resolveMetadata(entry, input.Metadata)
	if err != nil {
		return err
	}

	encryptedPayload, err := crypto.EncryptJSON(a.cryptoKey, updatedRaw)
	if err != nil {
		return err
	}

	metaBytes, err := payload.EncodeMetadata(metadata)
	if err != nil {
		return err
	}
	var encryptedMetadata []byte
	if len(metaBytes) > 0 {
		encryptedMetadata, err = crypto.EncryptJSON(a.cryptoKey, metaBytes)
		if err != nil {
			return err
		}
	}

	local := sqlite.LocalEntry{
		Entry: models.Entry{
			ID:              entry.ID,
			Type:            entry.Type,
			Payload:         encryptedPayload,
			Metadata:        encryptedMetadata,
			BinaryObjectKey: entry.BinaryObjectKey,
			Version:         entry.Version,
			Deleted:         false,
			CreatedAt:       entry.CreatedAt,
			UpdatedAt:       time.Now().UTC(),
		},
		Dirty:           true,
		BinaryLocalPath: entry.BinaryLocalPath,
	}

	if input.BinaryFile != nil {
		if entry.Type != models.EntryTypeBinary {
			return fmt.Errorf("binary file can only be updated for binary entries")
		}
		path, err := a.replaceBinaryFile(entry.ID, *input.BinaryFile)
		if err != nil {
			return err
		}
		local.BinaryLocalPath = path
		local.BinaryObjectKey = ""
		name := filepath.Base(*input.BinaryFile)
		updatedRaw, err = payload.EncodeBinary(payload.Binary{FileName: name})
		if err != nil {
			return err
		}
		local.Payload, err = crypto.EncryptJSON(a.cryptoKey, updatedRaw)
		if err != nil {
			return err
		}
	}

	return a.storage.SaveEntry(ctx, local)
}

func (in EditInput) hasChanges() bool {
	return in.Metadata != nil || in.TextData != nil || in.CredLogin != nil ||
		in.CredPassword != nil || in.CardNumber != nil || in.CardHolder != nil ||
		in.CardExp != nil || in.CardCVV != nil || in.BinaryFile != nil
}

func (a *App) mergePayload(entry sqlite.LocalEntry, input EditInput) ([]byte, error) {
	raw, err := a.DecryptPayload(entry)
	if err != nil {
		return nil, err
	}

	switch entry.Type {
	case models.EntryTypeText:
		item, err := payload.DecodeText(raw)
		if err != nil {
			return nil, err
		}
		if input.TextData != nil {
			item.Data = *input.TextData
		}
		return payload.EncodeText(item)
	case models.EntryTypeCredentials:
		item, err := payload.DecodeCredentials(raw)
		if err != nil {
			return nil, err
		}
		if input.CredLogin != nil {
			item.Login = *input.CredLogin
		}
		if input.CredPassword != nil {
			item.Password = *input.CredPassword
		}
		return payload.EncodeCredentials(item)
	case models.EntryTypeCard:
		item, err := payload.DecodeCard(raw)
		if err != nil {
			return nil, err
		}
		if input.CardNumber != nil {
			item.Number = *input.CardNumber
		}
		if input.CardHolder != nil {
			item.Holder = *input.CardHolder
		}
		if input.CardExp != nil {
			item.Exp = *input.CardExp
		}
		if input.CardCVV != nil {
			item.CVV = *input.CardCVV
		}
		return payload.EncodeCard(item)
	case models.EntryTypeBinary:
		if input.BinaryFile != nil {
			return raw, nil
		}
		item, err := payload.DecodeBinary(raw)
		if err != nil {
			return nil, err
		}
		return payload.EncodeBinary(item)
	default:
		return nil, fmt.Errorf("unsupported entry type: %s", entry.Type)
	}
}

func (a *App) resolveMetadata(entry sqlite.LocalEntry, metadata *string) (string, error) {
	if metadata != nil {
		return *metadata, nil
	}
	return a.DecryptMetadata(entry)
}

func (a *App) replaceBinaryFile(entryID uuid.UUID, filePath string) (string, error) {
	info, err := os.Stat(filePath)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return "", fmt.Errorf("path is directory: %s", filePath)
	}

	dest := filepath.Join(a.cfg.Storage.FilesDir, entryID.String())
	src, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer src.Close()

	dst, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", err
	}
	if _, err := dst.ReadFrom(src); err != nil {
		_ = dst.Close()
		return "", err
	}
	if err := dst.Close(); err != nil {
		return "", err
	}
	return dest, nil
}
