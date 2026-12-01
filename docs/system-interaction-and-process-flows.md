# Image Processing Service — Scenario Flows

Consolidated flow diagrams from the implementation walkthrough. Diagrams use Mermaid. The current design uses an in-memory job repository and buffered channel, PostgreSQL for users and image metadata, and local file storage. Caching and rate limiting are planned but not implemented as of Step 11.

## 1. Main User Flow

```mermaid
flowchart TD
    A[Register or Login] --> B[My Images Dashboard]
    B --> C[Upload Image]
    C --> D[Select Image]
    B --> D
    D --> E[Submit Transformation]
    E --> F[Check Job Status]
    F --> G[View Completed Result]
    G --> H[Download Image]
```

## 2. Application Startup

```mermaid
flowchart TD
    A[Initialize JSON Logger] --> B[Load Configuration]
    B --> C[Connect to PostgreSQL]
    C --> D[Apply Embedded Database Migrations]
    D --> E[Initialize Repositories and Adapters]
    E --> F[Initialize Application Services and Job Channel]
    F --> G[Start Worker Pool]
    G --> H[Register HTTP Routes and Middleware]
    H --> I[Start HTTP Server in Goroutine]
    I --> J[Wait for Shutdown Signal or Server Error]
    J --> K[Graceful Shutdown]
```

## 3. Automatic Database Migration

```mermaid
flowchart TD
    A[Go Source Code] --> C[Go Build]
    B[SQL Migration Files] --> C
    C --> D[Executable with Embedded SQL Files]
    D --> E[Application Startup]
    E --> F[iofs.New reads embedded migrations]
    F --> G[Initialize Migration Engine]
    G --> H[Apply Pending Migrations using m.Up]
    H --> I[Database Schema Ready]
```

The migration engine uses `schema_migrations` to track the current version. Already applied migrations are not executed again.

## 4. US-001 — Register Account

```mermaid
sequenceDiagram
    participant C as Client
    participant H as AuthHandler
    participant S as AuthService
    participant B as PasswordHasher
    participant R as UserRepository
    participant DB as PostgreSQL
    participant T as TokenProvider
    C->>H: POST /api/v1/auth/register
    H->>S: Register(username, password)
    S->>B: Hash(password)
    B-->>S: Password hash
    S->>R: Create(user)
    R->>DB: INSERT user
    DB-->>R: Success
    R-->>S: Success
    S->>T: Generate(userID)
    T-->>S: JWT
    S-->>H: JWT
    H-->>C: 201 Created + JWT
```

## 5. US-002 — Login

```mermaid
sequenceDiagram
    participant C as Client
    participant H as AuthHandler
    participant S as AuthService
    participant R as UserRepository
    participant B as PasswordHasher
    participant T as TokenProvider
    C->>H: POST /api/v1/auth/login
    H->>S: Login(username, password)
    S->>R: GetByUsername(username)
    R-->>S: User
    S->>B: Verify(password, hash)
    B-->>S: Success
    S->>T: Generate(userID)
    T-->>S: JWT
    S-->>H: JWT
    H-->>C: 200 OK + JWT
```

## 6. JWT Middleware

```mermaid
sequenceDiagram
    participant C as Client
    participant M as JWT Middleware
    participant T as TokenProvider
    participant H as HTTP Handler
    C->>M: Request + Bearer Token
    M->>T: Validate(token)
    T-->>M: User ID
    M->>M: Store user ID in request context
    M->>H: Forward authenticated request
    H->>H: GetUserID(context)
    H-->>C: Response
```

## 7. US-004 — Upload Image

### 7.1. Multipart Request Handling

```mermaid
flowchart TD
    A[HTTP Request Body - multipart/form-data] --> B[Limit request body size]
    B --> C[ParseMultipartForm]
    C --> D[r.MultipartForm]
    D --> E[Regular form fields]
    D --> F[Uploaded files]
    F --> G[FormFile image]
    G --> H[Read image into byte slice]
    H --> I[Create UploadInput with filename and data]
    I --> J[ImageService.Upload]
    J --> K[Return image metadata]
```

### 7.2. Upload Sequence

```mermaid
sequenceDiagram
    participant C as Client
    participant M as JWT Middleware
    participant H as ImageHandler
    participant S as ImageService
    participant P as ImageProcessor
    participant F as FileStorage
    participant R as ImageRepository
    C->>M: POST /api/v1/images + JWT + File
    M->>H: Authenticated request
    H->>S: Upload(userID, input)
    S->>P: GetMetadata(data)
    P-->>S: Format, width, height
    S->>F: Save original image
    F-->>S: Success
    S->>R: Create image record
    R-->>S: Success
    S-->>H: Image metadata
    H-->>C: 201 Created
```

### 7.3. Image Storage

```mermaid
flowchart TD
    A[HTTP Request Body] --> B[FormFile image]
    B --> C[io.ReadAll - image bytes]
    C --> D[ImageService.Upload]
    D --> E[Local File Storage]
    E --> F[storage/originals/uuid.jpeg]
    D --> G[PostgreSQL Images Table]
    G --> H[ID, owner, filename, path, dimensions, format, size]
```

