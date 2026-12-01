# Software Design Document (SDD)
## Image Processing Service

## 1. Introduction

### 1.1. Purpose

Describe the architecture, components, data model, API endpoints and processing workflows of the Image Processing Service. The design follows the eight agreed user stories and uses Hexagonal Architecture (Ports and Adapters).

### 1.2. Scope

- User registration and authentication.
- Image uploading, listing, viewing and downloading.
- Nine image transformation operations.
- Asynchronous processing using a Go worker pool.
- Caching of previously transformed images.
- Basic rate limiting.

The backend is a single application without microservices, distributed workers or external message brokers.

## 2. Technology Stack

| Component | Technology |
|---|---|
| Backend | Go |
| HTTP API | Go `net/http` |
| Frontend | React |
| Database | PostgreSQL |
| Image storage | Local file system |
| Authentication | JWT |
| Password hashing | bcrypt |
| Image processing | Go image-processing packages |
| Asynchronous processing | Goroutines and buffered channels |
| Caching | PostgreSQL and stored image files |
| Rate limiting | In-memory rate limiter |
| API format | REST / JSON / Multipart |

PostgreSQL, React, local storage and `net/http` are proposed implementation choices.

## 3. System Architecture

### 3.1. High-Level Architecture

```mermaid
flowchart TD
    UI[React Frontend] -->|REST API| H
    subgraph Backend[Go Backend Application]
        H[HTTP Handlers and Middleware] --> S[Application Services]
        S --> Q[Buffered Job Channel]
        Q --> W[Worker Pool]
        W -->|Process job| S
    end
    S --> DB[(PostgreSQL)]
    S --> FS[Local Image Files]
```

### 3.2. Hexagonal Architecture

```mermaid
flowchart TD
    H[HTTP Adapter] --> IP[Inbound Ports]
    W[Worker Adapter] --> IP
    IP --> A[Application Services]
    A --> D[Domain: User, Image, Job]
    A --> OP[Outbound Ports]
    OP --> P[PostgreSQL Adapter]
    OP --> F[File Storage Adapter]
    OP --> I[Image Processor Adapter]
    OP --> Q[Channel Queue Adapter]
    OP --> SEC[Security Adapters]
```

The arrows represent runtime calls through ports, not necessarily Go package imports.

| Layer | Responsibility |
|---|---|
| Domain | Entities, domain rules and data structures. |
| Application | Use cases and orchestration. |
| Ports | Inbound and outbound interface contracts, in a separate package. |
| Adapters | HTTP handling, database access, storage, processing and job execution. |

**Dependency rule:** `domain` is independent. `ports` may import `domain` but not `application` or adapters. `application` imports `domain` and `ports`. Adapters depend on the inner contracts and implement outbound interfaces or call inbound interfaces. `main.go` wires concrete dependencies together. Neither domain nor application imports infrastructure adapters.

## 4. Project Structure

```text
image-processing-service/
├── backend/
│   ├── cmd/
│   │   └── server/
│   │       └── main.go
│   ├── internal/
│   │   ├── domain/
│   │   │   ├── user.go
│   │   │   ├── image.go
│   │   │   └── job.go
│   │   ├── ports/
│   │   │   ├── inbound.go
│   │   │   ├── outbound.go
│   │   │   └── types.go
│   │   ├── application/
│   │   │   ├── auth_service.go
│   │   │   ├── image_service.go
│   │   │   └── transform_service.go
│   │   └── adapters/
│   │       ├── inbound/
│   │       │   ├── http/
│   │       │   │   ├── auth_handler.go
│   │       │   │   ├── image_handler.go
│   │       │   │   ├── transform_handler.go
│   │       │   │   ├── middleware.go
│   │       │   │   └── router.go
│   │       │   └── worker/
│   │       │       └── pool.go
│   │       └── outbound/
│   │           ├── postgres/
│   │           ├── storage/
│   │           ├── processor/
│   │           ├── security/
│   │           └── queue/
│   ├── migrations/
│   ├── storage/
│   │   ├── originals/
│   │   └── processed/
│   ├── go.mod
│   ├── go.sum
│   └── .env.example
├── frontend/
│   ├── src/
│   ├── public/
│   └── package.json
├── docker-compose.yml
└── README.md
```

The repository is a monorepo with independent Go and React applications. Hexagonal Architecture applies only to the backend. Both applications can be developed, built, tested and deployed independently.

