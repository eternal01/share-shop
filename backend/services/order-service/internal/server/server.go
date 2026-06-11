package server

import (
	stdhttp "net/http"

	kratosgrpc "github.com/go-kratos/kratos/v2/transport/grpc"
	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
)

func NewGRPCServer(addr string, registerFunc func(*kratosgrpc.Server)) *kratosgrpc.Server {
	srv := kratosgrpc.NewServer(
		kratosgrpc.Address(addr),
	)
	if registerFunc != nil {
		registerFunc(srv)
	}
	return srv
}

func NewHTTPServer(addr string, registerFunc func(*stdhttp.ServeMux)) *kratoshttp.Server {
	srv := kratoshttp.NewServer(
		kratoshttp.Address(addr),
	)
	mux := stdhttp.NewServeMux()
	if registerFunc != nil {
		registerFunc(mux)
	}
	srv.HandlePrefix("/", mux)
	return srv
}
