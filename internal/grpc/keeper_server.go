package grpc

import (
	"bytes"
	"context"
	"io"

	"github.com/MaxDrattcev/GophKeeper/api/proto/gophkeeper"
	"github.com/MaxDrattcev/GophKeeper/internal/domain"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/MaxDrattcev/GophKeeper/internal/grpc/authctx"
	"github.com/MaxDrattcev/GophKeeper/internal/grpc/dto"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const binaryChunkSize = 64 * 1024

type KeeperServer struct {
	gophkeeper.UnimplementedKeeperServiceServer
	entryService domain.EntryService
}

func NewKeeperServer(entryService domain.EntryService) *KeeperServer {
	return &KeeperServer{entryService: entryService}
}

func (k *KeeperServer) CreateEntry(ctx context.Context, req *gophkeeper.CreateEntryRequest) (*gophkeeper.CreateEntryResponse, error) {
	userID, err := authctx.UserID(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	entryType := dto.EntryTypeFromProto(req.GetType())
	if entryType == "" {
		return nil, status.Error(codes.InvalidArgument, "entry type is required")
	}

	entry, err := k.entryService.CreateEntry(ctx, userID, models.CreateEntryInput{
		Type:     entryType,
		Payload:  req.GetPayload(),
		Metadata: req.GetMetadata(),
	})
	if err != nil {
		return nil, mapError(err)
	}

	return gophkeeper.CreateEntryResponse_builder{Entry: dto.EntryToProto(entry)}.Build(), nil
}

func (k *KeeperServer) UpdateEntry(ctx context.Context, req *gophkeeper.UpdateEntryRequest) (*gophkeeper.UpdateEntryResponse, error) {
	userID, err := authctx.UserID(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	entryID, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid entry id")
	}
	if req.GetExpectedVersion() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "expected_version must be positive")
	}

	entry, err := k.entryService.UpdateEntry(ctx, userID, models.UpdateEntryInput{
		ID:              entryID,
		Payload:         req.GetPayload(),
		Metadata:        req.GetMetadata(),
		ExpectedVersion: req.GetExpectedVersion(),
	})
	if err != nil {
		return nil, mapError(err)
	}

	return gophkeeper.UpdateEntryResponse_builder{Entry: dto.EntryToProto(entry)}.Build(), nil
}

func (k *KeeperServer) DeleteEntry(ctx context.Context, req *gophkeeper.DeleteEntryRequest) (*gophkeeper.DeleteEntryResponse, error) {
	userID, err := authctx.UserID(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	entryID, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid entry id")
	}

	if err := k.entryService.DeleteEntry(ctx, userID, entryID); err != nil {
		return nil, mapError(err)
	}

	return gophkeeper.DeleteEntryResponse_builder{}.Build(), nil
}

func (k *KeeperServer) GetEntry(ctx context.Context, req *gophkeeper.GetEntryRequest) (*gophkeeper.GetEntryResponse, error) {
	userID, err := authctx.UserID(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	entryID, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid entry id")
	}

	entry, err := k.entryService.GetEntry(ctx, userID, entryID)
	if err != nil {
		return nil, mapError(err)
	}

	return gophkeeper.GetEntryResponse_builder{Entry: dto.EntryToProto(entry)}.Build(), nil
}

func (k *KeeperServer) Sync(ctx context.Context, req *gophkeeper.SyncRequest) (*gophkeeper.SyncResponse, error) {
	userID, err := authctx.UserID(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	localChanges, err := dto.SyncChangesFromProto(req.GetLocalChanges())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	since := req.GetSince().AsTime()
	result, err := k.entryService.Sync(ctx, userID, since, localChanges)
	if err != nil {
		return nil, mapError(err)
	}

	return gophkeeper.SyncResponse_builder{
		Entries:    dto.EntriesToProto(result.RemoteChanges),
		ServerTime: timestamppb.New(result.ServerTime),
		Conflicts:  dto.EntriesToProto(result.Conflicts),
		Applied:    dto.EntriesToProto(result.Applied),
		Reconciled: dto.EntriesToProto(result.Reconciled),
	}.Build(), nil
}

func (k *KeeperServer) UploadBinary(stream gophkeeper.KeeperService_UploadBinaryServer) error {
	ctx := stream.Context()
	userID, err := authctx.UserID(ctx)
	if err != nil {
		return status.Error(codes.Unauthenticated, err.Error())
	}

	var entryID uuid.UUID
	buffer := bytes.NewBuffer(nil)

	for {
		chunk, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return mapInternalError(err)
		}

		if chunk.GetEntryId() != "" {
			parsedID, parseErr := uuid.Parse(chunk.GetEntryId())
			if parseErr != nil {
				return status.Error(codes.InvalidArgument, "invalid entry id")
			}
			entryID = parsedID
		}

		if len(chunk.GetData()) > 0 {
			if _, err := buffer.Write(chunk.GetData()); err != nil {
				return mapInternalError(err)
			}
		}
	}

	if entryID == uuid.Nil {
		return status.Error(codes.InvalidArgument, "entry_id is required")
	}

	entry, err := k.entryService.UploadBinary(ctx, userID, entryID, buffer, int64(buffer.Len()))
	if err != nil {
		return mapError(err)
	}

	return stream.SendAndClose(gophkeeper.UploadBinaryResponse_builder{
		BinaryObjectKey: entry.BinaryObjectKey,
	}.Build())
}

func (k *KeeperServer) DownloadBinary(req *gophkeeper.DownloadBinaryRequest, stream gophkeeper.KeeperService_DownloadBinaryServer) error {
	ctx := stream.Context()
	userID, err := authctx.UserID(ctx)
	if err != nil {
		return status.Error(codes.Unauthenticated, err.Error())
	}

	entryID, err := uuid.Parse(req.GetEntryId())
	if err != nil {
		return status.Error(codes.InvalidArgument, "invalid entry id")
	}

	reader, err := k.entryService.DownloadBinary(ctx, userID, entryID)
	if err != nil {
		return mapError(err)
	}
	defer reader.Close()

	buf := make([]byte, binaryChunkSize)
	for {
		n, readErr := reader.Read(buf)
		if n > 0 {
			if err := stream.Send(gophkeeper.BinaryChunk_builder{
				EntryId: entryID.String(),
				Data:    append([]byte(nil), buf[:n]...),
			}.Build()); err != nil {
				return mapInternalError(err)
			}
		}
		if readErr == io.EOF {
			return nil
		}
		if readErr != nil {
			return mapInternalError(readErr)
		}
	}
}
