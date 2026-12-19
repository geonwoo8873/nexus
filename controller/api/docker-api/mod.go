package dockerapi

import (
	"log"

	"github.com/moby/moby/client"
)

func DockerClient() (*client.Client, error) {
	Client, err := client.New(client.FromEnv)
	if err != nil {
		log.Printf("Error creating Docker client: %v", err)
	}

	return Client, nil
}
