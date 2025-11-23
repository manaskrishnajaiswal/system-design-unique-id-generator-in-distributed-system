# System Design: Distributed Unique ID Generator (Twitter Snowflake in Go)

Distributed Unique ID Generator (Twitter Snowflake Algorithm in Go)

A production-grade implementation of the **Twitter Snowflake ID Generator** written in **Go**, packaged with **Docker** and **Docker Compose**, allowing you to run a **distributed, scalable cluster** locally.

This project is designed for **system design practice**, **microservices**, **distributed systems**, and **high-scale ID generation**.

---

## Features

- 64-bit Twitter Snowflake ID format
- Datacenter ID (5 bits)
- Worker/Machine ID (5 bits)
- Timestamp (41 bits)
- Sequence (12 bits, 4096 IDs per ms per worker)
- Distributed cluster using Docker Compose
- API endpoint: `/next-id`
- Fault-tolerant and order-preserving
- Fully stateless and horizontally scalable
- Clean Go implementation

---

## Snowflake 64-bit ID Structure

```
+-----------+--------------------+----------------+--------------+--------------+
| 1 sign bit | 41-bit timestamp | 5-bit datacenter | 5-bit worker | 12-bit sequence |
+-----------+--------------------+----------------+--------------+--------------+
```

## Bit Allocation

| Field         | Bits | Notes                                    |
| ------------- | ---- | ---------------------------------------- |
| Sign          | 1    | Always 0 (positive integer)              |
| Timestamp     | 41   | ms since custom epoch (Nov 4, 2010)      |
| Datacenter ID | 5    | Range: 0–31                              |
| Worker ID     | 5    | Range: 0–31 (per machine instance)       |
| Sequence      | 12   | 0–4095 (4096 unique IDs per ms per node) |

---

## Run Locally (Without Docker)

Start a Snowflake node:

```bash
DATACENTER_ID=1 MACHINE_ID=0 PORT=8080 go run main.go
```

Test:

```bash
curl http://localhost:8080/next-id
```

Run multiple workers:

```bash
DATACENTER_ID=1 MACHINE_ID=1 PORT=8081 go run main.go
DATACENTER_ID=1 MACHINE_ID=2 PORT=8082 go run main.go
```

Each worker generates _globally unique_ IDs.

---

## Run Using Docker

### Build Image

```bash
docker build -t snowflake-go .
```

### Run Container

```bash
docker run -p 8080:8080 -e DATACENTER_ID=1 -e MACHINE_ID=0 snowflake-go
```

---

## Docker Compose — Distributed 3-Node Cluster

Start the full cluster:

```bash
docker compose up -d
```

Check logs:

```bash
docker compose logs -f
```

Stop:

```bash
docker compose down
```

---

## Testing API

Each worker exposes:

```
GET /next-id
```

Example:

```bash
curl http://localhost:8081/next-id
```

Output:

```json
{
  "id": "1466188219133634560"
}
```

---

## Project Structure

```
system-design-unique-id-generator-in-distributed-system/
│
├── docker-compose.yml         # Multi-node Snowflake cluster
├── Dockerfile                 # Go-based builder/runtime
├── go.mod                     # Go module definition
├── main.go                    # REST server + generator wiring
└── snowflake/
    └── generator.go           # Snowflake ID logic
```

---

## Architecture Diagram (Local Cluster)

```
                        +----------------------+
                        |   Load Generator     |
                        +-----------+----------+
                                    |
                                    |
                     +--------------▼-------------+
                     |        Docker Compose      |
                     +--------------+-------------+
                                    |
      +-----------------------------+----------------------------+
      |                             |                            |
+-----▼-------+             +-------▼------+             +-------▼------+
| Snowflake 0 |             | Snowflake 1  |             | Snowflake 2  |
| DC=1 W=0    |             | DC=1 W=1     |             | DC=1 W=2     |
| Port 8080   |             | Port 8081    |             | Port 8082    |
+-------------+             +--------------+             +--------------+
```

Each worker generates IDs independently → **no collisions**.

---

## License

This project is open-source and available under the **MIT License**.

---

## Contributing

Pull requests and suggestions are welcome!
This project is meant to help developers understand:

- Distributed system design
- Clustering logic
- ID generation without centralized coordination

---
