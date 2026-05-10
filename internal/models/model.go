package models

type Config struct {
	DockerContainerID string `yaml:"docker_container_id" env:"DOCKER-CONTAINER-ID"`
}

type Stats struct {
	CPUUsage    float64
	MemUsage    float64
	DockerStats DockerStats
}

type DockerStats struct {
	DockerCPU string
	DockerMem float64
}
