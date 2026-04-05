# MOM Service - Go API

Video processing service untuk Minutes of Meeting (MOM). Service ini menerima upload video, mengekstrak audio, melakukan transcription via Groq Whisper, generate MOM points via Groq Llama, dan membuat PDF.

## Dokumentasi

- Penggunaan API lengkap: [API_USAGE.md](API_USAGE.md)

## Features

- ✅ Video upload (MP4, MOV, AVI, MKV, WebM)
- ✅ Audio extraction using FFmpeg
- ✅ Speech-to-text transcription (Groq Whisper)
- ✅ AI-powered MOM generation (Groq Llama-4 Scout)
- ✅ Action items extraction
- ✅ PDF generation
- ✅ Async job processing with status tracking
- ✅ CORS support for Next.js integration
- ✅ **Docker support**

## Quick Start with Docker 🐳

### 1. Set Environment Variable

```bash
# Windows PowerShell
$env:GROQ_API_KEY="gsk_your_groq_api_key_here"

# Windows CMD
set GROQ_API_KEY=gsk_your_groq_api_key_here

# Linux/Mac
export GROQ_API_KEY=gsk_your_groq_api_key_here
```

### 2. Run with Docker Compose

```bash
docker-compose up -d
```

### 3. Check Status

```bash
# View logs
docker-compose logs -f

# Health check
curl http://localhost:8080/api/v1/health
```

### 4. Stop

```bash
docker-compose down
```

## Manual Installation (Without Docker)

### Prerequisites

1. **Go 1.23+**
2. **FFmpeg** - Install and ensure it's in PATH:
   - Windows: Download from https://ffmpeg.org/download.html
   - Linux: `sudo apt install ffmpeg`
   - Mac: `brew install ffmpeg`
3. **Groq API Key** - Get from https://console.groq.com/

### Installation

1. Clone and navigate to project:

```bash
cd d:\programming\go\mom_feature
```

2. Install dependencies:

```bash
go mod download
```

3. Create `.env` file:

```bash
cp .env.example .env
```

4. Edit `.env` and add your Groq API key:

```env
GROQ_API_KEY=gsk_your_actual_key_here
PORT=8080
ALLOWED_ORIGINS=http://localhost:3000
```

## Running the Service

```bash
go run cmd/server/main.go
```

Or build and run:

```bash
go build -o server.exe cmd/server/main.go
./server.exe
```

## API Endpoints

### 1. Upload Video

```bash
POST http://localhost:8080/api/v1/mom/upload-video
Content-Type: multipart/form-data

Form Data:
- video: [video file]
```

**Response:**

```json
{
  "success": true,
  "job_id": "550e8400-e29b-41d4-a716-446655440000",
  "message": "Video uploaded successfully. Processing started."
}
```

### 2. Check Job Status

```bash
GET http://localhost:8080/api/v1/mom/jobs/{job_id}
```

**Response (Processing):**

```json
{
  "success": true,
  "job": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "status": "transcribing",
    "progress": 40,
    "video_file_name": "meeting_video.mp4",
    "created_at": "2026-04-05T03:30:00Z",
    "updated_at": "2026-04-05T03:31:00Z"
  }
}
```

**Response (Completed):**

```json
{
  "success": true,
  "job": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "status": "completed",
    "progress": 100,
    "result": {
      "transcription": "Full meeting transcription...",
      "mom_markdown": "# Minutes of Meeting\n\n## Ringkasan...",
      "extracted_tasks": [
        {
          "title": "Finalisasi proposal",
          "assignee_hint": "Budi",
          "due_date_hint": "Jumat",
          "priority": "high"
        }
      ],
      "pdf_url": "http://localhost:8080/api/v1/mom/pdf/mom_550e8400_1234567890.pdf"
    },
    "completed_at": "2026-04-05T03:35:00Z"
  }
}
```

### 3. Download PDF

```bash
GET http://localhost:8080/api/v1/mom/pdf/{filename}
```

