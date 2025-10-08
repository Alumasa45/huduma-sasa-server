# LiveKit Integration Guide - Webhooks, Recording & API

## Overview

How to use LiveKit with your Go backend for:

1. ✅ Voice agent calls (AI speaks/listens)
2. ✅ Video consultations (doctor-patient)
3. ✅ Recording conversations (audio + video)
4. ✅ Webhooks for events
5. ✅ Saving transcripts to database

---

## LiveKit Components You'll Use

### 1. LiveKit Server

- Handles real-time audio/video
- SIP integration (Twilio calls → LiveKit)
- WebRTC for browser clients

### 2. LiveKit Egress (Recording Service)

- Records rooms automatically
- Saves to S3/Azure/GCS
- Generates MP4 files

### 3. LiveKit Webhooks

- Notifies your Go backend about events
- Real-time event delivery

### 4. LiveKit API

- Create rooms
- Generate tokens
- Start/stop recordings
- Get room info

---

## LiveKit Webhooks (Events Your Go Backend Receives)

### Webhook Endpoint Setup

**Go Backend:**

```go
POST /webhooks/livekit
```

### Webhook Events

| Event                | When                    | What Go Does                                  |
| -------------------- | ----------------------- | --------------------------------------------- |
| `room_started`       | Room created            | Save room metadata                            |
| `room_finished`      | Room closed             | Update conversation status                    |
| `participant_joined` | Someone joins           | Log participant, notify if needed             |
| `participant_left`   | Someone leaves          | Update participant count                      |
| `track_published`    | Audio/video track added | Log media tracks                              |
| `egress_started`     | Recording begins        | Save recording_id                             |
| `egress_ended`       | Recording finished      | **Save recording URL, trigger transcription** |

### Example Webhook Payload

**When recording finishes:**

```json
{
  "event": "egress_ended",
  "id": "EG_XYZ123",
  "room_name": "call-CA12345",
  "egress_id": "EG_XYZ123",
  "started_at": 1696780800,
  "ended_at": 1696782600,
  "status": "complete",
  "error": "",
  "file_results": [
    {
      "filename": "call-CA12345.mp4",
      "duration": 1800,
      "size": 125000000,
      "download_url": "https://your-storage.com/recordings/call-CA12345.mp4",
      "location": "s3://bucket/recordings/call-CA12345.mp4"
    }
  ]
}
```

### Go Webhook Handler

```go
// handler/livekit_webhook_handler.go
package handler

import (
    "encoding/json"
    "net/http"

    "github.com/livekit/protocol/webhook"
    "telemed.com/huduma/internal/service"
    "telemed.com/huduma/internal/util"
)

type LiveKitWebhookHandler struct {
    conversationService service.ConversationService
    recordingService    service.RecordingService
    webhookSecret       string
}

func (h *LiveKitWebhookHandler) HandleWebhook(w http.ResponseWriter, r *http.Request) {
    // 1. Validate webhook signature
    authProvider := webhook.NewSimpleKeyProvider(h.webhookSecret)
    event, err := webhook.ReceiveWebhookEvent(r, authProvider)
    if err != nil {
        util.UnauthorizedError(w, "Invalid webhook signature")
        return
    }

    // 2. Process event based on type
    switch event.GetEvent() {
    case "egress_ended":
        go h.handleRecordingFinished(event)
    case "participant_joined":
        go h.handleParticipantJoined(event)
    case "participant_left":
        go h.handleParticipantLeft(event)
    case "track_published":
        go h.handleTrackPublished(event)
    }

    // 3. Return 200 immediately (LiveKit requires fast response)
    w.WriteHeader(http.StatusOK)
}

func (h *LiveKitWebhookHandler) handleRecordingFinished(event *webhook.WebhookEvent) {
    egressInfo := event.EgressInfo

    // Extract conversation ID from room name
    // Room name format: "call-{twilio_call_sid}" or "appointment-{appt_id}"
    conversationID := h.getConversationIDFromRoom(egressInfo.RoomName)

    // Save recording details
    recording := &domain.Recording{
        ConversationID: conversationID,
        RoomName:       egressInfo.RoomName,
        EgressID:       egressInfo.EgressId,
        Duration:       egressInfo.FileResults[0].Duration,
        FileSize:       egressInfo.FileResults[0].Size,
        DownloadURL:    egressInfo.FileResults[0].DownloadUrl,
        Status:         "completed",
    }

    h.recordingService.SaveRecording(context.Background(), recording)

    // Trigger transcription (call Python agent)
    h.triggerTranscription(recording)
}

func (h *LiveKitWebhookHandler) triggerTranscription(recording *Recording) {
    // Call Python agent to transcribe
    http.Post(
        "http://python-agents:5000/agents/transcribe",
        "application/json",
        map[string]interface{}{
            "conversation_id": recording.ConversationID,
            "recording_url": recording.DownloadURL,
            "duration": recording.Duration,
        },
    )
}
```

