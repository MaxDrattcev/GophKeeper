package grpcclient

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/MaxDrattcev/GophKeeper/api/proto/gophkeeper"
	"github.com/MaxDrattcev/GophKeeper/internal/config"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/MaxDrattcev/GophKeeper/internal/grpc/dto"
	"github.com/MaxDrattcev/GophKeeper/internal/grpctls"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Client wraps remote gRPC auth and keeper services.
type Client struct {
	conn    *grpc.ClientConn
	auth    gophkeeper.AuthServiceClient
	keeper  gophkeeper.KeeperServiceClient
	timeout time.Duration
}

// New creates a gRPC client connection to the server.
func New(cfg *config.ClientConfig) (*Client, error) {
	creds, err := grpctls.ClientCredentials(cfg.Server.TLS, cfg.Server.Address)
	if err != nil {
		return nil, fmt.Errorf("client tls: %w", err)
	}

	conn, err := grpc.NewClient(
		cfg.Server.Address,
		grpc.WithTransportCredentials(creds),
	)
	if err != nil {
		return nil, fmt.Errorf("connect to server: %w", err)
	}

	return &Client{
		conn:    conn,
		auth:    gophkeeper.NewAuthServiceClient(conn),
		keeper:  gophkeeper.NewKeeperServiceClient(conn),
		timeout: cfg.GetTimeout(),
	}, nil
}

func (c *Client) Close() error {
	if c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

func (c *Client) Register(ctx context.Context, login, password string) error {
	ctx, cancel := c.withTimeout(ctx)
	defer cancel()

	_, err := c.auth.Register(ctx, gophkeeper.RegisterRequest_builder{
		Login:    login,
		Password: password,
	}.Build())
	return err
}

func (c *Client) Login(ctx context.Context, login, password string) (string, string, error) {
	ctx, cancel := c.withTimeout(ctx)
	defer cancel()

	resp, err := c.auth.Login(ctx, gophkeeper.LoginRequest_builder{
		Login:    login,
		Password: password,
	}.Build())
	if err != nil {
		return "", "", err
	}
	return resp.GetAccessToken(), resp.GetRefreshToken(), nil
}

func (c *Client) Refresh(ctx context.Context, refreshToken string) (string, string, error) {
	ctx, cancel := c.withTimeout(ctx)
	defer cancel()

	resp, err := c.auth.Refresh(ctx, gophkeeper.RefreshRequest_builder{
		RefreshToken: refreshToken,
	}.Build())
	if err != nil {
		return "", "", err
	}
	return resp.GetAccessToken(), resp.GetRefreshToken(), nil
}

func (c *Client) Sync(ctx context.Context, accessToken string, since time.Time, localChanges []models.SyncChange) (models.SyncResult, error) {
	ctx, cancel := c.withTimeout(ctx)
	defer cancel()
	ctx = withAuth(ctx, accessToken)

	changes := make([]*gophkeeper.Entry, 0, len(localChanges))
	for _, change := range localChanges {
		changes = append(changes, dto.EntryToProto(models.Entry{
			ID:              change.ID,
			Type:            change.Type,
			Payload:         change.Payload,
			Metadata:        change.Metadata,
			BinaryObjectKey: change.BinaryObjectKey,
			Version:         change.Version,
			Deleted:         change.Deleted,
		}))
	}

	var sinceTS *timestamppb.Timestamp
	if !since.IsZero() {
		sinceTS = timestamppb.New(since)
	}

	resp, err := c.keeper.Sync(ctx, gophkeeper.SyncRequest_builder{
		Since:        sinceTS,
		LocalChanges: changes,
	}.Build())
	if err != nil {
		return models.SyncResult{}, err
	}

	remote, err := entriesFromProto(resp.GetEntries())
	if err != nil {
		return models.SyncResult{}, err
	}

	conflicts, err := entriesFromProto(resp.GetConflicts())
	if err != nil {
		return models.SyncResult{}, err
	}

	applied, err := entriesFromProto(resp.GetApplied())
	if err != nil {
		return models.SyncResult{}, err
	}

	reconciled, err := entriesFromProto(resp.GetReconciled())
	if err != nil {
		return models.SyncResult{}, err
	}

	serverTime := time.Time{}
	if resp.GetServerTime() != nil {
		serverTime = resp.GetServerTime().AsTime()
	}

	return models.SyncResult{
		RemoteChanges: remote,
		Conflicts:     conflicts,
		Applied:       applied,
		Reconciled:    reconciled,
		ServerTime:    serverTime,
	}, nil
}

func entriesFromProto(items []*gophkeeper.Entry) ([]models.Entry, error) {
	result := make([]models.Entry, 0, len(items))
	for _, entry := range items {
		item, err := dto.EntryFromProto(entry)
		if err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, nil
}

func (c *Client) UploadBinary(ctx context.Context, accessToken string, entryID uuid.UUID, reader io.Reader) (string, error) {
	ctx = withAuth(ctx, accessToken)
	stream, err := c.keeper.UploadBinary(ctx)
	if err != nil {
		return "", err
	}

	buf := make([]byte, 64*1024)
	first := true
	for {
		n, readErr := reader.Read(buf)
		if n > 0 {
			chunk := gophkeeper.BinaryChunk_builder{
				Data: append([]byte(nil), buf[:n]...),
			}.Build()
			if first {
				chunk.SetEntryId(entryID.String())
				first = false
			}
			if err := stream.Send(chunk); err != nil {
				return "", err
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return "", readErr
		}
	}

	resp, err := stream.CloseAndRecv()
	if err != nil {
		return "", err
	}
	return resp.GetBinaryObjectKey(), nil
}

func (c *Client) DownloadBinary(ctx context.Context, accessToken string, entryID uuid.UUID, writer io.Writer) error {
	ctx = withAuth(ctx, accessToken)
	stream, err := c.keeper.DownloadBinary(ctx, gophkeeper.DownloadBinaryRequest_builder{
		EntryId: entryID.String(),
	}.Build())
	if err != nil {
		return err
	}

	for {
		chunk, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if len(chunk.GetData()) == 0 {
			continue
		}
		if _, err := writer.Write(chunk.GetData()); err != nil {
			return err
		}
	}
}

func (c *Client) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	if c.timeout <= 0 {
		return context.WithCancel(ctx)
	}
	return context.WithTimeout(ctx, c.timeout)
}

func withAuth(ctx context.Context, accessToken string) context.Context {
	return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+accessToken)
}
