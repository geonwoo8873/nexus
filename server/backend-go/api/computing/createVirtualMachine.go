package api

import "log"

func tagCheck(tag string) string {
	if tag == "" || tag == "latest" {
		log.Println("Tag must be specified and should not be 'latest'")
	}

	return tag
}

func statusCheck(vmName, status string) string {
	if status == "" {
		log.Printf("Status must be specified for VM: %s (status: %s)", vmName, status)
	}

	if status == "running" {
		log.Printf("VM: %s is running", vmName)
	}

	if status == "stopped" {
		log.Printf("VM: %s is stopped", vmName)
	}

	if status == "terminated" {
		log.Printf("VM: %s is terminated", vmName)
	}

	return status
}

func ImageCheck(image string) string {
	if image == "" {
		log.Println("Image must be specified")
	}

	return image
}

func CreateVirtualMachine(vmName, image, tag, status, containerPort, hostPort string) *Instance {
	status = statusCheck(vmName, status)
	image = ImageCheck(image)
	tag = tagCheck(tag)

	if containerPort == "" {
		log.Println("ContainerPort must be specified")
	}

	if hostPort == "" {
		log.Println("HostPort must be specified")
	}

	return &Instance{
		VMName:        vmName,
		Image:         image,
		Tag:           tag,
		Status:        status,
		ContainerPort: containerPort,
		HostPort:      hostPort,
	}
}
