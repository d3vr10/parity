package health

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
)

const checkTimeout = time.Second

// Check is a readiness dependency. Return nil if this process can take traffic.
type Check func(context.Context) error

// Named is a labeled Check used in Combine.
type Named struct {
	Name string
	Fn   Check
}

// Combine runs checks in parallel and returns the first error (fast k8s probes).
func Combine(checks ...Named) Check {
	return func(ctx context.Context) error {
		type result struct{ err error }
		ch := make(chan result, len(checks))
		n := 0
		for _, c := range checks {
			if c.Fn == nil {
				continue
			}
			n++
			go func(c Named) {
				cctx, cancel := context.WithTimeout(ctx, checkTimeout)
				defer cancel()
				err := c.Fn(cctx)
				if err != nil {
					name := c.Name
					if name == "" {
						name = "check"
					}
					ch <- result{fmt.Errorf("%s: %w", name, err)}
					return
				}
				ch <- result{}
			}(c)
		}
		var first error
		for i := 0; i < n; i++ {
			if r := <-ch; r.err != nil && first == nil {
				first = r.err
			}
		}
		return first
	}
}

func liveness(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func readiness(ready Check) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if ready != nil {
			if err := ready(r.Context()); err != nil {
				http.Error(w, err.Error(), http.StatusServiceUnavailable)
				return
			}
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}
}

// Mount registers Kubernetes probe routes on mux:
//
//	GET /healthz  liveness (process up; no dependencies)
//	GET /livez    alias of /healthz
//	GET /readyz   readiness (local dependencies this replica owns)
func Mount(mux *http.ServeMux, ready Check) {
	mux.HandleFunc("/healthz", liveness)
	mux.HandleFunc("/livez", liveness)
	mux.HandleFunc("/readyz", readiness(ready))
}

// HTTPHandler serves only the probe routes (HTTP-only services).
func HTTPHandler(ready Check) http.Handler {
	mux := http.NewServeMux()
	Mount(mux, ready)
	return mux
}

// RegisterGRPC registers grpc.health.v1.Health. Check uses ready so kube grpc probes
// match HTTP /readyz. Health RPCs are not service-authenticated.
func RegisterGRPC(s *grpc.Server, ready ...Check) {
	var fn Check
	if len(ready) > 0 {
		fn = ready[0]
	}
	grpc_health_v1.RegisterHealthServer(s, &grpcHealthServer{ready: fn})
}

type grpcHealthServer struct {
	grpc_health_v1.UnimplementedHealthServer
	ready Check
}

func (s *grpcHealthServer) Check(ctx context.Context, _ *grpc_health_v1.HealthCheckRequest) (*grpc_health_v1.HealthCheckResponse, error) {
	if s.ready != nil {
		if err := s.ready(ctx); err != nil {
			return &grpc_health_v1.HealthCheckResponse{Status: grpc_health_v1.HealthCheckResponse_NOT_SERVING}, nil
		}
	}
	return &grpc_health_v1.HealthCheckResponse{Status: grpc_health_v1.HealthCheckResponse_SERVING}, nil
}

func (grpcHealthServer) Watch(*grpc_health_v1.HealthCheckRequest, grpc_health_v1.Health_WatchServer) error {
	return status.Error(codes.Unimplemented, "watch not supported")
}

// DialGRPCHealth checks another service's gRPC health endpoint (gateway readiness).
func DialGRPCHealth(ctx context.Context, target string) error {
	if target == "" {
		return errors.New("empty grpc address")
	}
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, checkTimeout)
		defer cancel()
	}
	conn, err := grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer conn.Close()
	client := grpc_health_v1.NewHealthClient(conn)
	resp, err := client.Check(ctx, &grpc_health_v1.HealthCheckRequest{})
	if err != nil {
		return err
	}
	if resp.GetStatus() != grpc_health_v1.HealthCheckResponse_SERVING {
		return fmt.Errorf("%s not serving", strings.TrimSpace(target))
	}
	return nil
}
