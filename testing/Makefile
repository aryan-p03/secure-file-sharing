COMPOSE := docker compose -f ../compose.yml -f compose.yml
K6_CMD := k6 run --out influxdb=http://influxdb:8086/k6 /work/testing/perf/flows.js
BASE_ENV := -e PERF_BASE_URL=http://backend:8080
RUN_ENV = \
	-e PERF_PROFILE=$(PROFILE) \
	-e PERF_EXECUTOR=$(PERF_EXECUTOR) \
	-e PERF_TEST_RUN_ID=$(RUN_NAME_EFFECTIVE)-$$(date +%Y%m%d%H%M%S) \
	-e RUN_UPLOAD_FLOW=$(UPLOAD) \
	-e RUN_DOWNLOAD_FLOW=$(DOWNLOAD)

PROFILE ?= low
PERF_EXECUTOR ?= ramping-vus
RUN_NAME ?=
RUN_NAME_EFFECTIVE = $(if $(RUN_NAME),$(RUN_NAME),$(PROFILE))
UPLOAD ?= true
DOWNLOAD ?= true

.PHONY: perf-up
perf-up:
	$(COMPOSE) up --build -d
	$(COMPOSE) run --rm migrate up

.PHONY: perf-observability-up
perf-observability-up:
	$(COMPOSE) up -d influxdb grafana

.PHONY: perf-observability-down
perf-observability-down:
	$(COMPOSE) stop grafana influxdb

.PHONY: perf-reset
perf-reset:
	$(COMPOSE) down --remove-orphans
	$(MAKE) perf-up

.PHONY: perf-reset-hard
perf-reset-hard:
	$(COMPOSE) down -v --remove-orphans
	$(MAKE) perf-up

.PHONY: perf-generate-fixtures
perf-generate-fixtures:
	sh ./perf/generate-fixtures.sh

.PHONY: perf-verify-data
perf-verify-data:
	@test -f ./perf/.fixtures/small_256kb.bin
	@test -f ./perf/.fixtures/medium_1mb.bin
	@test -f ./perf/.fixtures/large_5mb.bin

.PHONY: perf-run
perf-run: perf-reset perf-observability-up perf-generate-fixtures perf-verify-data
	$(COMPOSE) run --rm $(BASE_ENV) $(RUN_ENV) $(K6_CMD)

.PHONY: perf-run-smoke
perf-run-smoke:
	$(MAKE) perf-run PROFILE=smoke RUN_NAME=smoke UPLOAD=true DOWNLOAD=true

.PHONY: perf-run-low
perf-run-low:
	$(MAKE) perf-run PROFILE=low RUN_NAME=low UPLOAD=true DOWNLOAD=true

.PHONY: perf-run-moderate
perf-run-moderate:
	$(MAKE) perf-run PROFILE=moderate RUN_NAME=moderate UPLOAD=true DOWNLOAD=true

.PHONY: perf-run-stress
perf-run-stress:
	$(MAKE) perf-run PROFILE=stress RUN_NAME=stress UPLOAD=true DOWNLOAD=true

.PHONY: perf-run-low-upload
perf-run-low-upload:
	$(MAKE) perf-run PROFILE=low RUN_NAME=low-upload UPLOAD=true DOWNLOAD=false

.PHONY: perf-run-low-download
perf-run-low-download:
	$(MAKE) perf-run PROFILE=low RUN_NAME=low-download UPLOAD=false DOWNLOAD=true

.PHONY: perf-run-moderate-upload
perf-run-moderate-upload:
	$(MAKE) perf-run PROFILE=moderate RUN_NAME=moderate-upload UPLOAD=true DOWNLOAD=false

.PHONY: perf-run-moderate-download
perf-run-moderate-download:
	$(MAKE) perf-run PROFILE=moderate RUN_NAME=moderate-download UPLOAD=false DOWNLOAD=true

.PHONY: perf-run-stress-upload
perf-run-stress-upload:
	$(MAKE) perf-run PROFILE=stress RUN_NAME=stress-upload UPLOAD=true DOWNLOAD=false

.PHONY: perf-run-stress-download
perf-run-stress-download:
	$(MAKE) perf-run PROFILE=stress RUN_NAME=stress-download UPLOAD=false DOWNLOAD=true

.PHONY: perf-history-list
perf-history-list: perf-observability-up
	$(COMPOSE) exec influxdb influx -database k6 -execute "SHOW TAG VALUES FROM endpoint_latency WITH KEY = test_run_id"

.PHONY: perf-history-delete-run
perf-history-delete-run: perf-observability-up
	@test -n "$(RUN_NAME)" || (echo "RUN_NAME is required. Example: make perf-history-delete-run RUN_NAME=smoke-YYYYMMDDHHMMSS" && exit 1)
	$(COMPOSE) exec influxdb influx -database k6 -execute "DROP SERIES FROM /.*/ WHERE test_run_id='$(RUN_NAME)'"

.PHONY: perf-history-clear
perf-history-clear: perf-observability-up
	$(COMPOSE) exec influxdb influx -execute "DROP DATABASE k6"
	$(COMPOSE) exec influxdb influx -execute "CREATE DATABASE k6"