---

## LiveKit API (What Go Backend Calls)

### 1. Create Room

```go
// When appointment is booked or call comes in
func (s *LiveKitService) CreateRoom(roomName string, metadata map[string]string) (*Room, error) {
    // Using LiveKit Go SDK
    roomClient := lkroom.NewRoomServiceClient(s.livekitURL, s.apiKey, s.apiSecret)

    room, err := roomClient.CreateRoom(context.Background(), &livekit.CreateRoomRequest{
        Name: roomName,
        EmptyTimeout: 300, // Room closes 5 min after last participant leaves
        MaxParticipants: 10,
        Metadata: encodeMetadata(metadata), // {"caller_phone": "+1234", "tenant_id": "..."}
    })

    return room, err
}
```

**When to call:**

- Appointment booked → Create room for future consultation
- Voice call received → Create room immediately for AI agent

### 2. Generate Participant Token

```go
// Generate token for participant to join room
func (s *LiveKitService) GenerateToken(roomName, participantIdentity string, metadata map[string]string) (string, error) {
    at := auth.NewAccessToken(s.apiKey, s.apiSecret)

    grant := &auth.VideoGrant{
        RoomJoin: true,
        Room:     roomName,
        CanPublish: true,
        CanSubscribe: true,
    }

    at.AddGrant(grant).
        SetIdentity(participantIdentity).
        SetMetadata(encodeMetadata(metadata))

    return at.ToJWT()
}
```

**When to call:**

- Doctor joins consultation → Generate doctor token
- Patient joins via web → Generate patient token
- AI agent needs to join → Generate agent token

### 3. Start Recording (Egress)

```go
// Start recording a room
func (s *LiveKitService) StartRecording(roomName string) (string, error) {
    egressClient := lkegress.NewEgressClient(s.livekitURL, s.apiKey, s.apiSecret)

    req := &livekit.RoomCompositeEgressRequest{
        RoomName: roomName,
        Layout: "speaker", // or "grid"
        AudioOnly: false, // Set to true for audio-only
        FileOutputs: []*livekit.EncodedFileOutput{{
            FileType: livekit.EncodedFileType_MP4,
            Filepath: fmt.Sprintf("recordings/%s.mp4", roomName),
            S3: &livekit.S3Upload{
                AccessKey: s.s3AccessKey,
                Secret: s.s3Secret,
                Region: s.s3Region,
                Bucket: s.s3Bucket,
            },
        }},
    }

    info, err := egressClient.StartRoomCompositeEgress(context.Background(), req)
    if err != nil {
        return "", err
    }

    return info.EgressId, nil
}
```

**When to call:**

- Appointment starts (consultation begins)
- Or: Auto-record all rooms (set in room config)

### 4. Stop Recording

```go
func (s *LiveKitService) StopRecording(egressID string) error {
    egressClient := lkegress.NewEgressClient(s.livekitURL, s.apiKey, s.apiSecret)

    _, err := egressClient.StopEgress(context.Background(), &livekit.StopEgressRequest{
        EgressId: egressID,
    })

    return err
}
```

### 5. Get Room Info

```go
func (s *LiveKitService) GetRoomInfo(roomName string) (*RoomInfo, error) {
    roomClient := lkroom.NewRoomServiceClient(s.livekitURL, s.apiKey, s.apiSecret)

    rooms, err := roomClient.ListRooms(context.Background(), &livekit.ListRoomsRequest{
        Names: []string{roomName},
    })

    if err != nil || len(rooms) == 0 {
        return nil, err
    }

    return &RoomInfo{
        Name: rooms[0].Name,
        NumParticipants: rooms[0].NumParticipants,
        CreationTime: rooms[0].CreationTime,
    }, nil
}
```

---

## Complete Recording Flow

### Scenario 1: AI Voice Call (Record & Transcribe)

