# Build Your Own HTTP Server (Go) - Work In Progress 

This project is a high-performance HTTP/1.1 server implementation built from scratch in Go. It focuses on low-level network programming, concurrent connection handling, and advanced performance optimizations through hybrid language integration.

## 🛠 Key Technical Milestones

* **Custom TCP-level Protocol Parsing:** A low-level implementation handling raw TCP streams to parse HTTP requests, headers, and status lines without relying on high-level frameworks.
* **High-Concurrency Engine (Goroutines):** Leveraging Go’s native concurrency model to handle multiple simultaneous client connections efficiently with minimal memory overhead.
* **Performance-Critical Hybrid Module (Rust/C Integration):** A planned optimization layer using CGO or FFI to delegate heavy tasks like Gzip compression to Rust or C, bypassing Go's Garbage Collection for performance-intensive operations.
* **Cloud-Native Infrastructure (Docker & AWS):** Full containerization using optimized multi-stage Docker builds and automated deployment pipelines to AWS (EC2/ECS).

## 📋 Features Overview

* [x] **Basic Go Foundation:** Implementation of Go syntax, structs, and interfaces.
* [ ] **HTTP API Implementation:** Handling JSON payloads and basic routing.
* [ ] **Concurrent Connection Handling:** Managing multiple requests via Goroutines.
* [ ] **Persistent Data Integration:** Connecting the server to a database backend.
* [ ] **Hybrid Performance Module:** Integration of Rust/C for Gzip compression.
* [ ] **Dockerization:** Optimized Dockerfile and Docker-compose setup.
* [ ] **AWS Deployment:** Cloud infrastructure setup including Security Groups and Logging.