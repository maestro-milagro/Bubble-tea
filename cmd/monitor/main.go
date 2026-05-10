package main

import (
	"fmt"
	"github.com/maestro-milagro/Bubble-tea/internal/ui"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/joho/godotenv"
)

func main() {
	//uc := collector.UsageCollector{}
	//ctx, stop := context.WithCancel(context.Background())
	//stats, errors := uc.StatsPerInterval(ctx, time.Second*2)
	//defer stop()
	//
	//wg := sync.WaitGroup{}
	//wg.Add(2)
	//
	//go func() {
	//	defer wg.Done()
	//
	//	for value := range stats {
	//		fmt.Printf("Использование CPU: %.2f%%, Использование RAM: %v\n", value.CPUUsage, value.MemUsage)
	//	}
	//}()
	//
	//go func() {
	//	defer wg.Done()
	//
	//	for value := range errors {
	//		fmt.Println(value)
	//	}
	//}()
	//
	//wg.Wait()
	_ = godotenv.Load()

	id, err := GetCurrentContainerID()
	if err != nil {
		panic(err)
	}

	files, _ := os.ReadDir("/sys/fs/cgroup")
	for _, f := range files {
		fmt.Println("Found cgroup entry:", f.Name())
	}

	if _, err := tea.NewProgram(
		ui.Model{
			Timeout:           time.Second,
			DockerContainerID: id,
		}).Run(); err != nil {
		fmt.Printf("Uh oh, there was an error: %v\n", err)
		os.Exit(1)
	}

}

func GetCurrentContainerID() (string, error) {
	data, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return "", err
	}

	// В mountinfo ID контейнера обычно находится в путях вроде:
	// .../docker/containers/<ID>/hostname
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if strings.Contains(line, "docker/containers") {
			parts := strings.Split(line, "/")
			for i, part := range parts {
				if part == "containers" && i+1 < len(parts) {
					return parts[i+1], nil
				}
			}
		}
	}
	return "", fmt.Errorf("container id not found in mountinfo")
}