`backend/internal/ports` is a sibling of `backend/internal/application`, not a subfolder of it. Shared port input/output types (`UploadInput`, `TransformInput`, `ImageFile`) live in `ports/types.go`; domain entities live in `domain`. This avoids circular imports.

## 5. Component Design

### 5.1. Application Services

| Service | Methods | User stories |
|---|---|---|
| AuthService | Register, Login | US-001, US-002 |
| ImageService | Upload, List, Get, Download | US-004, US-005, US-006, US-008 |
| TransformService | Submit, Process, GetJob | US-007 |

Logout is handled by the frontend by removing the JWT.

### 5.2. Inbound Ports

Defined in `backend/internal/ports/inbound.go`.

| Port | Operations | Consumer |
|---|---|---|
| AuthUseCase | Register, Login | HTTP adapter |
| ImageUseCase | Upload, List, Get, Download | HTTP adapter |
| TransformUseCase | Submit, GetJob | HTTP adapter |
| JobProcessor | Process | Worker adapter |

The HTTP handler calls `Submit()` to accept a transformation request. The worker calls `Process()` to execute it.

### 5.3. Outbound Ports

Defined in `backend/internal/ports/outbound.go`.

| Port | Responsibility | Adapter |
|---|---|---|
| UserRepository | Store and retrieve users | PostgreSQL |
| ImageRepository | Store and retrieve metadata and cached results | PostgreSQL |
| JobRepository | Store jobs and update statuses | PostgreSQL |
| FileStorage | Save and retrieve image files | Local file system |
| ImageProcessor | Apply transformations | Go image libraries |
| JobQueue | Submit jobs for processing | Buffered Go channel |
| PasswordHasher | Hash and verify passwords | bcrypt |
| TokenProvider | Generate and validate JWTs | JWT adapter |

The application works with these interfaces rather than concrete implementations.

## 6. Data Design

### 6.1. Entity Relationship Diagram

```mermaid
erDiagram
    USERS ||--o{ IMAGES : owns
    USERS ||--o{ JOBS : submits
    IMAGES ||--o{ JOBS : source_of
    IMAGES o|--o{ JOBS : result_of
    IMAGES o|--o{ IMAGES : original_of
    USERS {
        uuid id PK
        string username UK
        string password_hash
        timestamp created_at
    }
    IMAGES {
        uuid id PK
        uuid user_id FK
        uuid original_image_id FK
        string filename
        string storage_path
        string format
        int width
        int height
        bigint size
        string cache_key
        timestamp created_at
    }
    JOBS {
        uuid id PK
        uuid user_id FK
        uuid image_id FK
        uuid result_image_id FK
        jsonb transformations
        string status
        timestamp created_at
        timestamp updated_at
    }
```

### 6.2. Users Table

| Column | Type | Description |
|---|---|---|
| id | UUID | Primary key |
| username | VARCHAR | Unique username |
| password_hash | VARCHAR | Hashed password |
| created_at | TIMESTAMP | Creation time |

### 6.3. Images Table

| Column | Type | Description |
|---|---|---|
| id | UUID | Primary key |
| user_id | UUID | Image owner |
| original_image_id | UUID, nullable | Source image for a processed result |
| filename | VARCHAR | Image filename |
| storage_path | VARCHAR | Physical file location |
| format | VARCHAR | JPEG or PNG |
| width | INTEGER | Image width |
| height | INTEGER | Image height |
| size | BIGINT | File size in bytes |
| cache_key | VARCHAR, nullable | Transformation identifier |
| created_at | TIMESTAMP | Creation time |

Original and processed images share the same table. A null `original_image_id` identifies an original uploaded image; otherwise the record is a processed image.

### 6.4. Jobs Table

| Column | Type | Description |
|---|---|---|
| id | UUID | Primary key |
| user_id | UUID | Job owner |
| image_id | UUID | Source image |
| result_image_id | UUID, nullable | Processed image |
| transformations | JSONB | Transformation parameters |
| status | VARCHAR | Current job status |
| created_at | TIMESTAMP | Creation time |
| updated_at | TIMESTAMP | Last update time |

### 6.5. Job Statuses

```mermaid
stateDiagram-v2
    [*] --> Pending
    Pending --> Processing
    Pending --> Failed: Queue full
    Processing --> Completed
    Processing --> Failed
    Completed --> [*]
    Failed --> [*]
```

