# Image Processing Service — User Stories & Acceptance Criteria

## 1. Purpose

Build a simple image processing application that allows users to create accounts, upload images, perform transformations, and retrieve processed images.

The scope follows the [roadmap.sh Image Processing Service](https://roadmap.sh/projects/image-processing-service) project, focusing on minimum functional requirements and successful user scenarios, with basic rate limiting, caching, and simple asynchronous processing included.

## 2. Actors

| Actor | Description |
|---|---|
| Guest | An unauthenticated user who can register or log in. |
| Registered User | An authenticated user who can manage and process their images. |

## 3. User Stories & Acceptance Criteria

### Epic 01 — User Authentication

#### US-001 — Register Account

**User Story:** As a guest, I want to create an account so that I can use the image processing service.

**Acceptance Criteria:**

- The guest can enter a username and password.
- The username must be unique.
- The system creates the account successfully.
- The system returns an authentication token (JWT).
- The user is redirected to the dashboard.

#### US-002 — Login

**User Story:** As a registered user, I want to log in so that I can access my images.

**Acceptance Criteria:**

- The user can enter a username and password.
- The system validates the credentials.
- The system returns a JWT upon successful authentication.
- The user is redirected to the dashboard.
- Image management operations require a valid JWT.

#### US-003 — Logout

**User Story:** As an authenticated user, I want to log out so that I can end my session.

**Acceptance Criteria:**

- The user can select the logout option.
- The application removes the stored authentication token.
- The user is redirected to the login page.

### Epic 02 — Image Management

#### US-004 — Upload Image

**User Story:** As an authenticated user, I want to upload an image so that I can process it later.

**Acceptance Criteria:**

- The user can select an image from their device.
- The system supports JPEG and PNG images.
- The system stores the image and associates it with the user.
- The system stores the image metadata.
- The uploaded image appears in the user's image gallery.

#### US-005 — List Images

**User Story:** As an authenticated user, I want to view my uploaded images so that I can select an image to process.

**Acceptance Criteria:**

- The system displays only images belonging to the authenticated user.
- Each image displays its thumbnail and metadata:
  - Filename
  - Dimensions
  - Format
  - File size
- The image list supports pagination.
- The user can select an image to open it in the editor.

#### US-006 — View Image

**User Story:** As an authenticated user, I want to view a selected image so that I can inspect it before processing.

**Acceptance Criteria:**

- The selected image is displayed in the image editor.
- The image metadata is displayed.
- The available transformation options are displayed.
- The user can only access images they own.

### Epic 03 — Image Processing

#### US-007 — Transform Image

**User Story:** As an authenticated user, I want to apply transformations to an image so that I can modify it according to my needs.

**Acceptance Criteria:**

- The user can select one or more transformations.
- The user can provide the required transformation parameters.
- The system accepts the transformation request.
- The system places the request into an in-memory job queue.
- A background worker processes the image asynchronously.
- The system stores the resulting image without modifying the original.
- The processed image and its updated metadata are available for viewing and download after processing is completed.

**Supported transformations:**

| ID | Transformation | Acceptance Criteria |
|---|---|---|
| TR-01 | Resize | The user can specify new width and height. |
| TR-02 | Crop | The user can specify crop coordinates, width and height. |
| TR-03 | Rotate | The user can specify a rotation angle. |
| TR-04 | Watermark | The user can add a text watermark. |
| TR-05 | Flip | The user can flip the image vertically. |
| TR-06 | Mirror | The user can flip the image horizontally. |
| TR-07 | Compress | The user can specify a compression quality level. |
| TR-08 | Change Format | The user can convert between JPEG and PNG. |
| TR-09 | Apply Filters | The user can apply grayscale or sepia filters. |

All transformations are grouped into one user story because they share the same processing workflow.

**Asynchronous Processing — Acceptance Criteria:**

- The transformation request is handled asynchronously instead of processing the image directly in the HTTP request handler.
- The system returns a job reference or processing status after accepting the request.
- The user can later view the processed result when the job is completed.
- The implementation uses a simple Go worker pool with goroutines and a buffered in-memory channel.

**Rate Limiting — Acceptance Criteria:**

- Each authenticated user can submit a maximum of 10 transformation requests per minute.
- When the limit is exceeded, the system returns HTTP `429 Too Many Requests`.

**Caching — Acceptance Criteria:**

- The system checks whether the same image has already been processed using identical transformation parameters.
- If a matching result exists, the system returns or reuses the previously processed image.
- Otherwise, the system processes the image and stores the result for future retrieval.

#### US-008 — Download Image

**User Story:** As an authenticated user, I want to download an image so that I can use it outside the application.

**Acceptance Criteria:**

- The user can download the original or processed image.
- The downloaded image uses the selected output format.
- The downloaded image contains the applied transformations, if any.
- Only completed processed images are available for download.

## 4. User Stories Summary

| ID | User Story | Epic | Priority |
|---|---|---|---|
| US-001 | Register Account | Authentication | Must Have |
| US-002 | Login | Authentication | Must Have |
| US-003 | Logout | Authentication | Must Have |
| US-004 | Upload Image | Image Management | Must Have |
| US-005 | List Images | Image Management | Must Have |
| US-006 | View Image | Image Management | Must Have |
| US-007 | Transform Image | Image Processing | Must Have |
| US-008 | Download Image | Image Processing | Must Have |

**Total: 3 epics, 8 user stories and 9 supported transformations.**

## 5. User Stories to UI Mapping

| Page ID | Page | User Stories |
|---|---|---|
| P01 | Login | US-002 |
| P02 | Registration | US-001 |
| P03 | My Images (Dashboard) | US-003, US-005 |
| P04 | Image Editor | US-006, US-007, US-008 |
| M01 | Upload Image Modal | US-004 |

No extra pages are strictly required for the MVP, but the editor or dashboard should show a simple processing status for asynchronous jobs.

## 6. Main User Flow

```mermaid
flowchart TD
    A[Register / Login] --> B[My Images Dashboard]
    B --> C[Upload Image]
    C --> D[Select Image]
    B --> D
    D --> E[Submit Transformation Request]
    E --> F[Job Accepted / Processing]
    F --> G[View Completed Result]
    G --> H[Download Image]
```

Primary success scenario. Users with existing images can skip uploading.

### Transformation Caching Flow

```mermaid
flowchart TD
    A[Transformation request] --> B{Existing transformed image?}
    B -->|Yes| C[Return or reuse existing image]
    B -->|No| D[Push job to worker queue]
    D --> E[Worker processes and stores image]
    E --> F[Completed result available]
```

### Simple Asynchronous Processing Flow

```mermaid
flowchart TD
    A[User submits transformation] --> B[API validates request]
    B --> C[Push job into buffered channel]
    C --> D[Return accepted status / job reference]
    C --> E[Worker goroutine picks job]
    E --> F[Process image]
    F --> G[Store processed result]
    G --> H[User views or downloads completed image]
```

## 7. Scope Exclusions

- Password recovery and email verification.
- User profile management.
- Image deletion and renaming.
- Image sharing and public galleries.
- Bulk image processing.
- Transformation history and undo/redo.
- Advanced image editing.
- Message brokers such as RabbitMQ or Kafka.
- Distributed caching infrastructure and advanced rate limiting.
- Administration and subscriptions.
- Detailed failure scenarios.

Basic input validation, authentication, ownership verification and error handling remain necessary.

## 8. Design Decisions

The following decisions simplify the implementation and are not explicitly mandated by roadmap.sh.

| ID | Decision |
|---|---|
| DD-01 | Use username and password for authentication. |
| DD-02 | Support JPEG and PNG only. |
| DD-03 | Preserve the original image after transformation. |
| DD-04 | Support text watermarks only. |
| DD-05 | Process images asynchronously using a Go worker pool. |
| DD-06 | Treat vertical flip and horizontal mirror as separate operations. |
| DD-07 | Support one image per upload request. |
| DD-08 | Use JWT access tokens without refresh tokens for the MVP. |
| DD-09 | Automatically authenticate users after registration. |
| DD-10 | Apply rate limiting only to transformation requests. |
| DD-11 | Limit requests to 10 per minute per user. |
| DD-12 | Reuse stored transformed images as cached results. |
| DD-13 | Implement asynchronous processing with goroutines and a buffered in-memory channel. |
| DD-14 | Do not introduce RabbitMQ or other external message brokers in the MVP. |
| DD-15 | Show a simple processing status such as Pending, Processing, or Completed. |

The rate limit of 10 requests per minute is an agreed project-specific value, not a roadmap.sh requirement.

The Go worker pool and in-memory buffered channel are also project-specific design decisions chosen to keep the MVP simple.

## 9. Supporting Technical Requirements

| Feature | MVP Scope |
|---|---|
| Basic rate limiting | Included to prevent excessive processing requests. |
| Caching transformed images | Included to avoid repeating identical transformations. |
| Advanced rate limiting | Excluded. |
| Distributed caching | Not required; reuse persistent stored results. |
| Asynchronous processing | Included using goroutines and a buffered in-memory job channel. |
| Message broker | Excluded. |
| Input validation | Included to ensure valid processing requests. |
| Worker pool | Included for background image processing. |
| Job status tracking | Included in a simple form. |

The eight user stories serve as the baseline for UI/UX design and frontend and backend implementation.
