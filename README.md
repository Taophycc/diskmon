# diskmon

A real-time disk I/O monitoring tool that reads directly from `/proc/diskstats`.

## What it does

Polls the kernel's disk statistics every second and displays per-device I/O rates including reads/writes per second and throughput in KB/s. Uses delta calculation between readings to show current activity rather than cumulative totals.

## Usage

```bash
go run main.go
```

Press `Ctrl+C` to stop.

## Example output

```
DEVICE     READS/s  WRITES/s  READ KB/s  WRITE KB/s
sda              0        29          0         244
sda1             0        29          0         244
sdb              0         2          0          44
sdb1             0         2          0          44
```

## How it works

`/proc/diskstats` exposes cumulative I/O counters maintained by the kernel. The tool takes two readings one second apart and subtracts the previous from the current to derive per-second rates. Sectors are converted to KB using the standard 512-byte sector size.

## Requirements

- Linux (uses `/proc/diskstats`)
- Go 1.21+