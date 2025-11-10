package handler

import (
	"context"
	"fmt"
	"go-grpc-ecommerce-be/internal/utils"
	"go-grpc-ecommerce-be/pb/service"
)

type IServiceHandler interface {
	HelloWorld(ctx context.Context, request *service.HelloWorldRequest) (*service.HelloWorldResponse, error)
}

type ServiceHandler struct {
	service.UnimplementedHelloWorldServiceServer
}

func (sh *ServiceHandler) HelloWorld(_ context.Context, request *service.HelloWorldRequest) (*service.HelloWorldResponse, error) {
	validationErrors, err := utils.CheckValidation(request)
	if err != nil {
		return nil, err
	}
	if validationErrors != nil {
		return &service.HelloWorldResponse{
			Base: utils.ValidationErrorResponse(validationErrors),
		}, nil
	}

	return &service.HelloWorldResponse{
		Message: fmt.Sprintf("hello %s", request.Name),
		Base:    utils.SuccessResponse("Success"),
	}, nil
}

func NewServiceHandler() *ServiceHandler {
	return &ServiceHandler{}
}
