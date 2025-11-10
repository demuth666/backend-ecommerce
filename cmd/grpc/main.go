package main

import (
	"context"
	grpcmiddleware "go-grpc-ecommerce-be/internal/grpcmiddleware"
	"go-grpc-ecommerce-be/internal/handler"
	"go-grpc-ecommerce-be/internal/service"
	"go-grpc-ecommerce-be/pb/auth"
	"go-grpc-ecommerce-be/pb/product"
	"go-grpc-ecommerce-be/pkg/database"
	"go-grpc-ecommerce-be/repository"
	"log"
	"net"
	"os"
	"time"

	"github.com/joho/godotenv"
	gocache "github.com/patrickmn/go-cache"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	ctx := context.Background()
	err := godotenv.Load()
	if err != nil {
		log.Panicf("Error loading .env file")
	}

	db, err := database.ConnectDB(ctx, os.Getenv("DB_URI"))
	if err != nil {
		log.Panicf("Failed to connect to database: %v", err)
	}
	log.Println("connected to database")

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Panicf("failed to listen: %v", err)
	}

	cacheService := gocache.New(time.Hour*24, time.Hour)

	authMiddleware := grpcmiddleware.NewAuthMiddleware(cacheService)

	authRepository := repository.NewAuthRepository(db)
	authService := service.NewAuthService(authRepository, cacheService)
	authHandler := handler.NewAuthHandler(authService)

	productRepository := repository.NewProductRepository(db)
	productService := service.NewProductService(productRepository)
	productHandler := handler.NewProductHandler(productService)

	serv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			grpcmiddleware.ErrorMiddleware,
			authMiddleware.Middleware,
		),
	)

	auth.RegisterAuthServiceServer(serv, authHandler)
	product.RegisterProductServiceServer(serv, productHandler)

	if os.Getenv("ENVIRONMENT") == "dev" {
		reflection.Register(serv)
		log.Println("Reflection is registered.")
	}

	log.Println("Serving on 50051")
	if err := serv.Serve(lis); err != nil {
		log.Panicf("Server is error: %v", err)
	}
}
