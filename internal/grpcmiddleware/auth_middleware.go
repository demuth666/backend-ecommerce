package grpcmiddleware

import (
	"context"
	jwtentity "go-grpc-ecommerce-be/entity/jwt"
	"go-grpc-ecommerce-be/internal/utils"

	gocache "github.com/patrickmn/go-cache"
	"google.golang.org/grpc"
)

type AuthMiddleware struct {
	cacheService *gocache.Cache
}

var publicApis = map[string]bool{
	"/auth.AuthService/Login":                  true,
	"/auth.AuthService/Register":               true,
	"/product.ProductService/GetProduct":       true,
	"/product.ProductService/ListProducts":     true,
	"/product.ProductService/HighlightProduct": true,
}

func (am *AuthMiddleware) Middleware(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {

	if publicApis[info.FullMethod] {
		return handler(ctx, req)
	}
	tokenStr, err := jwtentity.ParseTokenFromContext(ctx)
	if err != nil {
		return nil, err
	}

	_, ok := am.cacheService.Get(tokenStr)
	if ok {
		return nil, utils.UnauthenticatedResponse()
	}

	claims, err := jwtentity.GetClaimsFromToken(tokenStr)
	if err != nil {
		return nil, err
	}

	ctx = claims.SetToContext(ctx)

	res, err := handler(ctx, req)

	return res, err
}

func NewAuthMiddleware(cacheService *gocache.Cache) *AuthMiddleware {
	return &AuthMiddleware{
		cacheService: cacheService,
	}
}