```
1. Patient calls clinic
         ↓
2. Go creates LiveKit room:
   POST (LiveKit API) /v1/room
   { name: "call-CA12345", empty_timeout: 300 }
         ↓
3. Go connects Twilio → LiveKit (SIP)
         ↓
4. Python LiveKit Voice Agent joins
   → Room now has 2 participants: caller + agent
         ↓
5. Go starts recording:
   POST (LiveKit API) /v1/egress/room
   {
     room_name: "call-CA12345",
     file_type: "mp4",
     s3_upload: {...}
   }
   → Returns egress_id
         ↓
6. Conversation happens (agent books appointment)
   → Every message saved to Go API as text
         ↓
7. Call ends (both participants leave)
         ↓
8. LiveKit finishes recording:
   → Uploads file to S3
   → Sends webhook to Go:
   POST /webhooks/livekit
   {
     event: "egress_ended",
     egress_id: "EG_XYZ",
     room_name: "call-CA12345",
     file_results: [{
       download_url: "https://s3.../call-CA12345.mp4",
       duration: 180
     }]
   }
         ↓
9. Go Backend:
   a) Saves recording metadata to database
   b) Calls Python transcription agent:
      POST http://python-agents:5000/agents/transcribe
      {
        conversation_id: "conv-uuid",
        recording_url: "https://s3.../call-CA12345.mp4"
      }
         ↓
10. Python Transcription Agent:
    a) Downloads audio from S3
    b) Calls Whisper API (detailed transcription)
    c) Saves full transcript to Go API:
       POST /api/agent/conversations/{id}/transcript
       {
         full_transcript: "Agent: Hello...\nPatient: Hi...",
         language: "en"
       }
         ↓
11. ✅ Complete record saved:
    - Text messages (saved in real-time)
    - Audio/Video file (S3)
    - Full transcript (from Whisper)
```

### Scenario 2: Doctor-Patient Video Consultation (Record)

```
1. Appointment time arrives
         ↓
2. Doctor clicks "Join Consultation" in web app
         ↓
3. Frontend calls Go API:
   POST /api/appointments/{id}/join
   → Returns LiveKit token
         ↓
4. Doctor joins LiveKit room in browser
         ↓
5. Patient clicks link from SMS/email
   → Also gets LiveKit token
   → Joins same room
         ↓
6. Go backend detects 2 participants joined (webhook):
   POST /webhooks/livekit
   { event: "participant_joined" }
         ↓
7. Go automatically starts recording:
   POST (LiveKit API) /v1/egress/room
   {
     room_name: "appointment-{id}",
     audio_only: false,
     video_only: false, // Record both
     s3_upload: {...}
   }
         ↓
8. Consultation happens...
         ↓
9. Both leave room
         ↓
10. Recording finished webhook arrives
         ↓
11. Go saves recording + triggers transcription
```

---

## Database Schema for Recordings

Add to your database:

```sql
CREATE TABLE recordings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id UUID REFERENCES conversations(id) ON DELETE CASCADE,
    appointment_id UUID REFERENCES appointments(id), -- If consultation recording
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,

    -- LiveKit info
    room_name VARCHAR(255) NOT NULL,
    egress_id VARCHAR(255) NOT NULL,

    -- File info
    file_url TEXT NOT NULL,
    file_size_bytes BIGINT,
    duration_seconds INT,

    -- Type
    recording_type VARCHAR(50), -- 'voice_call', 'video_consultation'

    -- Status
    status VARCHAR(50) DEFAULT 'completed',

    -- Transcript
    has_transcript BOOLEAN DEFAULT false,
    full_transcript TEXT,
    transcript_language VARCHAR(10),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_recordings_conversation ON recordings(conversation_id);
CREATE INDEX idx_recordings_appointment ON recordings(appointment_id);
CREATE INDEX idx_recordings_room ON recordings(room_name);
```

---

## Go Services Needed

### LiveKitService

```go
type LiveKitService interface {
    // Room management
    CreateRoom(roomName string, metadata map[string]string) (*Room, error)
    GetRoom(roomName string) (*Room, error)
    DeleteRoom(roomName string) error
    ListRooms() ([]*Room, error)

    // Token generation
    GenerateToken(roomName, participantID string, metadata map[string]string) (string, error)

    // Recording (Egress)
    StartRecording(roomName string, audioOnly bool) (egressID string, error)
    StopRecording(egressID string) error

    // SIP (for phone calls)
    GetSIPURI(roomName string) (string, error)
}
```

### RecordingService

```go
type RecordingService interface {
    SaveRecording(ctx, conversationID, roomName, egressID, fileURL string, duration, fileSize int64) error
    GetRecording(ctx, conversationID string) (*Recording, error)
    SaveTranscript(ctx, recordingID, transcript, language string) error
    GetTranscript(ctx, recordingID string) (string, error)
}
```

---

## Complete Implementation Example

