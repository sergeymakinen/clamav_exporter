# ClamAV Exporter

[![Test](https://github.com/sergeymakinen/clamav_exporter/actions/workflows/test.yml/badge.svg)](https://github.com/sergeymakinen/clamav_exporter/actions/workflows/test.yml)
[![codecov](https://codecov.io/gh/sergeymakinen/clamav_exporter/branch/main/graph/badge.svg)](https://codecov.io/gh/sergeymakinen/clamav_exporter)
[![Docker Pulls](https://img.shields.io/docker/pulls/sergeymakinen/clamav_exporter)](https://hub.docker.com/r/sergeymakinen/clamav_exporter)

Export ClamAV daemon stats via a TCP or Unix socket to Prometheus.

To run it:

```bash
make
./clamav_exporter [flags]
```

## Using Docker

You can deploy this exporter using
the [sergeymakinen/clamav_exporter](https://hub.docker.com/r/sergeymakinen/clamav_exporter) Docker image.

For example:

```bash
docker pull sergeymakinen/clamav_exporter

docker run -d -p 9906:9906 sergeymakinen/clamav_exporter \
  --clamav.address tcp://clamav:3310
```

## Exported metrics

| Metric                           | Meaning                                                     | Labels
|----------------------------------|-------------------------------------------------------------|----------------
| clamav_up                        | Was the last scrape successful.                             |
| clamav_version                   | The version of this ClamAV.                                 | version
| clamav_db_version                | Currently installed ClamAV Virus Database version.          |
| clamav_db_timestamp_seconds      | Unix timestamp of the ClamAV Virus Database build time.     |
| clamav_pool_state                | State of the thread pool.                                   | index, primary
| clamav_pool_live_threads         | Number of live threads in the pool.                         | index, primary
| clamav_pool_idle_threads         | Number of idle threads in the pool.                         | index, primary
| clamav_pool_max_threads          | Maximum number of threads in the pool.                      | index, primary
| clamav_pool_idle_timeout_threads | Number of idle timeout threads in the pool.                 | index, primary
| clamav_pool_queue_length         | Number of items in the pool queue.                          | index, primary
| clamav_pool_queue_min_wait_sec   | Minimum time a currently queued item has been waiting.      | index, primary
| clamav_pool_queue_max_wait_sec   | Maximum time a currently queued item has been waiting.      | index, primary
| clamav_pool_queue_avg_wait_sec   | Average time that currently queued items have been waiting. | index, primary
| clamav_memory_heap_bytes         | Number of bytes allocated on the heap.                      |
| clamav_memory_mmap_bytes         | Number of bytes currently allocated using mmap.             |
| clamav_memory_used_bytes         | Number of bytes used by in-use allocations.                 |
| clamav_memory_free_bytes         | Number of bytes in free blocks.                             |
| clamav_memory_releasable_bytes   | Number of bytes releasable at the heap.                     |
| clamav_memory_pools_used_bytes   | Number of bytes currently used by all pools.                |
| clamav_memory_pools_total_bytes  | Number of bytes available to all pools.                     |

### Pool state mapping

| Name    | State value
|---------|-------------
| INVALID | 0
| VALID   | 1
| EXIT    | 2

## Flags

```bash
./clamav_exporter --help
```

* __`clamav.address`:__ ClamAV daemon socket address. Use `tcp://host:port` or
  `unix:///path/to/clamd.sock`. `tcp://127.0.0.1:3310` by default.
* __`clamav.timeout`:__ ClamAV daemon socket timeout.
* __`clamav.retries`:__ ClamAV daemon socket connect retries. `0` by default.
* __`web.listen-address`:__ Address to listen on for web interface and telemetry.
* __`web.telemetry-path`:__ Path under which to expose metrics.
* __`log.level`:__ Logging level. `info` by default.
* __`log.format`:__ Logging format. `logfmt` or `json`. `logfmt` by default.
  Logs are written to stderr.

### TLS and basic authentication

The clamav_exporter supports TLS and basic authentication.
To use TLS and/or basic authentication, you need to pass a configuration file
using the `--web.config.file` parameter. The format of the file is described
[in the exporter-toolkit repository](https://github.com/prometheus/exporter-toolkit/blob/master/docs/web-configuration.md).
