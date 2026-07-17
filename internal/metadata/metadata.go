package metadata

import (
	"context"
	"google.golang.org/grpc/metadata"
)

// CreateUserMetadataContext -
func CreateUserMetadataContext(ownerID, role string) metadata.MD {
	return metadata.New(map[string]string{"owner_id": ownerID, "role": role})
}

// ToMetadataCtx -
func ToMetadataCtx(ctx context.Context, ownerID, role string) context.Context {
	md := CreateUserMetadataContext(ownerID, role)
	return metadata.NewOutgoingContext(ctx, md)
}