### 1. Go Backend Webhook Handler

```go
// internal/handler/livekit_webhook_handler.go
package handler

import (
    "context"
    "encoding/json"
    "net/http"

    lkwebhook "github.com/livekit/protocol/webhook"
    "telemed.com/huduma/internal/service"
)

type LiveKitWebhookHandler struct {
    recordingService service.RecordingService
    pythonAgentURL   string
    webhookSecret    string
}

func NewLiveKitWebhookHandler(recordingService service.RecordingService, webhookSecret, pythonURL string) *LiveKitWebhookHandler {
    return &LiveKitWebhookHandler{
        recordingService: recordingService,
        webhookSecret:    webhookSecret,
        pythonAgentURL:   pythonURL,
    }
}

func (h *LiveKitWebhookHandler) HandleWebhook(w http.ResponseWriter, r *http.Request) {
    // Validate signature
    authProvider := lkwebhook.NewSimpleKeyProvider(h.webhookSecret)
    event, err := lkwebhook.ReceiveWebhookEvent(r, authProvider)
    if err != nil {
        http.Error(w, "Invalid signature", http.StatusUnauthorized)
        return
    }

    // Process asynchronously
    go h.processEvent(event)

    // Return immediately
    w.WriteHeader(http.StatusOK)
}

func (h *LiveKitWebhookHandler) processEvent(event *lkwebhook.WebhookEvent) {
    ctx := context.Background()

    switch event.GetEvent() {
    case "egress_ended":
        h.handleEgressEnded(ctx, event)
    case "participant_joined":
        h.logParticipantJoined(ctx, event)
    case "participant_left":
        h.checkRoomEmpty(ctx, event)
    }
}

func (h *LiveKitWebhookHandler) handleEgressEnded(ctx context.Context, event *lkwebhook.WebhookEvent) {
    egressInfo := event.EgressInfo

    // Get conversation ID from room name
    conversationID := extractConversationID(egressInfo.RoomName)

    // Save recording
    recording := &domain.Recording{
        ConversationID: conversationID,
        RoomName:       egressInfo.RoomName,
        EgressID:       egressInfo.EgressId,
        FileURL:        egressInfo.FileResults[0].DownloadUrl,
        Duration:       egressInfo.FileResults[0].Duration,
        FileSize:       egressInfo.FileResults[0].Size,
        RecordingType:  "voice_call", // or "video_consultation"
        Status:         "completed",
    }

    err := h.recordingService.SaveRecording(ctx, recording)
    if err != nil {
        log.Printf("Failed to save recording: %v", err)
        return
    }

    // Trigger Python transcription agent
    h.callPythonTranscriber(recording)
}

func (h *LiveKitWebhookHandler) callPythonTranscriber(recording *Recording) {
    payload := map[string]interface{}{
        "conversation_id": recording.ConversationID,
        "recording_url":   recording.FileURL,
        "duration":        recording.Duration,
    }

    http.Post(
        h.pythonAgentURL + "/agents/transcribe",
        "application/json",
        payload,
    )
}
```

### 2. Recording Repository

```go
type RecordingRepository interface {
    Create(ctx context.Context, recording *Recording) error
    GetByConversationID(ctx context.Context, conversationID string) (*Recording, error)
    UpdateTranscript(ctx context.Context, recordingID, transcript, language string) error
}
```

### 3. Python Transcription Agent

```python
# agents/transcriber.py
from fastapi import FastAPI, Request
import openai
import requests

app = FastAPI()

@app.post("/agents/transcribe")
async def transcribe_recording(request: Request):
    data = await request.json()
    conversation_id = data["conversation_id"]
    recording_url = data["recording_url"]

    # 1. Download recording
    audio_file = download_from_url(recording_url)

    # 2. Extract audio (if video file)
    audio_path = extract_audio(audio_file)  # FFmpeg

    # 3. Transcribe with Whisper
    with open(audio_path, "rb") as f:
        transcript = openai.Audio.transcribe(
            model="whisper-1",
            file=f,
            language="en",
            response_format="verbose_json",
            timestamp_granularities=["segment"]
        )

    # 4. Format transcript with speaker labels
    formatted_transcript = format_transcript_with_speakers(transcript)

    # 5. Save to Go backend
    huduma_api.save_transcript(
        conversation_id=conversation_id,
        full_transcript=formatted_transcript,
        language="en"
    )

    return {"status": "completed", "conversation_id": conversation_id}

def format_transcript_with_speakers(whisper_response):
    """Convert Whisper output to readable transcript"""
    transcript = ""
    for segment in whisper_response["segments"]:
        timestamp = format_timestamp(segment["start"])
        text = segment["text"]

        # Simple speaker detection (Agent vs Guest)
        speaker = detect_speaker(text)  # Your logic
        transcript += f"[{timestamp}] {speaker}: {text}\n"

    return transcript
```