## 8. US-005 — List Images with Pagination

```mermaid
sequenceDiagram
    participant C as Client
    participant H as ImageHandler
    participant S as ImageService
    participant R as ImageRepository
    participant DB as PostgreSQL
    C->>H: GET /api/v1/images?page=1&limit=12
    H->>S: List(userID, page, limit)
    Note over S: Calculate offset = (page - 1) * limit
    S->>R: List(userID, limit, offset)
    R->>DB: SELECT original images with LIMIT and OFFSET
    DB-->>R: Image records
    R-->>S: Images
    S-->>H: Images
    H-->>C: 200 OK + JSON
```

## 9. US-006 — View Image

### 9.1. Retrieve Metadata

```mermaid
sequenceDiagram
    participant C as Client
    participant H as ImageHandler
    participant S as ImageService
    participant R as ImageRepository
    C->>H: GET /api/v1/images/{id}
    H->>S: Get(userID, imageID)
    S->>R: GetByID(userID, imageID)
    R-->>S: Image metadata
    S-->>H: Image metadata
    H-->>C: 200 OK + JSON
```

### 9.2. Retrieve Image for Preview

```mermaid
sequenceDiagram
    participant C as Client
    participant H as ImageHandler
    participant S as ImageService
    participant R as ImageRepository
    participant F as FileStorage
    C->>H: GET /api/v1/images/{id}/file
    H->>S: GetFile(userID, imageID)
    S->>R: GetByID(userID, imageID)
    R-->>S: Image metadata
    S->>F: Read(storagePath)
    F-->>S: Image bytes
    S-->>H: ImageFile
    H-->>C: 200 OK + Binary image
```

## 10. US-007 — Image Transformation

### 10.1. Transformation Execution Order

```mermaid
flowchart TD
    A[Decode Source Image] --> B[Crop]
    B --> C[Resize]
    C --> D[Rotate]
    D --> E[Flip / Mirror]
    E --> F[Grayscale / Sepia]
    F --> G[Text Watermark]
    G --> H[Encode Output Format and Compress]
    H --> I[Return Processed Image and Metadata]
```

Only requested transformations are applied. Adjustable compression quality applies to JPEG; PNG compression is lossless.

### 10.2. In-Memory Job Management and Worker Pool

```mermaid
flowchart TD
    S[TransformService.Submit] --> M[In-Memory Job Repository]
    M --- MAP[Job ID to Job Details - sync.RWMutex]
    S --> Q[Buffered Job Channel - Capacity 100]
    Q --> W1[Worker 1]
    Q --> W2[Worker 2]
    Q --> W3[Worker 3]
    W1 --> P[JobProcessor Interface]
    W2 --> P
    W3 --> P
    P --> T[TransformService.Process]
    T --> M
    T --> DB[PostgreSQL - Result Image Metadata]
    T --> FS[Local Storage - Processed Image File]
```

### 10.3. Submit Transformation

```mermaid
sequenceDiagram
    participant C as Client
    participant H as TransformHandler
    participant S as TransformService
    participant R as ImageRepository
    participant M as In-Memory Job Repository
    participant Q as Buffered Channel
    C->>H: POST /api/v1/images/{id}/transform
    H->>S: Submit(userID, imageID, input)
    S->>R: Verify image ownership
    R-->>S: Image metadata
    S->>M: Create pending job
    S->>Q: Enqueue job ID
    alt Queue accepts job
        S-->>H: Pending job
        H-->>C: 202 Accepted + Job ID
    else Queue is full
        S->>M: Mark job failed
        S-->>H: ErrQueueFull
        H-->>C: 503 Service Unavailable
    end
```

### 10.4. Background Processing

```mermaid
sequenceDiagram
    participant Q as Buffered Channel
    participant W as Worker
    participant S as TransformService
    participant M as In-Memory Job Repository
    participant R as ImageRepository
    participant F as FileStorage
    participant P as ImageProcessor
    Q-->>W: Job ID
    W->>S: Process(jobID)
    S->>M: Retrieve job
    S->>M: Set Processing
    S->>R: Retrieve source image metadata
    R-->>S: Source image metadata
    S->>F: Read source image
    F-->>S: Image bytes
    S->>P: Transform(data, input)
    P-->>S: Processed bytes and metadata
    S->>F: Save processed image
    S->>R: Create processed image record
    S->>M: Set Completed + result image ID
    S-->>W: Finished
    Note over W: Wait for next job
```

On processing failure, the service marks the job failed. No automatic retries are implemented.

### 10.5. Job Status Lifecycle

```mermaid
stateDiagram-v2
    [*] --> Pending
    Pending --> Processing: Worker receives job
    Pending --> Failed: Queue full
    Processing --> Completed: Result stored
    Processing --> Failed: Processing error
    Completed --> [*]
    Failed --> [*]
```

### 10.6. Retrieve Job Status and Result

