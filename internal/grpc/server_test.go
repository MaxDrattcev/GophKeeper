package grpc

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/MaxDrattcev/GophKeeper/api/proto/gophkeeper"
	"github.com/MaxDrattcev/GophKeeper/internal/domain"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/MaxDrattcev/GophKeeper/internal/grpc/authctx"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type mockUserService struct {
	registerErr error
	loginJWT    models.TokenPair
	loginErr    error
	refreshJWT  models.TokenPair
	refreshErr  error
}

func (m *mockUserService) Register(_ context.Context, _ models.AuthInput) error {
	return m.registerErr
}

func (m *mockUserService) Login(_ context.Context, _ models.AuthInput) (models.TokenPair, error) {
	return m.loginJWT, m.loginErr
}

func (m *mockUserService) RefreshTokens(_ context.Context, _ string) (models.TokenPair, error) {
	return m.refreshJWT, m.refreshErr
}

func TestAuthServerRegisterLoginRefresh(t *testing.T) {
	srv := NewAuthServer(&mockUserService{
		loginJWT:   models.TokenPair{AccessToken: "a", RefreshToken: "r"},
		refreshJWT: models.TokenPair{AccessToken: "a2", RefreshToken: "r2"},
	})

	_, err := srv.Register(context.Background(), gophkeeper.RegisterRequest_builder{Login: "u", Password: "p"}.Build())
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	loginResp, err := srv.Login(context.Background(), gophkeeper.LoginRequest_builder{Login: "u", Password: "p"}.Build())
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if loginResp.GetAccessToken() != "a" {
		t.Fatalf("unexpected login response: %+v", loginResp)
	}

	refreshResp, err := srv.Refresh(context.Background(), gophkeeper.RefreshRequest_builder{RefreshToken: "r"}.Build())
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if refreshResp.GetAccessToken() != "a2" {
		t.Fatalf("unexpected refresh response: %+v", refreshResp)
	}
}

func TestAuthServerValidation(t *testing.T) {
	srv := NewAuthServer(&mockUserService{})

	_, err := srv.Register(context.Background(), gophkeeper.RegisterRequest_builder{Login: "", Password: "p"}.Build())
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("register validation: %v", err)
	}

	_, err = srv.Refresh(context.Background(), gophkeeper.RefreshRequest_builder{}.Build())
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("refresh validation: %v", err)
	}
}

func TestAuthServerMapsErrors(t *testing.T) {
	srv := NewAuthServer(&mockUserService{registerErr: domain.ErrUserExists})
	_, err := srv.Register(context.Background(), gophkeeper.RegisterRequest_builder{Login: "u", Password: "p"}.Build())
	if status.Code(err) != codes.AlreadyExists {
		t.Fatalf("expected already exists, got %v", err)
	}

	srv = NewAuthServer(&mockUserService{loginErr: domain.ErrInvalidCredentials})
	_, err = srv.Login(context.Background(), gophkeeper.LoginRequest_builder{Login: "u", Password: "bad"}.Build())
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("expected unauthenticated login, got %v", err)
	}
	if status.Convert(err).Message() != invalidLoginOrPasswordMsg {
		t.Fatalf("unexpected login error message: %v", err)
	}

	srv = NewAuthServer(&mockUserService{loginErr: domain.ErrUserNotFound})
	_, err = srv.Login(context.Background(), gophkeeper.LoginRequest_builder{Login: "missing", Password: "bad"}.Build())
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("expected unauthenticated for missing user, got %v", err)
	}
	if status.Convert(err).Message() != invalidLoginOrPasswordMsg {
		t.Fatalf("unexpected missing user error message: %v", err)
	}
}

type mockEntryService struct {
	createEntry models.Entry
	createErr   error
	updateEntry models.Entry
	updateErr   error
	getEntry    models.Entry
	getErr      error
	deleteErr   error
	syncResult  models.SyncResult
	syncErr     error
	uploadEntry models.Entry
	uploadErr   error
}

func (m *mockEntryService) CreateEntry(_ context.Context, _ uuid.UUID, _ models.CreateEntryInput) (models.Entry, error) {
	return m.createEntry, m.createErr
}

func (m *mockEntryService) UpdateEntry(_ context.Context, _ uuid.UUID, _ models.UpdateEntryInput) (models.Entry, error) {
	return m.updateEntry, m.updateErr
}

func (m *mockEntryService) DeleteEntry(_ context.Context, _, _ uuid.UUID) error {
	return m.deleteErr
}

func (m *mockEntryService) GetEntry(_ context.Context, _, _ uuid.UUID) (models.Entry, error) {
	return m.getEntry, m.getErr
}

func (m *mockEntryService) Sync(_ context.Context, _ uuid.UUID, _ time.Time, _ []models.SyncChange) (models.SyncResult, error) {
	return m.syncResult, m.syncErr
}

