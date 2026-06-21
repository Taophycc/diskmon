package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type DiskStats struct {
	name         string
	reads        int
	writes       int
	readSectors  int
	writeSectors int
}

func readDiskstats() []DiskStats {
	data, err := os.ReadFile("/proc/diskstats")
	if err != nil {
		return nil
	}

	var stats []DiskStats
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 14 {
			continue
		}

		name := fields[2]
		if strings.HasPrefix(name, "loop") {
			continue
		}

		reads, _ := strconv.Atoi(fields[3])
		readSectors, _ := strconv.Atoi(fields[5])
		writes, _ := strconv.Atoi(fields[7])
		writeSectors, _ := strconv.Atoi(fields[9])

		stats = append(stats, DiskStats{
			name:         name,
			reads:        reads,
			writes:       writes,
			readSectors:  readSectors,
			writeSectors: writeSectors,
		})
	}
	return stats
}

func main() {
	prev := readDiskstats()
	time.Sleep(1 * time.Second)

	for {
		curr := readDiskstats()

		//fmt.Print("\033[H\033[2J")
		fmt.Print("\033[2J\033[H")
		fmt.Println("DEVICE     READS/s  WRITES/s  READ KB/s  WRITE KB/s")

		for i, c := range curr {
			if i >= len(prev) {
				break
			}
			p := prev[i]

			readRate := c.reads - p.reads
			writeRate := c.writes - p.writes
			readKB := (c.readSectors - p.readSectors) * 512 / 1024
			writeKB := (c.writeSectors - p.writeSectors) * 512 / 1024

			fmt.Printf("%-10s %7d  %8d  %9d  %10d\n",
				c.name, readRate, writeRate, readKB, writeKB)
		}
		prev = curr
		time.Sleep(1 * time.Second)
	}
}
