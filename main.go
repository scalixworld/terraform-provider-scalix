package main

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/scalixworld/terraform-provider-scalix/internal/provider"
)

func main() {
	err := providerserver.Serve(context.Background(), provider.New, providerserver.ServeOpts{
		Address: "registry.terraform.io/scalixworld/scalix",
	})
	if err != nil {
		log.Fatal(err)
	}
}
