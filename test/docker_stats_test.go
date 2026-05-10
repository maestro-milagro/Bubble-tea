package test

import (
	"context"
	"testing"

	"github.com/shirou/gopsutil/v4/docker"
	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go"
)

func TestDockerStats(t *testing.T) {
	ctx := context.Background()

	req := testcontainers.ContainerRequest{
		Image:        "bubble-tea-shit:latest",
		ExposedPorts: []string{"8080/tcp"},
	}

	_, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{ContainerRequest: req, Started: true})
	if err != nil {
		t.Fatal(err)
	}

	dockerContainerID := "0f54ffe80da994b3d6b959f2fe64f8d5aa71160728b64f61bdaeab21b5408457"
	//container.GetContainerID()

	println(dockerContainerID)

	dockerCPU, _ := docker.CgroupCPU(dockerContainerID, "")

	dockerMem, _ := docker.CgroupMemDocker(dockerContainerID)

	assert.False(t, dockerCPU == nil)
	assert.False(t, dockerMem == nil)
}
