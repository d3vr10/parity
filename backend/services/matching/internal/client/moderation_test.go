package client_test

import (
	"context"
	"net"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	moderationv1 "github.com/parity/parity/gen/go/parity/moderation/v1"
	"github.com/parity/parity/pkg/service/grpcauth"
	"github.com/parity/parity/services/matching/internal/client"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type moderationStub struct {
	moderationv1.UnimplementedModerationServiceServer
}

func (moderationStub) PairAllowed(_ context.Context, req *moderationv1.PairAllowedRequest) (*moderationv1.PairAllowedResponse, error) {
	if req.GetUserA() == "" || req.GetUserB() == "" || req.GetUserA() == req.GetUserB() {
		return &moderationv1.PairAllowedResponse{Allowed: false}, nil
	}
	return &moderationv1.PairAllowedResponse{Allowed: true}, nil
}

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	root, err := filepath.Abs(filepath.Join(filepath.Dir(file), "..", "..", "..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func startModeration(t *testing.T, root string) (addr string, stop func()) {
	t.Helper()
	registry, err := grpcauth.LoadRegistry(filepath.Join(root, "deploy/compose/service-keys/registry.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	allowlist, err := grpcauth.LoadAllowlist(filepath.Join(root, "deploy/compose/service-keys/allowlist.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := grpc.NewServer(grpc.UnaryInterceptor(grpcauth.UnaryServerInterceptor("moderation", registry, allowlist)))
	moderationv1.RegisterModerationServiceServer(srv, moderationStub{})
	go func() { _ = srv.Serve(lis) }()
	return lis.Addr().String(), func() { srv.Stop() }
}

func TestMatchingCallsModerationThroughAllowlist(t *testing.T) {
	root := repoRoot(t)
	addr, stop := startModeration(t, root)
	defer stop()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	mod, conn, err := client.DialModeration(
		ctx,
		addr,
		filepath.Join(root, "deploy/compose/service-keys/registry.yaml"),
		filepath.Join(root, "deploy/compose/service-keys/allowlist.yaml"),
		"matching",
		filepath.Join(root, "deploy/compose/service-keys/matching.key.pem"),
		"moderation",
	)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	allowed, err := mod.PairAllowed(ctx, "user-a", "user-b")
	if err != nil {
		t.Fatal(err)
	}
	if !allowed {
		t.Fatal("expected pair allowed")
	}
}

func TestCallerNotOnAllowlistRejected(t *testing.T) {
	root := repoRoot(t)
	addr, stop := startModeration(t, root)
	defer stop()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	priv, err := grpcauth.LoadPrivateKey(filepath.Join(root, "deploy/compose/service-keys/profiles.key.pem"))
	if err != nil {
		t.Fatal(err)
	}
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(grpcauth.UnaryClientInterceptor("profiles", priv, "moderation", time.Minute)),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	_, err = moderationv1.NewModerationServiceClient(conn).PairAllowed(ctx, &moderationv1.PairAllowedRequest{
		UserA: "user-a",
		UserB: "user-b",
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("expected PermissionDenied, got %v", err)
	}
}
