package bootstrap

import (
	"context"
	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/encoding/protojson"
	"log"
	"net"
	"net/http"
	"time"
)

func RunGRPC(addr string, server *grpc.Server) {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("gRPC", addr)
	if err := server.Serve(lis); err != nil {
		log.Fatal(err)
	}
}

func Gateway() *runtime.ServeMux {
	return runtime.NewServeMux(runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.JSONPb{MarshalOptions: protojson.MarshalOptions{EmitUnpopulated: true}}))
}

func DialOptions() []grpc.DialOption {
	return []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
}

func RunHTTP(addr, swaggerPath string, mux *runtime.ServeMux, ui bool) error {
	r := chi.NewRouter()
	r.Get("/swagger.json", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, swaggerPath) })
	r.Get("/docs/*", httpSwagger.Handler(httpSwagger.URL("/swagger.json")))
	if ui {
		r.Get("/", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/ui/", http.StatusFound) })
		r.Handle("/ui/*", http.StripPrefix("/ui/", http.FileServer(http.Dir("internal/ui/static"))))
	}
	r.Mount("/", mux)
	server := &http.Server{Addr: addr, Handler: r, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 40 * time.Second}
	log.Println("HTTP", addr)
	return server.ListenAndServe()
}

func Context() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 10*time.Second)
}