func (m *mockEntryService) UploadBinary(_ context.Context, _, _ uuid.UUID, _ io.Reader, _ int64) (models.Entry, error) {
	return m.uploadEntry, m.uploadErr
}

func (m *mockEntryService) DownloadBinary(_ context.Context, _, _ uuid.UUID) (io.ReadCloser, error) {
	return nil, nil
}

func authCtx(userID uuid.UUID) context.Context {
	return authctx.WithUser(context.Background(), authctx.User{ID: userID, Login: "test"})
}

func TestKeeperServerCreateAndGet(t *testing.T) {
	userID := uuid.New()
	entryID := uuid.New()
	srv := NewKeeperServer(&mockEntryService{
		createEntry: models.Entry{
			ID:      entryID,
			Type:    models.EntryTypeText,
			Payload: []byte("data"),
			Version: 1,
		},
		getEntry: models.Entry{
			ID:      entryID,
			Type:    models.EntryTypeText,
			Payload: []byte("data"),
			Version: 1,
		},
	})

	createResp, err := srv.CreateEntry(authCtx(userID), gophkeeper.CreateEntryRequest_builder{
		Type:    gophkeeper.EntryType_ENTRY_TYPE_TEXT,
		Payload: []byte("data"),
	}.Build())
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if createResp.GetEntry().GetId() != entryID.String() {
		t.Fatalf("unexpected create response: %+v", createResp.GetEntry())
	}

	getResp, err := srv.GetEntry(authCtx(userID), gophkeeper.GetEntryRequest_builder{Id: entryID.String()}.Build())
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if string(getResp.GetEntry().GetPayload()) != "data" {
		t.Fatalf("payload mismatch")
	}
}

func TestKeeperServerRequiresAuth(t *testing.T) {
	srv := NewKeeperServer(&mockEntryService{})
	_, err := srv.CreateEntry(context.Background(), gophkeeper.CreateEntryRequest_builder{
		Type: gophkeeper.EntryType_ENTRY_TYPE_TEXT,
	}.Build())
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("expected unauthenticated, got %v", err)
	}
}

func TestKeeperServerUpdateValidation(t *testing.T) {
	userID := uuid.New()
	srv := NewKeeperServer(&mockEntryService{
		updateEntry: models.Entry{ID: uuid.New(), Version: 2, Payload: []byte("new")},
	})

	_, err := srv.UpdateEntry(authCtx(userID), gophkeeper.UpdateEntryRequest_builder{
		Id:              uuid.New().String(),
		Payload:         []byte("new"),
		ExpectedVersion: 0,
	}.Build())
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected invalid argument for version, got %v", err)
	}
}

func TestKeeperServerSync(t *testing.T) {
	userID := uuid.New()
	srv := NewKeeperServer(&mockEntryService{
		syncResult: models.SyncResult{
			Applied:    []models.Entry{{ID: uuid.New(), Version: 1}},
			ServerTime: time.Now().UTC(),
		},
	})

	resp, err := srv.Sync(authCtx(userID), gophkeeper.SyncRequest_builder{}.Build())
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if len(resp.GetApplied()) != 1 {
		t.Fatalf("expected applied entries, got %d", len(resp.GetApplied()))
	}
}

func TestKeeperServerDeleteAndErrors(t *testing.T) {
	userID := uuid.New()
	entryID := uuid.New()
	srv := NewKeeperServer(&mockEntryService{
		deleteErr: nil,
		getErr:    domain.ErrEntryNotFound,
	})

	_, err := srv.DeleteEntry(authCtx(userID), gophkeeper.DeleteEntryRequest_builder{Id: entryID.String()}.Build())
	if err != nil {
		t.Fatalf("delete: %v", err)
	}

	_, err = srv.GetEntry(authCtx(userID), gophkeeper.GetEntryRequest_builder{Id: "bad-id"}.Build())
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected invalid id, got %v", err)
	}

	_, err = srv.GetEntry(authCtx(userID), gophkeeper.GetEntryRequest_builder{Id: entryID.String()}.Build())
	if status.Code(err) != codes.NotFound {
		t.Fatalf("expected not found, got %v", err)
	}

	_, err = srv.CreateEntry(authCtx(userID), gophkeeper.CreateEntryRequest_builder{
		Type: gophkeeper.EntryType_ENTRY_TYPE_UNSPECIFIED,
	}.Build())
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected invalid type, got %v", err)
	}
}

func TestValidateAuth(t *testing.T) {
	if err := validateAuth("", "p"); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected login required")
	}
	if err := validateAuth("u", ""); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected password required")
	}
	if err := validateAuth("u", "p"); err != nil {
		t.Fatalf("expected valid auth")
	}
}