### 4. Transcript API Endpoint (Go)

```go
// For Python agent to save transcript
POST /api/agent/conversations/{id}/transcript
Authorization: Bearer {API_KEY}

{
  "full_transcript": "[00:00] Agent: Hello...\n[00:05] Guest: Hi...",
  "language": "en"
}
```

**Handler:**

```go
func (h *AgentHandler) SaveTranscript(w http.ResponseWriter, r *http.Request) {
    conversationID := r.PathValue("id")

    var req struct {
        FullTranscript string `json:"full_transcript"`
        Language       string `json:"language"`
    }

    json.NewDecoder(r.Body).Decode(&req)

    err := h.recordingService.SaveTranscript(
        r.Context(),
        conversationID,
        req.FullTranscript,
        req.Language,
    )

    if err != nil {
        util.InternalServerError(w, "Failed to save transcript")
        return
    }

    util.OKResponse(w, map[string]string{"message": "Transcript saved"})
}
```

---

## Configuration

### config.yaml

```yaml
livekit:
  url: "wss://your-livekit-server.com"
  api_key: "APIxxxxxx"
  api_secret: "secretxxxxxx"
  webhook_secret: "webhookxxxxxx"

  # SIP trunk (for phone calls)
  sip_trunk_id: "ST_xxxxx"

  # Recording (Egress)
  recording:
    enabled: true
    auto_record_consultations: true
    audio_only_for_voice_calls: true

  # Storage
  s3:
    bucket: "huduma-recordings"
    region: "us-east-1"
    access_key: "AKIA..."
    secret_key: "..."

python_agents:
  base_url: "http://localhost:5000"
  api_key: "agent-api-key"
```

---

## What Gets Saved to Database

### For Each Voice Call:

**1. Conversation record:**

```
id: conv-uuid
guest_phone: "+1234567890"
channel: "voice"
status: "completed"
```

**2. All messages (transcribed):**

```
Message 1: [Agent] "Hello! May I have your name?"
Message 2: [Guest] "Alice Johnson"
Message 3: [Agent] "Thank you Alice..."
Message 4: [Guest] "I'd like to see Dr. Smith"
... (entire conversation as text)
```

**3. Recording:**

```
id: rec-uuid
conversation_id: conv-uuid
file_url: "https://s3.../call-CA12345.mp4"
duration: 180 seconds
```

**4. Full Transcript (from Whisper):**

```
[00:00] Agent: Hello! This is the clinic's AI assistant. May I have your name?
[00:05] Guest: My name is Alice Johnson
[00:12] Agent: Thank you Alice. Which doctor would you like to see?
[00:18] Guest: I'd like to see Dr. Smith please
[00:25] Agent: Great choice! When would you like your appointment?
...
```

**5. Appointment:**

```
id: appt-uuid
conversation_id: conv-uuid (links back!)
guest_name: "Alice Johnson"
doctor_id: doctor-uuid
scheduled_at: "2025-10-08T14:00:00Z"
```

---

## Summary

### LiveKit Webhooks You Handle:

1. **`egress_ended`** → Recording finished

   - Save recording URL
   - Trigger transcription

2. **`participant_joined`** → Someone joins

   - Log who joined
   - Maybe start recording

3. **`participant_left`** → Someone leaves
   - Check if room empty
   - Stop recording if needed

### LiveKit API You Call:

1. **Create Room** → When appointment booked or call received
2. **Generate Token** → When participant needs to join
3. **Start Recording** → When consultation starts
4. **Stop Recording** → When consultation ends

### What You Record:

1. **Real-time messages** → Saved as conversation happens
2. **Audio/Video file** → Saved to S3 via LiveKit Egress
3. **Full transcript** → Generated by Whisper, saved to database

### The Flow:

```
Voice Call/Video → LiveKit Room → Recording → Webhook → Go saves metadata
                                              ↓
                                         Trigger Python
                                              ↓
                                    Python downloads, transcribes
                                              ↓
                                    Saves transcript to Go API
                                              ↓
                                  ✅ Complete record in database
```

**You get BOTH:**

- Real-time text (from Speech-to-Text during call)
- High-quality transcript (from Whisper post-call)
- Audio/Video file for playback

Ready to implement this? 🚀