```mermaid
sequenceDiagram
    participant C as Client
    participant H as TransformHandler
    participant S as TransformService
    participant M as In-Memory Job Repository
    loop Until terminal status
        C->>H: GET /api/v1/jobs/{id}
        H->>S: GetJob(userID, jobID)
        S->>M: GetByID(jobID)
        M-->>S: Job
        Note over S: Verify job ownership
        S-->>H: Job status and result ID
        H-->>C: 200 OK + JSON
    end
    Note over C: If completed, retrieve result image using its ID
    C->>H: GET /api/v1/images/{resultID}/file
    H-->>C: Binary image via ImageHandler
```

### 10.7. Worker Lifecycle

```mermaid
flowchart TD
    A[Start worker goroutine] --> B[Receive from job channel]
    B --> C{Channel state}
    C -->|Open and empty| D[Block until job or close]
    D --> B
    C -->|Job available| E[Call Process job ID]
    E --> B
    C -->|Closed and empty| F[Exit loop]
    F --> G[WaitGroup.Done]
```

A closed buffered channel still delivers remaining queued jobs before the receive loop terminates.

## 11. US-007 — Caching (Planned)

```mermaid
flowchart TD
    A[Transformation Request] --> B[Generate Cache Key from Source ID and Normalized Parameters]
    B --> C[Search Images Table]
    C --> D{Cached Result Exists?}
    D -->|Yes| E[Create Completed Job with Existing Result ID]
    D -->|No| F[Create Pending Job in Memory]
    F --> G[Enqueue Job ID]
    G --> H[Worker Processes Image]
    H --> I[Store Processed File and Metadata with Cache Key]
    I --> J[Mark Job Completed]
```

Previously completed results remain persistent even when the in-memory job repository is lost during a restart. Cache hits do not require a worker. The planned SDD response is HTTP 200 for cache hits and HTTP 202 for queued jobs.

## 12. US-007 — Rate Limiting (Planned)

```mermaid
flowchart TD
    A[Transformation Request] --> B[JWT Middleware]
    B --> C[Rate Limit Middleware]
    C --> D{Within 10 Requests per Minute per User?}
    D -->|Yes| E[Transformation Handler]
    E --> F[TransformService.Submit]
    D -->|No| G[429 Too Many Requests]
```

## 13. US-008 — Download Image (Planned)

```mermaid
sequenceDiagram
    participant C as Client
    participant H as ImageHandler
    participant S as ImageService
    participant R as ImageRepository
    participant F as FileStorage
    C->>H: GET /api/v1/images/{id}/download
    H->>S: Retrieve image for authenticated user
    S->>R: GetByID(userID, imageID)
    R-->>S: Image metadata
    S->>F: Read(storagePath)
    F-->>S: Image bytes
    S-->>H: Image file
    H-->>C: Binary image as download
```

This is the planned download flow based on the existing preview use case; the dedicated download endpoint has not been implemented yet.

## 14. Frontend Processing Flow (Planned)

```mermaid
flowchart TD
    A[User Applies Transformations] --> B[Submit Transformation Request]
    B --> C[Receive Job ID]
    C --> D[Poll Job Status every 2 seconds]
    D --> E{Job Status}
    E -->|Pending or Processing| D
    E -->|Completed| F[Display Result Image]
    F --> G[Enable Download]
    E -->|Failed| H[Display Error and Stop Polling]
    D -->|User leaves editor| I[Stop Polling]
```

## 15. US-003 — Logout (Planned Frontend)

```mermaid
flowchart TD
    A[User Selects Logout] --> B[Remove Stored JWT]
    B --> C[Redirect to Login Page]
```

## 16. Graceful Shutdown

```mermaid
flowchart TD
    A[HTTP Server Running] --> B{Wait for Event}
    B -->|SIGINT or SIGTERM| C[Begin Shutdown]
    B -->|HTTP Server Error| C
    C --> D[HTTP Server Shutdown - 15 seconds]
    D --> E{HTTP Shutdown Successful?}
    E -->|No| F[Force Close HTTP Server]
    F --> G[Exit with Code 1]
    E -->|Yes| H[Close Job Channel]
    H --> I[Workers Drain Queued Jobs]
    I --> J[Wait for WorkerPool.Wait in Goroutine]
    J --> K{Workers Finished Within 15 Seconds?}
    K -->|Yes| L[Log Shutdown Complete]
    L --> M[Return from main and Close PostgreSQL Pool via defer]
    M --> N[Application Exits]
    K -->|No| O[Log Worker Shutdown Timeout]
    O --> G
```

On forced termination, `os.Exit(1)` skips deferred cleanup and unfinished jobs may be lost. The HTTP server must stop accepting and finish active requests before the job channel is closed to avoid sending on a closed channel.

## Notes

- These diagrams consolidate the earlier walkthrough and supersede the previous PostgreSQL-based job flow.
- Metadata retrieval, download and logout diagrams are simple derived representations of the previously described flows.
- Caching, rate limiting, dedicated downloading and frontend behavior remain planned steps, not verified implementations.
- Mermaid rendering requires a compatible Markdown viewer.
