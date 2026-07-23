// Command extension-sidecar is a public BidSource ExtensionService sample.
//
//	go run . -addr 127.0.0.1:50051
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"time"

	"google.golang.org/grpc"

	extv1 "github.com/naffis/riptide-example-extension-sidecar/gen/riptide/ext/v1"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:50051", "listen address")
	entitlement := flag.String("entitlement", "", "required tenant entitlement feature key (empty = every tenant)")
	budget := flag.Duration("budget", 50*time.Millisecond, "declared latency budget")
	flag.Parse()

	lis, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("listen %s: %v", *addr, err)
	}
	_, _ = fmt.Fprintf(os.Stdout, "LISTENING %s\n", lis.Addr())

	srv := grpc.NewServer()
	extv1.RegisterExtensionServiceServer(srv, &BidSourceServer{
		Name: "sample-bid-source", Entitlement: *entitlement, LatencyBudget: *budget,
	})
	if err := srv.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