| Status | Meaning |
|---|---|
| Pending | Waiting in the channel. |
| Processing | A worker is processing the image. |
| Completed | Result is stored and ready. |
| Failed | Processing or submission encountered an error. |

Cached requests can create a job directly in Completed status. Failed is a minimal terminal state so the frontend does not wait indefinitely. No automatic retries are required.

## 7. REST API Design

All endpoints use the `/api/v1` prefix.

### 7.1. Authentication

| Method | Endpoint | Purpose |
|---|---|---|
| POST | `/auth/register` | Register and return JWT |
| POST | `/auth/login` | Authenticate and return JWT |

### 7.2. Image Management

| Method | Endpoint | Purpose |
|---|---|---|
| POST | `/images` | Upload image |
| GET | `/images` | List original images |
| GET | `/images/{id}` | Retrieve metadata |
| GET | `/images/{id}/file` | Retrieve image for preview |
| GET | `/images/{id}/download` | Download image |

Pagination uses the `page` and `limit` query parameters (for example, page 1 and 12 images per page).

Upload uses `multipart/form-data`. Preview and download return binary image content.

### 7.3. Image Transformation

| Method | Endpoint | Purpose |
|---|---|---|
| POST | `/images/{id}/transform` | Submit transformation job |
| GET | `/jobs/{id}` | Retrieve job status and result |

#### Transformation Request

The JSON request contains a `transformations` object with the selected operations and their parameters, as defined in Section 12.

#### Transformation Response — HTTP 202 Accepted

Response fields: `job_id`, `status` (job status).

#### Job Status Response — HTTP 200 OK

Response fields: `job_id`, `status` (job status), `result_image_id`.

The frontend uses `result_image_id` to retrieve the processed image and metadata. Example IDs are illustrative; stored IDs are UUIDs.

## 8. Main Processing Workflows

### 8.1. Registration and Login

```mermaid
sequenceDiagram
    participant C as Client
    participant H as HTTP Handler
    participant A as Auth Service
    participant DB as User Repository
    C->>H: Username and password
    H->>A: Register or Login
    alt Register
        Note over A: Hash password
        A->>DB: Create user
        DB-->>A: User
    else Login
        A->>DB: Retrieve user
        DB-->>A: User
        Note over A: Verify password
    end
    Note over A: Generate JWT
    A-->>H: JWT
    H-->>C: Authentication response
```

JWT middleware validates the token and extracts the user ID for subsequent authenticated requests.

### 8.2. Upload Image

```mermaid
sequenceDiagram
    participant C as Client
    participant H as HTTP Handler
    participant S as Image Service
    participant FS as File Storage
    participant DB as Image Repository
    C->>H: Upload image
    H->>S: Upload(userID, image)
    Note over S: Validate image and extract metadata
    S->>FS: Save original file
    FS-->>S: File saved
    S->>DB: Save metadata
    DB-->>S: Image record
    S-->>H: Image metadata
    H-->>C: 201 Created
```

### 8.3. Submit Transformation

```mermaid
sequenceDiagram
    participant C as Client
    participant H as HTTP Handler
    participant S as Transform Service
    participant DB as PostgreSQL
    participant Q as Job Channel
    C->>H: Submit transformation
    Note over H: Authenticate and rate limit
    H->>S: Submit(userID, imageID, options)
    S->>DB: Verify ownership and check cache
    alt Cached result exists
        S->>DB: Create completed job with existing result
        S-->>H: Completed job
        H-->>C: 200 OK
    else No cached result
        S->>DB: Create pending job
        S->>Q: Enqueue job ID
        S-->>H: Pending job
        H-->>C: 202 Accepted
    end
```

The request returns without waiting for processing. A cached result does not require a worker.

### 8.4. Background Image Processing

```mermaid
sequenceDiagram
    participant Q as Job Channel
    participant W as Worker
    participant S as Transform Service
    participant DB as PostgreSQL
    participant FS as File Storage
    participant P as Image Processor
    Q-->>W: Job ID
    W->>S: Process(jobID)
    S->>DB: Load job and set Processing
    S->>FS: Read source image
    FS-->>S: Image data
    S->>P: Apply transformations
    P-->>S: Processed image
    S->>FS: Save processed image
    S->>DB: Save image metadata
    S->>DB: Set Completed and result ID
    S-->>W: Processing finished
    Note over W: Wait for next job
```