### 4. Health Check

```bash
GET http://localhost:8080/api/v1/health
```

## Integration with Next.js (11gawe)

### Example Frontend Code

```typescript
// Upload video and start processing
async function uploadVideo(file: File) {
  const formData = new FormData();
  formData.append("video", file);

  const response = await fetch(
    "http://localhost:8080/api/v1/mom/upload-video",
    {
      method: "POST",
      body: formData,
    },
  );

  const data = await response.json();
  return data.job_id;
}

// Poll for job status
async function checkJobStatus(jobId: string) {
  const response = await fetch(
    `http://localhost:8080/api/v1/mom/jobs/${jobId}`,
  );
  const data = await response.json();
  return data.job;
}

// Usage
const jobId = await uploadVideo(videoFile);

// Poll every 3 seconds
const interval = setInterval(async () => {
  const job = await checkJobStatus(jobId);

  console.log(`Status: ${job.status}, Progress: ${job.progress}%`);

  if (job.status === "completed") {
    clearInterval(interval);

    // Save to Next.js DB
    await fetch("/api/memory/meetings", {
      method: "PUT",
      body: JSON.stringify({
        id: meetingId,
        momContent: job.result.transcription,
        aiSummary: job.result.mom_markdown,
        voiceNoteUrl: job.result.pdf_url,
      }),
    });
  } else if (job.status === "failed") {
    clearInterval(interval);
    console.error("Processing failed:", job.error);
  }
}, 3000);
```

## Job Status Flow

```
pending → extracting_audio → transcribing → generating_mom → creating_pdf → completed
                                     ↓
                                  failed
```

## Project Structure

```
mom_feature/
├── cmd/
│   └── server/
│       └── main.go              # Entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Configuration loading
│   ├── domain/
│   │   └── job.go               # Domain models
│   ├── dto/
│   │   └── response.go          # API responses
│   ├── handler/
│   │   └── mom_handler.go       # HTTP handlers
│   ├── middleware/
│   │   └── logger.go            # Request logging
│   └── service/
│       ├── ffmpeg_service.go    # Video → Audio
│       ├── groq_service.go      # AI integration
│       ├── pdf_service.go       # PDF generation
│       └── job_processor.go     # Background jobs
├── pkg/
│   └── utils/
│       └── cleanup.go           # File cleanup
├── uploads/                     # File storage
├── .env                         # Environment variables
├── go.mod
└── README.md
```

## Environment Variables

| Variable                 | Description                            | Default                 |
| ------------------------ | -------------------------------------- | ----------------------- |
| `PORT`                   | Server port                            | `8080`                  |
| `ALLOWED_ORIGINS`        | CORS allowed origins (comma-separated) | `http://localhost:3000` |
| `GROQ_API_KEY`           | Groq API key (required)                | -                       |
| `UPLOAD_DIR`             | Upload directory path                  | `./uploads`             |
| `MAX_VIDEO_SIZE_MB`      | Max video size in MB                   | `100`                   |
| `FFMPEG_PATH`            | FFmpeg binary path                     | `ffmpeg`                |
| `JOB_TIMEOUT_MINUTES`    | Job timeout                            | `30`                    |
| `CLEANUP_OLD_FILES_DAYS` | Cleanup files older than N days        | `7`                     |

## Troubleshooting

### FFmpeg not found

```
WARNING: FFmpeg not found. Video processing will fail.
```

**Solution:** Install FFmpeg and add to PATH, or set `FFMPEG_PATH` in `.env`

### Groq API error

```
groq API error (status 401): Invalid API key
```

**Solution:** Check your `GROQ_API_KEY` in `.env`

### File too large

```
file too large or invalid form
```

**Solution:** Increase `MAX_VIDEO_SIZE_MB` in `.env`

## Development

Run with hot reload (install air first):

```bash
go install github.com/cosmtrek/air@latest
air
```

## License

MIT
# mom_feature_api
