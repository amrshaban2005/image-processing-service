# Image Processing Service

A web application for uploading, managing, transforming, and downloading images. Image transformations are processed asynchronously by background workers.

## Features

- User registration and login with JWT authentication
- JPEG and PNG image uploads (up to 10 MiB)
- Image gallery with pagination and previews
- Image details and metadata
- Resize, crop, rotate, flip, mirror, watermark, compress, format conversion, and grayscale or sepia filters
- Asynchronous image processing with job status polling
- Download original and processed images

## Tech Stack

| Backend | Frontend |
| --- | --- |
| Go | React |
| PostgreSQL | TypeScript |
| REST API | Vite |
| JWT | Tailwind CSS |
| Local file storage | TanStack Query and React Router |
| Goroutines and channels | |

## Project Structure

```text
backend/    # REST API, business logic, image processing and workers
frontend/   # React web application
```

## Getting Started

### Prerequisites

- Go 1.22 or later (or the version specified in `go.mod`)
- PostgreSQL
- Node.js and npm (compatible with the frontend's Vite version)

### Backend

1. Start PostgreSQL and create the application database.
2. Configure the database connection, JWT secret, and file storage settings according to the backend configuration.
3. From the project root, run:

```bash
cd backend
go mod download
go run .
```

If the application entry point is in a separate command directory, run that package instead.

The backend is expected to be available at `http://localhost:8080`. Database migrations run at startup.

### Frontend

Open another terminal from the project root:

```bash
cd frontend
npm install
npm run dev
```

Open `http://localhost:5173` in your browser. Vite proxies API requests to the backend.

## Usage

1. Register an account or log in.
2. Upload an image and select it from the gallery.
3. Choose one or more transformations and apply them.
4. View the processed image when the job completes.
5. Download the original or processed image.

## Storage

Image metadata is stored in PostgreSQL, and image files are stored locally. Processing jobs are stored in memory and are lost when the backend restarts.
