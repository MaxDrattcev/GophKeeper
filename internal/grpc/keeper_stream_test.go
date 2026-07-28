package grpc

import (
	"context"
	"io"
	"testing"

	"github.com/MaxDrattcev/GophKeeper/api/proto/gophkeeper"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/google/uuid"
	"google.golang.org/grpc/metadata"
)

type mockUploadStream struct {
	ctx    context.Context
	chunks []*gophkeeper.BinaryChunk
}

func (m *mockUploadStream) Context() context.Context { return m.ctx }

func (m *mockUploadStream) Recv() (*gophkeeper.BinaryChunk, error) {
	if len(m.chunks) == 0 {
		return nil, io.EOF
	}
	chunk := m.chunks[0]
	m.chunks = m.chunks[1:]
	return chunk, nil
}

func (m *mockUploadStream) SendAndClose(*gophkeeper.UploadBinaryResponse) error {
	return nil
}

func (m *mockUploadStream) SetHeader(metadata.MD) error  { return nil }
func (m *mockUploadStream) SendHeader(metadata.MD) error { return nil }
func (m *mockUploadStream) SetTrailer(metadata.MD)       {}
func (m *mockUploadStream) SendMsg(_ any) error          { return nil }
func (m *mockUploadStream) RecvMsg(_ any) error          { return nil }

func TestKeeperUploadBinary(t *testing.T) {
	userID := uuid.New()
	entryID := uuid.New()
	srv := NewKeeperServer(&mockEntryService{
		uploadEntry: models.Entry{ID: entryID, BinaryObjectKey: "user/entry"},
	})

	stream := &mockUploadStream{
		ctx: authCtx(userID),
		chunks: []*gophkeeper.BinaryChunk{
			gophkeeper.BinaryChunk_builder{
				EntryId: entryID.String(),
				Data:    []byte("chunk"),
			}.Build(),
		},
	}

	if err := srv.UploadBinary(stream); err != nil {
		t.Fatalf("upload binary: %v", err)
	}
}

func TestKeeperUploadBinaryMissingEntryID(t *testing.T) {
	userID := uuid.New()
	srv := NewKeeperServer(&mockEntryService{})

	stream := &mockUploadStream{
		ctx: authCtx(userID),
		chunks: []*gophkeeper.BinaryChunk{
			gophkeeper.BinaryChunk_builder{Data: []byte("chunk")}.Build(),
		},
	}

	if err := srv.UploadBinary(stream); err == nil {
		t.Fatal("expected missing entry id error")
	}
}
