package collector

import (
	"context"
	"time"

	"github.com/maestro-milagro/Bubble-tea/internal/models"

	"github.com/shirou/gopsutil/cpu"
	"github.com/shirou/gopsutil/docker"
	"github.com/shirou/gopsutil/mem"
)

type MetricCollector interface {
	GetStats() (models.Stats, error)
}

type UsageCollector struct {
}

func (uc *UsageCollector) GetStats(ctx context.Context, dockerContainerID string) (models.Stats, error) {
	statsChan := make(chan models.Stats, 1)
	errChan := make(chan error, 1)

	go func() {
		memoryUse, err := mem.VirtualMemory()
		if err != nil {
			errChan <- err
		}

		cpuUse, err := cpu.Percent(time.Millisecond*200, false)
		if err != nil {
			errChan <- err
		}

		//		dockerCPU, err := docker.CgroupCPU(dockerContainerID, "")
		dockerCPU, err := docker.CgroupCPU("", "/sys/fs/cgroup")

		if err != nil {
			errChan <- err
		}

		//		dockerMem, err := docker.CgroupMemDocker(dockerContainerID)
		dockerMem, err := docker.CgroupMemDocker("")
		if err != nil {
			errChan <- err
		}

		statsChan <- models.Stats{
			MemUsage: memoryUse.UsedPercent,
			CPUUsage: cpuUse[0],
			DockerStats: models.DockerStats{
				DockerCPU: dockerCPU.CPU,
				DockerMem: float64(dockerMem.MemUsageInBytes),
			},
		}
	}()

	select {
	case <-ctx.Done():
		return models.Stats{}, models.ErrStatsTimeout
	case val := <-statsChan:
		return val, nil
	case err := <-errChan:
		return models.Stats{}, err
	}
}

//func (uc *UsageCollector) StatsPerInterval(ctx context.Context, interval time.Duration) (<-chan models.Stats, <-chan error) {
//	statsChan := make(chan models.Stats)
//	errChan := make(chan error)
//
//	go func() {
//		ticker := time.Ticker{C: time.Tick(interval)}
//		defer ticker.Stop()
//
//		for {
//			select {
//			case <-ticker.C:
//				stats, err := uc.GetStats()
//				if err != nil {
//					errChan <- err
//					close(statsChan)
//					close(errChan)
//					return
//				}
//
//				statsChan <- stats
//			case <-ctx.Done():
//				close(statsChan)
//				close(errChan)
//				return
//			}
//		}
//	}()
//
//	return statsChan, errChan
//}