The worker calls an application use case. It does not directly query the database or perform transformations or storage operations.

## 9. Worker Pool Design

### 9.1. Structure

```mermaid
flowchart TD
    S[TransformService.Submit] --> Q[Buffered channel: capacity 100]
    Q --> W1[Worker 1]
    Q --> W2[Worker 2]
    Q --> W3[Worker 3]
    W1 --> P[TransformService.Process]
    W2 --> P
    W3 --> P
```

| Configuration | Initial value |
|---|---:|
| Number of workers | 3 |
| Channel capacity | 100 jobs |

Both values are configurable.

### 9.2. Worker Pool Behavior

At application startup, create a shared buffered job channel and start the configured number of worker goroutines. The queue adapter submits job IDs to the channel without blocking when it is full. Each worker consumes job IDs and invokes the JobProcessor inbound port using a background context independent of the HTTP request. Processing errors are logged.

Workers block when no jobs are available and resume when a job arrives. If the queue is full, return HTTP 503 and mark the unqueued job failed. `Process()` is responsible for updating job status to completed or failed.

**Limitation:** The channel is in memory. Pending jobs may be lost if the application restarts. Automatic job recovery and durable queues are excluded from the MVP.

## 10. Caching Design

### 10.1. Cache Key

Generate a SHA-256 hash from the source image ID and normalized transformation parameters, including output format and compression quality.

Identical transformation parameters must produce the same cache key. Cache lookup is scoped to the authenticated owner.

### 10.2. Caching Workflow

```mermaid
flowchart TD
    A[Transformation request] --> B[Generate cache key]
    B --> C[Search images table]
    C --> D{Cached result exists?}
    D -->|Yes| E[Return completed job]
    D -->|No| F[Create pending job]
    F --> G[Submit to worker pool]
    G --> H[Process image]
    H --> I[Store result and cache key]
    I --> J[Mark job completed]
```

Cached results consist of metadata in PostgreSQL and processed files on disk. Redis is not required. Simultaneous identical requests may both be processed if neither has completed yet; in-flight deduplication is excluded.

## 11. Rate Limiting Design

Implemented as HTTP middleware for transformation submissions only.

```mermaid
flowchart TD
    R[Request] --> J[JWT Middleware]
    J --> L[Rate Limit Middleware]
    L --> H[Transformation Handler]
    H --> S[TransformService]
```

| Property | Value |
|---|---|
| Algorithm | Fixed window |
| Limit | 10 requests |
| Window | 1 minute |
| Identifier | Authenticated user ID |
| Storage | In-memory map |

Protect the map with `sync.Mutex` because multiple HTTP handlers may access it concurrently. Return HTTP `429 Too Many Requests` when the limit is exceeded. The limit includes cache hits. Other endpoints are not rate-limited under this MVP design.

## 12. Image Transformation Design

| Operation | Parameters |
|---|---|
| Resize | Width, height |
| Crop | X, Y, width, height |
| Rotate | Angle |
| Watermark | Text |
| Flip | Boolean (vertical) |
| Mirror | Boolean (horizontal) |
| Compress | Quality |
| Change format | JPEG or PNG |
| Apply filter | Grayscale or sepia |

```mermaid
flowchart TD
    A[Decode source image] --> B[Crop]
    B --> C[Resize]
    C --> D[Rotate]
    D --> E[Flip / Mirror]
    E --> F[Apply filter]
    F --> G[Apply watermark]
    G --> H[Encode output format and compress]
    H --> I[Return processed image]
```

Only requested operations are applied, in the predefined order. Compression is performed during encoding; adjustable lossy quality applies to JPEG, while PNG uses lossless compression. The fixed operation order simplifies implementation and caching.

## 13. Frontend Design

| Page | Responsibility |
|---|---|
| Login | Authenticate user |
| Registration | Create account |
| My Images | Display uploaded images with pagination |
| Image Editor | Preview, transform and download images |
| Upload Modal | Select and upload an image |

### 13.1. Asynchronous Processing in the UI

```mermaid
flowchart TD
    A[Apply transformations] --> B[Receive job ID]
    B --> C[Check job status]
    C --> D{Status}
    D -->|Pending or Processing| E[Show processing indicator]
    E -->|Wait 2 seconds| C
    D -->|Completed| F[Display result and enable download]
    D -->|Failed| G[Show error and stop polling]
```

