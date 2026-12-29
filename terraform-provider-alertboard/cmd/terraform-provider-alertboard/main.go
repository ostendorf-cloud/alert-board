// SPDX-License-Identifier: Apache-2.0

// Command terraform-provider-alertboard is the OpenTofu provider for Alert Board. OpenTofu starts
// it. A person only calls `version`.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/ostendorf-cloud/terraform-provider-alertboard/internal/provider"
)

const (
	program = "terraform-provider-alertboard"
	address = "registry.opentofu.org/ostendorf-cloud/alertboard"
)

// Set by the linker: -X main.version=...
var version = "dev"

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "version" || os.Args[1] == "--version") {
		fmt.Println(program, version)
		return
	}
	if err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{Address: address}); err != nil {
		log.Fatal(err)
	}
}
