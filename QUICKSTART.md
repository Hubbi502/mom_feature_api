# Quick Start Guide

Dokumentasi penggunaan API lengkap tersedia di [API_USAGE.md](API_USAGE.md).

## 🚀 Getting Started

### 1. Install Prerequisites

**FFmpeg (Required):**

- Download: https://ffmpeg.org/download.html
- Windows: Extract and add to PATH
- Or use chocolatey: `choco install ffmpeg`

**Groq API Key (Required):**

- Sign up: https://console.groq.com/
- Create API key

### 2. Setup

```bash
# Navigate to project
cd d:\programming\go\mom_feature

# Install dependencies
go mod download

# Configure environment
# Edit .env and add your GROQ_API_KEY
notepad .env
```

### 3. Run

```bash
# Build
go build -o server.exe cmd/server/main.go

# Run
./server.exe
```

Or run directly:

```bash
go run cmd/server/main.go
```

### 4. Test

Upload a video:

```bash
curl -X POST http://localhost:8080/api/v1/mom/upload-video \
  -F "video=@path/to/meeting.mp4"
```

Check status:

```bash
curl http://localhost:8080/api/v1/mom/jobs/{job_id}
```

## 📡 Integration with Next.js

Add to your Next.js frontend (`src/app/meetings/page.tsx`):

```typescript
const handleVideoUpload = async (file: File) => {
  // 1. Upload to Go API
  const formData = new FormData();
  formData.append("video", file);

  const uploadRes = await fetch(
    "http://localhost:8080/api/v1/mom/upload-video",
    {
      method: "POST",
      body: formData,
    },
  );
  const { job_id } = await uploadRes.json();

  // 2. Poll for completion
  const checkStatus = async () => {
    const statusRes = await fetch(
      `http://localhost:8080/api/v1/mom/jobs/${job_id}`,
    );
    const { job } = await statusRes.json();

    if (job.status === "completed") {
      // 3. Save to your DB
      await fetch("/api/memory/meetings", {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          id: meetingId,
          momContent: job.result.transcription,
          aiSummary: job.result.mom_markdown,
          voiceNoteUrl: job.result.pdf_url,
        }),
      });

      // 4. Extract tasks
      const tasks = job.result.extracted_tasks;
      // Add to your task management
    } else if (job.status !== "failed") {
      setTimeout(checkStatus, 3000);
    }
  };

  checkStatus();
};
```

## 📝 API Quick Reference

| Endpoint                     | Method | Purpose                        |
| ---------------------------- | ------ | ------------------------------ |
| `/api/v1/mom/upload-video`   | POST   | Upload video, start processing |
| `/api/v1/mom/jobs/{id}`      | GET    | Check processing status        |
| `/api/v1/mom/pdf/{filename}` | GET    | Download generated PDF         |
| `/api/v1/health`             | GET    | Health check                   |

## 🔧 Troubleshooting

**Build errors?**

```bash
go mod tidy
go clean -cache
go build -o server.exe cmd/server/main.go
```

**FFmpeg not found?**

```bash
# Check if FFmpeg is installed
ffmpeg -version

# If not found, install and add to PATH
```

**CORS errors from Next.js?**
Update `.env`:

```
ALLOWED_ORIGINS=http://localhost:3000,http://localhost:3001
```
