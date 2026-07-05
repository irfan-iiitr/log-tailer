// Agent entrypoint: receives logs from mock apps over HTTP, filters them,
// and forwards matching lines to the collector over gRPC.
package main

import "fmt"

func main() {
	fmt.Println("logtail agent (stub)")
}