The frontend checks job status every two seconds. Once completed, it displays the resulting image and enables its download. Polling stops on completion, failure or when the user leaves the editor. WebSockets and server-sent events are not required.

## 14. Security and Basic Error Handling

| Requirement | Implementation |
|---|---|
| Password security | bcrypt hashing |
| Authentication | JWT middleware |
| Authorization | Verify image and job ownership |
| Image validation | Validate content, format and dimensions |
| Resource protection | Configurable upload size and image dimension limits |
| Rate limiting | 10 transformation requests per minute per user |
| File security | Server-generated filenames and private storage |
| SQL security | Parameterized queries |

### HTTP Status Codes

| Code | Meaning |
|---|---|
| 200 | Successful request |
| 201 | Resource created |
| 202 | Transformation job accepted |
| 400 | Invalid input |
| 401 | Unauthenticated request |
| 404 | Resource not found or not owned by user |
| 409 | Username already exists |
| 429 | Rate limit exceeded |
| 500 | Internal server error |
| 503 | Job queue is full |

No advanced recovery, retries or fault-tolerance mechanisms are required.

## 15. Application Startup

`backend/cmd/server/main.go` acts as the Composition Root, where all dependencies are initialized and connected.

```mermaid
flowchart TD
    A[Start Application] --> B[Load Configuration]
    B --> C[Connect PostgreSQL]
    C --> D[Initialize Repositories and Adapters]
    D --> E[Create Buffered Channel and Queue Adapter]
    E --> F[Initialize Application Services]
    F --> G[Start Worker Pool]
    G --> H[Register HTTP Handlers]
    H --> I[Start HTTP Server]
```

Application services receive their dependencies through constructors accepting interfaces from `backend/internal/ports`. No dependency injection framework is required.

## 16. Deployment Architecture

```mermaid
flowchart TD
    B[User Browser] --> F
    B -->|REST API| G
    subgraph Host[Single Host]
        F[React Frontend Assets]
        G[Go Backend: API and Workers]
        G --> D[(PostgreSQL)]
        G --> S[Local Image Storage]
    end
```

The worker pool runs inside the Go backend process. Kubernetes, microservices, API gateways and external message brokers are not required.

## 17. Implementation Plan

| Step | Implementation | User stories |
|---:|---|---|
| 1 | Project structure and database migrations | Foundation |
| 2 | User registration and login | US-001, US-002 |
| 3 | JWT middleware | Authentication |
| 4 | Image uploading and storage | US-004 |
| 5 | Image listing and pagination | US-005 |
| 6 | Image metadata and preview | US-006 |
| 7 | Image Processor adapter | US-007 |
| 8 | Buffered channel and worker pool | US-007 |
| 9 | Transformation submission and job status | US-007 |
| 10 | Transformation caching | US-007 |
| 11 | Rate limiting | US-007 |
| 12 | Image downloading | US-008 |
| 13 | Frontend implementation and logout | US-003, All |

## 18. Proposed Design Decisions

| ID | Decision |
|---|---|
| SD-01 | Monolithic Go application with Hexagonal Architecture. |
| SD-02 | PostgreSQL for persistent metadata and job statuses. |
| SD-03 | Local file system for image files. |
| SD-04 | Original and processed images in the same table. |
| SD-05 | Three workers and a channel capacity of 100 jobs initially. |
| SD-06 | SHA-256 transformation cache keys. |
| SD-07 | Fixed-window rate limiting with an in-memory map. |
| SD-08 | HTTP polling every two seconds for job status. |
| SD-09 | Predefined transformation order. |
| SD-10 | Manual constructor-based dependency injection. |
| SD-11 | Minimal Failed job status without retries. |
| SD-12 | Original images in the dashboard, processed results in the editor. |
| SD-13 | Separate `backend/internal/ports` package alongside `domain` and `application`, with shared port types kept in the ports package. |
| SD-14 | Monorepo with separate `backend/` and `frontend/` applications and shared root Docker Compose configuration. |

SD-13 and SD-14 reflect the requested architecture changes. The other SDD design choices remain as previously proposed, not additional roadmap.sh requirements.

The main limitation is that the in-memory queue does not guarantee job recovery after an application restart. This is accepted to keep the MVP simple. All eight user stories are retained without introducing new business features.
