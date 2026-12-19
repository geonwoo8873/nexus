package dockerapi

import (
	"context"
	"fmt"
	"log"

	"github.com/moby/moby/client"
)

func ListContainers() error {
	Client, err := DockerClient()
	if err != nil {
		log.Fatal(err)
		return err
	}

	// List all containers (both stopped and running).
	result, err := Client.ContainerList(context.Background(), client.ContainerListOptions{
		All: true,
	})
	if err != nil {
		log.Fatal(err)
		return err
	}

	// Print each container's ID, status and the image it was created from.
	fmt.Printf("%s  %-22s  %s\n", "ID", "STATUS", "IMAGE")
	for _, ctr := range result.Items {
		fmt.Printf("%s  %-22s  %s\n", ctr.ID, ctr.Status, ctr.Image)
	}

	return nil
}
