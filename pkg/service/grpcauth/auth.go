package grpcauth

import (
	"context"
	"crypto/ed25519"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"gopkg.in/yaml.v3"
)

const authorizationHeader = "authorization"

type Registry struct {
	keys map[string]ed25519.PublicKey
}

type registryFile struct {
	Services map[string]struct {
		PublicKeyPEM string `yaml:"public_key_pem"`
	} `yaml:"services"`
}

func LoadRegistry(path string) (*Registry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var rf registryFile
	if err := yaml.Unmarshal(data, &rf); err != nil {
		return nil, err
	}
	keys := make(map[string]ed25519.PublicKey, len(rf.Services))
	for name, svc := range rf.Services {
		pub, err := parsePublicKeyPEM(svc.PublicKeyPEM)
		if err != nil {
			return nil, fmt.Errorf("service %q: %w", name, err)
		}
		keys[name] = pub
	}
	return &Registry{keys: keys}, nil
}

func parsePublicKeyPEM(pemStr string) (ed25519.PublicKey, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, fmt.Errorf("invalid PEM")
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	ed, ok := pub.(ed25519.PublicKey)
	if !ok {
		return nil, fmt.Errorf("expected ed25519 public key")
	}
	return ed, nil
}

func LoadPrivateKey(path string) (ed25519.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("invalid PEM")
	}
	if block.Type == "PRIVATE KEY" {
		key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return nil, err
		}
		ed, ok := key.(ed25519.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("expected ed25519 private key")
		}
		return ed, nil
	}
	return ed25519.PrivateKey(block.Bytes), nil
}

type Allowlist struct {
	rules map[string]map[string]struct{}
}

type allowlistFile map[string]map[string][]string

func LoadAllowlist(path string) (*Allowlist, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var raw allowlistFile
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	rules := make(map[string]map[string]struct{})
	for service, methods := range raw {
		for method, callers := range methods {
			key := service + "|" + method
			set := make(map[string]struct{}, len(callers))
			for _, c := range callers {
				set[c] = struct{}{}
			}
			rules[key] = set
		}
	}
	return &Allowlist{rules: rules}, nil
}

func (a *Allowlist) Allowed(calleeService, fullMethod, caller string) bool {
	if a == nil {
		return false
	}
	callers, ok := a.rules[calleeService+"|"+fullMethod]
	if !ok {
		return false
	}
	_, ok = callers[caller]
	return ok
}

type serviceClaims struct {
	jwt.RegisteredClaims
	Service string `json:"svc"`
}

func MintServiceToken(privateKey ed25519.PrivateKey, caller, audience string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := serviceClaims{
		Service: caller,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    caller,
			Subject:   caller,
			Audience:  jwt.ClaimStrings{audience},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)
	return tok.SignedString(privateKey)
}

func bearerFromMD(md metadata.MD) (string, error) {
	vals := md.Get(authorizationHeader)
	if len(vals) == 0 {
		return "", status.Error(codes.Unauthenticated, "missing authorization")
	}
	const prefix = "Bearer "
	v := vals[0]
	if !strings.HasPrefix(v, prefix) {
		return "", status.Error(codes.Unauthenticated, "invalid authorization")
	}
	return strings.TrimPrefix(v, prefix), nil
}

func parseServiceToken(token string, registry *Registry, audience string) (string, error) {
	parsed, err := jwt.ParseWithClaims(token, &serviceClaims{}, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodEdDSA {
			return nil, fmt.Errorf("unexpected signing method")
		}
		claims, ok := t.Claims.(*serviceClaims)
		if !ok {
			return nil, fmt.Errorf("invalid claims")
		}
		pub, ok := registry.keys[claims.Service]
		if !ok {
			return nil, fmt.Errorf("unknown caller")
		}
		return pub, nil
	})
	if err != nil {
		return "", status.Errorf(codes.Unauthenticated, "invalid token: %v", err)
	}
	claims, ok := parsed.Claims.(*serviceClaims)
	if !ok || !parsed.Valid {
	 return "", status.Error(codes.Unauthenticated, "invalid token")
	}
	if !slices.Contains(claims.Audience, audience) {
		return "", status.Error(codes.PermissionDenied, "wrong audience")
	}
	return claims.Service, nil
}

func UnaryServerInterceptor(calleeService string, registry *Registry, allowlist *Allowlist) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if info.FullMethod == "/grpc.health.v1.Health/Check" || info.FullMethod == "/grpc.health.v1.Health/Watch" {
			return handler(ctx, req)
		}
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}
		raw, err := bearerFromMD(md)
		if err != nil {
			return nil, err
		}
		caller, err := parseServiceToken(raw, registry, calleeService)
		if err != nil {
			return nil, err
		}
		if !allowlist.Allowed(calleeService, info.FullMethod, caller) {
			return nil, status.Error(codes.PermissionDenied, "caller not allowed")
		}
		return handler(ctx, req)
	}
}

func UnaryClientInterceptor(caller string, privateKey ed25519.PrivateKey, audience string, ttl time.Duration) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		tok, err := MintServiceToken(privateKey, caller, audience, ttl)
		if err != nil {
			return err
		}
		ctx = metadata.AppendToOutgoingContext(ctx, authorizationHeader, "Bearer "+tok)
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}
