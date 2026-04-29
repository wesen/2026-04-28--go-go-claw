# Tasks

## TODO

- [x] Update design guide for pi-coding-agent loop integration and simplified output DB
- [x] Scaffold Go module with Glazed CLI root and HTTP server
- [x] Implement SQLite output DB with messages and events tables
- [x] Implement Docker/pi run orchestration and session-log ingestion
- [x] Add simple web UI dashboard polling events and messages
- [x] Validate, update diary, and commit focused changes
- [x] Add Dockerfile and build target for pi-coding-agent container image
- [x] Mount host pi config/credentials folder into the container with CLI/API options
- [x] Validate Docker command wiring and update design diary
- [x] Add wait mode for CLI end-to-end Docker smoke tests
- [x] Run Dockerized pi smoke test against mounted input SQLite DB
- [x] Fix and validate HTTP API event/message polling from output DB
- [x] Default server/API to a managed output DB under runs-dir
- [x] Stream Docker/pi stdout and stderr into dashboard messages while runs execute
- [x] Update dashboard to start runs and select runs without manually entering output DB/run ID
- [x] Validate default-DB server run and streamed output polling
- [x] Persist pi npm package installs under mounted pi home to reduce container startup time
- [x] Bake pinned configured pi npm packages into Dockerfile instead of installing at container start
- [x] Add devctl plugin/config to build Docker image and supervise dashboard server
- [x] Validate devctl up/status/health and a dashboard-backed smoke run
- [x] Document devctl startup workflow
