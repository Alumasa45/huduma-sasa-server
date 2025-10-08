# Appointment Booking System - Design Document

## Overview

Simple appointment booking system with **ONE Python AI agent** that handles booking via multiple channels:

1. **WhatsApp Text** - Agent chats with user via WhatsApp messages
2. **WhatsApp Voice** - Agent speaks with user via WhatsApp voice calls (requires Meta Business verification) 🆕
3. **Phone Calls** (LiveKit) - Agent speaks with user via regular phone calls
4. **Mobile App** - Text chat or voice calls via mobile app

Plus **Receptionist** (human) can book via web interface.

All use the same Go backend API to save conversations and book appointments.

**Key Update:** WhatsApp now supports voice calls via [Twilio WhatsApp Business Calling](https://www.twilio.com/en-us/voice/whatsapp-business-calling)!

---

## Database Schema

### 1. Conversations Table

**Purpose:** Track all interactions with AI agent (for auditing and review)

```sql
CREATE TABLE conversations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,

    -- Guest info
    guest_phone VARCHAR(50) NOT NULL,
    guest_name VARCHAR(255),
    guest_email VARCHAR(255),

    -- Conversation metadata
    channel VARCHAR(50) NOT NULL, -- 'whatsapp_text', 'whatsapp_voice', 'phone_call', 'mobile_app_chat', 'mobile_app_voice'
    status VARCHAR(50) NOT NULL DEFAULT 'active', -- 'active', 'completed'

    -- Result
    appointment_id UUID, -- Links to appointment if booked

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ended_at TIMESTAMPTZ
);

CREATE INDEX idx_conversations_phone ON conversations(guest_phone);
CREATE INDEX idx_conversations_tenant ON conversations(tenant_id);
```

### 2. Conversation Messages Table

**Purpose:** Store every message exchanged (user ↔ agent)

```sql
CREATE TABLE conversation_messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id UUID NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,

    -- Message
    sender_type VARCHAR(50) NOT NULL, -- 'guest', 'agent'
    message_text TEXT NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_messages_conversation ON conversation_messages(conversation_id);
CREATE INDEX idx_messages_created ON conversation_messages(created_at DESC);
```

### 3. Doctors Table (Extends Users)

**Purpose:** Store doctor-specific information

```sql
CREATE TABLE doctors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,

    -- Doctor info
    specialization VARCHAR(255),
    consultation_fee DECIMAL(10, 2),

    -- Availability
    is_accepting_appointments BOOLEAN DEFAULT true,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE(user_id, tenant_id)
);

CREATE INDEX idx_doctors_user_id ON doctors(user_id);
CREATE INDEX idx_doctors_tenant_id ON doctors(tenant_id);
CREATE INDEX idx_doctors_accepting ON doctors(is_accepting_appointments);
```

### 4. Appointments Table

**Purpose:** Store all booked appointments

```sql
CREATE TABLE appointments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    conversation_id UUID REFERENCES conversations(id), -- How it was booked

    -- Doctor
    doctor_id UUID NOT NULL REFERENCES doctors(id),

    -- Patient (guest - no registration needed)
    guest_phone VARCHAR(50) NOT NULL,
    guest_name VARCHAR(255) NOT NULL,
    guest_email VARCHAR(255),

    -- Schedule
    scheduled_at TIMESTAMPTZ NOT NULL,
    duration INT NOT NULL DEFAULT 30, -- minutes

    -- Details
    reason TEXT,
    notes TEXT, -- Additional notes from receptionist

    -- Status
    status VARCHAR(50) NOT NULL DEFAULT 'scheduled',
    -- 'scheduled', 'confirmed', 'completed', 'cancelled', 'no_show'

    -- Who created
    created_by_type VARCHAR(50) NOT NULL, -- 'agent', 'receptionist'
    created_by_user_id UUID REFERENCES users(id), -- If receptionist

    -- Cancellation
    cancelled_at TIMESTAMPTZ,
    cancelled_by UUID REFERENCES users(id),
    cancellation_reason TEXT,

    -- Google Calendar integration
    google_calendar_event_id VARCHAR(255), -- Google Calendar event ID

    -- LiveKit video call
    livekit_room_id VARCHAR(255), -- LiveKit room for video consultation
    livekit_room_url TEXT, -- URL to join LiveKit room

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_appointments_doctor ON appointments(doctor_id);
CREATE INDEX idx_appointments_phone ON appointments(guest_phone);
CREATE INDEX idx_appointments_scheduled ON appointments(scheduled_at);
CREATE INDEX idx_appointments_status ON appointments(status);
CREATE INDEX idx_appointments_tenant ON appointments(tenant_id);
CREATE INDEX idx_appointments_google_event ON appointments(google_calendar_event_id);
```

### 5. Doctor Calendar Settings Table

**Purpose:** Store Google Calendar OAuth tokens for doctors

```sql
CREATE TABLE doctor_calendar_settings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    doctor_id UUID NOT NULL REFERENCES doctors(id) ON DELETE CASCADE,

    -- Google OAuth tokens (MUST ENCRYPT!)
    google_access_token TEXT,
    google_refresh_token TEXT,
    google_token_expires_at TIMESTAMPTZ,

    -- Calendar settings
    google_calendar_id VARCHAR(255), -- Which calendar to use
    auto_create_events BOOLEAN DEFAULT true,
    auto_create_meet_links BOOLEAN DEFAULT true,

    -- Status
    is_connected BOOLEAN DEFAULT false,
    last_sync_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE(doctor_id)
);

CREATE INDEX idx_doctor_calendar_doctor_id ON doctor_calendar_settings(doctor_id);
```

---

## Domain Models

### Conversation

```go
type Conversation struct {
    ID           string
    TenantID     string
    GuestPhone   string
    GuestName    string
    GuestEmail   string
    Channel      string // 'whatsapp', 'voice'
    Status       string // 'active', 'completed'
    AppointmentID *string
    CreatedAt    time.Time
    EndedAt      *time.Time
}
```

### ConversationMessage

```go
type ConversationMessage struct {
    ID             string
    ConversationID string
    SenderType     string // 'guest', 'agent'
    MessageText    string
    CreatedAt      time.Time
}
```

### Doctor

```go
type Doctor struct {
    ID                      string
    UserID                  string
    TenantID                string
    Specialization          string
    ConsultationFee         float64
    IsAcceptingAppointments bool
    CreatedAt               time.Time
    UpdatedAt               time.Time
}

// With user info
type DoctorWithUser struct {
    Doctor    *Doctor
    FirstName string
    LastName  string
    Email     string
}
```

### Appointment

```go
type Appointment struct {
    ID                    string
    TenantID              string
    ConversationID        *string
    DoctorID              string
    GuestPhone            string
    GuestName             string
    GuestEmail            string
    ScheduledAt           time.Time
    Duration              int
    Reason                string
    Notes                 string
    Status                string
    CreatedByType         string
    CreatedByUserID       *string
    CancelledAt           *time.Time
    CancelledBy           *string
    CancellationReason    string
    GoogleCalendarEventID string  // Google Calendar event ID
    LiveKitRoomID         string  // LiveKit room ID
    LiveKitRoomURL        string  // LiveKit room URL for video call
    CreatedAt             time.Time
    UpdatedAt             time.Time
}

type DoctorCalendarSettings struct {
    ID                    string
    DoctorID              string
    GoogleAccessToken     string  // Encrypted
    GoogleRefreshToken    string  // Encrypted
    GoogleTokenExpiresAt  time.Time
    GoogleCalendarID      string
    AutoCreateEvents      bool
    AutoCreateMeetLinks   bool
    IsConnected           bool
    LastSyncAt            *time.Time
    CreatedAt             time.Time
    UpdatedAt             time.Time
}

type AppointmentStatus string
const (
    AppointmentStatusScheduled  AppointmentStatus = "scheduled"
    AppointmentStatusConfirmed  AppointmentStatus = "confirmed"
    AppointmentStatusCompleted  AppointmentStatus = "completed"
    AppointmentStatusCancelled  AppointmentStatus = "cancelled"
    AppointmentStatusNoShow     AppointmentStatus = "no_show"
)
```

---

## API Endpoints

### For AI Agent (API Key Auth)

```
# Conversations
POST   /api/agent/conversations                    - Start conversation
POST   /api/agent/conversations/{id}/messages      - Save message
GET    /api/agent/conversations/phone/{number}     - Get active conversation
PUT    /api/agent/conversations/{id}/complete      - End conversation

# Doctors
GET    /api/agent/doctors                          - List doctors

# Appointments
POST   /api/agent/appointments                     - Book appointment
GET    /api/agent/appointments/phone/{number}      - Get appointments by phone
```

### For Receptionist (JWT Auth)

```
# Doctors
GET    /api/doctors                                - List all doctors
GET    /api/doctors/{id}                           - Get doctor details
POST   /api/doctors                                - Add doctor profile

# Appointments
POST   /api/appointments                           - Book appointment (receptionist)
GET    /api/appointments                           - List appointments (filter by date/doctor)
GET    /api/appointments/{id}                      - Get appointment details
PUT    /api/appointments/{id}                      - Update appointment
DELETE /api/appointments/{id}                      - Cancel appointment
POST   /api/appointments/{id}/confirm              - Confirm appointment
POST   /api/appointments/{id}/complete             - Mark complete
POST   /api/appointments/{id}/no-show              - Mark no-show

# Search
GET    /api/appointments/search?phone={number}     - Search by phone
GET    /api/appointments/search?name={name}        - Search by name
GET    /api/appointments/today                     - Today's appointments
GET    /api/appointments/upcoming                  - Upcoming appointments

# Google Calendar Integration (Doctors only)
GET    /api/calendar/connect                       - Get OAuth URL for Google
GET    /api/calendar/callback                      - OAuth callback handler
GET    /api/calendar/status                        - Check if connected
POST   /api/calendar/disconnect                    - Disconnect Google Calendar
POST   /api/calendar/sync                          - Manual sync appointments
```

---

## Request/Response Examples

### 1. AI Agent: Start Conversation

**Request:**

```http
POST /api/agent/conversations
Authorization: Bearer {API_KEY}
Content-Type: application/json

{
  "guest_phone": "+1234567890",
  "channel": "whatsapp",
  "tenant_id": "tenant-uuid"
}
```

**Response:**

```json
{
  "success": true,
  "data": {
    "conversation_id": "conv-abc123",
    "status": "active"
  }
}
```

### 2. AI Agent: Save Message

**Request:**

```http
POST /api/agent/conversations/conv-abc123/messages
Authorization: Bearer {API_KEY}

{
  "sender_type": "guest",
  "message_text": "I want to book an appointment"
}
```

**Response:**

```json
{
  "success": true,
  "data": {
    "message_id": "msg-xyz789"
  }
}
```

### 3. AI Agent: List Doctors

**Request:**

```http
GET /api/agent/doctors?tenant_id=tenant-uuid
Authorization: Bearer {API_KEY}
```

**Response:**

```json
{
  "success": true,
  "data": [
    {
      "id": "doctor-uuid-1",
      "first_name": "Jane",
      "last_name": "Smith",
      "email": "jane@clinic.com",
      "specialization": "General Practitioner",
      "is_accepting_appointments": true
    },
    {
      "id": "doctor-uuid-2",
      "first_name": "John",
      "last_name": "Doe",
      "email": "john@clinic.com",
      "specialization": "Cardiologist",
      "is_accepting_appointments": true
    }
  ]
}
```

### 4. AI Agent: Book Appointment

**Request:**

```http
POST /api/agent/appointments
Authorization: Bearer {API_KEY}

{
  "conversation_id": "conv-abc123",
  "guest_phone": "+1234567890",
  "guest_name": "Alice Johnson",
  "guest_email": "alice@example.com",
  "doctor_id": "doctor-uuid-1",
  "scheduled_at": "2025-10-08T14:00:00Z",
  "duration": 30,
  "reason": "Annual checkup",
  "tenant_id": "tenant-uuid"
}
```

**Response:**

```json
{
  "success": true,
  "data": {
    "appointment_id": "appt-uuid",
    "doctor_name": "Dr. Jane Smith",
    "scheduled_at": "2025-10-08T14:00:00Z",
    "duration": 30,
    "confirmation_message": "Appointment confirmed for Oct 8, 2025 at 2:00 PM with Dr. Jane Smith"
  }
}
```

### 5. Receptionist: Book Appointment

**Request:**

```http
POST /api/appointments
Authorization: Bearer {JWT_TOKEN}

{
  "guest_phone": "+0987654321",
  "guest_name": "Bob Williams",
  "guest_email": "bob@example.com",
  "doctor_id": "doctor-uuid-2",
  "scheduled_at": "2025-10-09T10:00:00Z",
  "duration": 45,
  "reason": "Follow-up consultation",
  "notes": "Patient requested morning slot"
}
```

**Response:**

```json
{
  "success": true,
  "data": {
    "id": "appt-uuid-2",
    "doctor_name": "Dr. John Doe",
    "guest_name": "Bob Williams",
    "guest_phone": "+0987654321",
    "scheduled_at": "2025-10-09T10:00:00Z",
    "duration": 45,
    "status": "scheduled",
    "created_by_type": "receptionist"
  }
}
```

### 6. Receptionist: List Today's Appointments

**Request:**

```http
GET /api/appointments/today
Authorization: Bearer {JWT_TOKEN}
```

**Response:**

```json
{
  "success": true,
  "data": [
    {
      "id": "appt-1",
      "doctor_name": "Dr. Jane Smith",
      "guest_name": "Alice Johnson",
      "guest_phone": "+1234567890",
      "scheduled_at": "2025-10-07T14:00:00Z",
      "duration": 30,
      "reason": "Annual checkup",
      "status": "scheduled"
    },
    {
      "id": "appt-2",
      "doctor_name": "Dr. John Doe",
      "guest_name": "Bob Williams",
      "guest_phone": "+0987654321",
      "scheduled_at": "2025-10-07T15:30:00Z",
      "duration": 45,
      "reason": "Follow-up",
      "status": "confirmed"
    }
  ]
}
```

---

## User Flows

### Flow 1: AI Agent Books Appointment (WhatsApp)

```
1. Guest sends WhatsApp: "I need an appointment"
         ↓
2. Twilio webhook → Python Agent

3. Python Agent:
   POST /api/agent/conversations
   { guest_phone: "+1234...", channel: "whatsapp" }
   → Gets conversation_id
         ↓
4. Agent: "Hi! What's your name?"
   POST /api/agent/conversations/{id}/messages
   { sender_type: "agent", message_text: "Hi! What's your name?" }
         ↓
5. Guest: "Alice Johnson"
   POST /api/agent/conversations/{id}/messages
   { sender_type: "guest", message_text: "Alice Johnson" }
         ↓
6. Agent: "Which doctor would you like to see?"
   GET /api/agent/doctors
   → Shows list of doctors
         ↓
7. Guest: "Dr. Smith"
         ↓
8. Agent: "What time works for you?"
         ↓
9. Guest: "Tomorrow at 2pm"
         ↓
10. Agent: "What's the reason?"
         ↓
11. Guest: "Annual checkup"
         ↓
12. Agent books:
    POST /api/agent/appointments
    {
      guest_phone: "+1234...",
      guest_name: "Alice Johnson",
      doctor_id: "doctor-uuid",
      scheduled_at: "2025-10-08T14:00:00Z",
      reason: "Annual checkup"
    }
         ↓
13. Agent: "✅ Booked! Oct 8 at 2pm with Dr. Smith"
    PUT /api/agent/conversations/{id}/complete
```

### Flow 2: Receptionist Books Appointment (Web)

```
1. Receptionist logs in (JWT token)
         ↓
2. Opens booking form

3. Enters patient info:
   - Phone: +0987654321
   - Name: Bob Williams
   - Email: bob@example.com
         ↓
4. Selects doctor from dropdown:
   GET /api/doctors
   → Shows list
         ↓
5. Selects date/time from calendar
         ↓
6. Enters reason: "Follow-up consultation"
         ↓
7. Clicks "Book Appointment"
   POST /api/appointments
   {
     guest_phone: "+0987...",
     guest_name: "Bob Williams",
     doctor_id: "doctor-uuid",
     scheduled_at: "2025-10-09T10:00:00Z",
     reason: "Follow-up consultation"
   }
         ↓
8. System confirms booking
   → Shows confirmation screen
   → Sends SMS to patient (optional)
```

### Flow 3: AI Agent Books via Voice Call (LiveKit + Twilio SIP)

```
1. Patient calls clinic number: +1-555-CLINIC (Twilio Phone Number)
         ↓
2. Twilio Voice receives call
   → Executes TwiML: <Dial><Sip>sip:clinic@livekit-domain</Sip></Dial>
   → Forwards call via SIP trunk to LiveKit
         ↓
3. LiveKit SIP Service receives incoming call:
   a) Creates LiveKit room: "sip-call-{call_id}"
   b) Connects Twilio caller to room (audio bridge)
   c) Sends webhook: POST /webhooks/livekit/sip-call (Go Backend)
      {
        "event": "sip_trunk_call_started",
        "room_name": "sip-call-123",
        "caller_number": "+1234567890"
      }
         ↓
4. Go Backend receives LiveKit webhook:
   a) Creates conversation in database:
      { guest_phone: "+1234...", channel: "voice", room_name: "sip-call-123" }
   b) Notifies Python Voice Agent to join room:
      POST http://python-agent:5000/join-room
      { room_name: "sip-call-123", conversation_id: "conv-uuid" }
         ↓
5. Python LiveKit Voice Agent joins room
   → Agent starts listening to caller's audio
   → Patient hears: "Hello! I'm the clinic's AI assistant. May I have your name?"
         ↓
   → Saves to Go API:
   POST /api/agent/conversations/{id}/messages
   { sender_type: "agent", message_text: "Hello! May I have your name?" }
         ↓
7. Patient SPEAKS: "My name is Alice Johnson"
   → Agent hears via LiveKit (Speech-to-Text)
   → Saves to Go API:
   POST /api/agent/conversations/{id}/messages
   { sender_type: "guest", message_text: "My name is Alice Johnson" }
         ↓
8. Agent SPEAKS: "Thank you Alice. Which doctor would you like to see?"
   → Calls Go API: GET /api/agent/doctors
   → Reads out doctor names
   → Saves message to Go API
         ↓
9. Patient SPEAKS: "Dr. Smith please"
   → Agent saves to Go API
         ↓
10. Agent SPEAKS: "Great! When would you like your appointment?"
         ↓
11. Patient SPEAKS: "Tomorrow at 2pm"
   → Agent parses date/time
         ↓
12. Agent SPEAKS: "What's the reason for your visit?"
         ↓
13. Patient SPEAKS: "Annual checkup"
         ↓
14. Agent books appointment:
    POST /api/agent/appointments
    {
      conversation_id: "conv-uuid",
      guest_phone: "+1234...",
      guest_name: "Alice Johnson",
      doctor_id: "doctor-uuid",
      scheduled_at: "2025-10-08T14:00:00Z",
      reason: "Annual checkup"
    }
    → Go Backend:
      - Creates appointment
      - Creates LiveKit room for the consultation
      - Returns appointment details
         ↓
15. Agent SPEAKS: "Perfect! Your appointment is confirmed for October 8th at 2pm
    with Dr. Smith. You'll receive a text message with the video call link.
    Is there anything else I can help you with?"
         ↓
16. Patient: "No, that's all"
         ↓
17. Agent: "Great! Have a wonderful day. Goodbye!"
    → Saves final messages
    → PUT /api/agent/conversations/{id}/complete
    → Agent leaves LiveKit room
    → Twilio call ends (SIP disconnect)
```

**Key Technical Details:**

- ✅ Twilio → SIP → LiveKit (no direct Go webhook from Twilio Voice)
- ✅ LiveKit SIP service handles the phone call
- ✅ LiveKit webhook notifies Go backend when call starts
- ✅ Python agent joins LiveKit room to talk to caller
- ✅ All audio recorded by LiveKit Egress
- ✅ Transcription happens in real-time via Speech-to-Text

**All voice conversation transcribed and saved in database!**

---

## Google Calendar + LiveKit Integration

### How It Works

When an appointment is booked (by agent or receptionist), the system automatically:

1. ✅ Creates **LiveKit room** for video consultation
2. ✅ Creates **Google Calendar event** on doctor's calendar
3. ✅ Adds **LiveKit room link** to calendar event (not Google Meet!)
4. ✅ Adds patient as guest (if they have email)
5. ✅ Sets reminders

**Result:** Doctor sees appointment in Google Calendar with LiveKit video call link!

### Setup Flow (One-Time per Doctor)

```
1. Doctor logs in to web portal
         ↓
2. Goes to Settings → Calendar
         ↓
3. Clicks "Connect Google Calendar"
   GET /api/calendar/connect
   → Returns Google OAuth URL
         ↓
4. Redirect to Google consent screen
   → Doctor approves access
         ↓
5. Google redirects back:
   GET /api/calendar/callback?code=XXX
         ↓
6. Go Backend:
   - Exchanges code for tokens
   - Saves tokens (encrypted) to doctor_calendar_settings
   - Returns success
         ↓
7. ✅ Connected! Future appointments auto-sync
```

### Automatic Calendar Event Creation

**When appointment is booked:**

```go
func (s *appointmentService) BookAppointment(ctx, req) (*Appointment, error) {
    // 1. Create LiveKit room for video consultation
    roomID := fmt.Sprintf("appointment-%s", uuid.New().String())
    liveKitRoom, err := s.liveKitService.CreateRoom(roomID)
    if err != nil {
        return nil, err
    }

    // 2. Create appointment in database with LiveKit room
    appointment := createAppointment(req)
    appointment.LiveKitRoomID = liveKitRoom.Name
    appointment.LiveKitRoomURL = fmt.Sprintf("https://your-app.com/room/%s", liveKitRoom.Name)
    s.repo.Create(ctx, appointment)

    // 3. Check if doctor has Google Calendar connected
    calendarSettings := s.calendarRepo.GetByDoctorID(ctx, appointment.DoctorID)

    if calendarSettings != nil && calendarSettings.IsConnected && calendarSettings.AutoCreateEvents {
        // 4. Create Google Calendar event with LiveKit link (async)
        go s.createGoogleCalendarEvent(appointment, calendarSettings)
    }

    return appointment
}

func (s *appointmentService) createGoogleCalendarEvent(appt *Appointment, settings *DoctorCalendarSettings) {
    // Get valid OAuth token (refresh if expired)
    token := s.googleCalendarService.GetValidToken(settings)

    // Build description with LiveKit link
    description := fmt.Sprintf(`Reason: %s
Phone: %s

📹 Video Call: %s

Click the link above to join the video consultation.`,
        appt.Reason,
        appt.GuestPhone,
        appt.LiveKitRoomURL,
    )

    // Create calendar event
    event := &calendar.Event{
        Summary:     fmt.Sprintf("Patient: %s", appt.GuestName),
        Description: description,
        Start: &calendar.EventDateTime{
            DateTime: appt.ScheduledAt.Format(time.RFC3339),
        },
        End: &calendar.EventDateTime{
            DateTime: appt.ScheduledAt.Add(time.Duration(appt.Duration) * time.Minute).Format(time.RFC3339),
        },
        Location: appt.LiveKitRoomURL, // LiveKit link in location field
        Reminders: &calendar.EventReminders{
            UseDefault: false,
            Overrides: []*calendar.EventReminder{
                {Method: "email", Minutes: 60},
                {Method: "popup", Minutes: 10},
            },
        },
    }

    // Add patient as attendee if they have email
    if appt.GuestEmail != "" {
        event.Attendees = []*calendar.EventAttendee{
            {Email: appt.GuestEmail},
        }
    }

    // Create event in Google Calendar
    createdEvent, err := s.googleCalendarService.CreateEvent(
        settings.GoogleCalendarID,
        event,
        token,
    )

    if err == nil {
        // Save Google Calendar event ID
        s.repo.UpdateGoogleCalendarEventID(appt.ID, createdEvent.Id)
    }
}
```

### What Gets Created

**1. LiveKit Room (Video Call):**

- Room ID: `appointment-{uuid}`
- Room URL: `https://your-app.com/room/appointment-{uuid}`
- Persistent room (stays open for appointment duration)

**2. Google Calendar Event:**

- **Title:** "Patient: Alice Johnson"
- **Description:** Reason + phone + **LiveKit video link**
- **Time:** Scheduled appointment time
- **Duration:** 30 minutes (or custom)
- **Location:** LiveKit room URL
- **Attendees:** Patient email (if provided)
- **Reminders:** 1 hour before, 10 minutes before

**Patient receives (if email provided):**

- Email invitation from doctor's Google Calendar
- **LiveKit room link** (to join video call)
- Google Calendar reminders

**Patient can join via:**

- Click link in email
- Click link in calendar event
- Your web app (shows LiveKit room URL)

### Configuration

Add to `config.yaml`:

```yaml
# Google Calendar (for scheduling only)
google_calendar:
  client_id: "your-client-id.apps.googleusercontent.com"
  client_secret: "your-client-secret"
  redirect_url: "http://localhost:8080/api/calendar/callback"

# LiveKit (for video calls)
livekit:
  url: "wss://your-livekit-server.com"
  api_key: "your-api-key"
  api_secret: "your-api-secret"
  room_url_template: "https://your-app.com/room/{room_id}"
```

### API Endpoints Detail

#### 1. Connect Google Calendar

```http
GET /api/calendar/connect
Authorization: Bearer {DOCTOR_JWT_TOKEN}
```

**Response:**

```json
{
  "success": true,
  "data": {
    "auth_url": "https://accounts.google.com/o/oauth2/v2/auth?client_id=...&redirect_uri=...&scope=calendar.events"
  }
}
```

Frontend redirects doctor to this URL.

#### 2. OAuth Callback

```http
GET /api/calendar/callback?code=XXX&state=YYY
```

**Process:**

1. Exchange code for tokens
2. Get doctor's primary calendar ID
3. Save encrypted tokens to database
4. Redirect to success page

#### 3. Check Calendar Status

```http
GET /api/calendar/status
Authorization: Bearer {DOCTOR_JWT_TOKEN}
```

**Response:**

```json
{
  "success": true,
  "data": {
    "is_connected": true,
    "calendar_email": "doctor@gmail.com",
    "calendar_name": "Primary",
    "auto_create_events": true,
    "auto_create_meet_links": true,
    "last_sync_at": "2025-10-07T14:30:00Z"
  }
}
```

#### 4. Disconnect

```http
POST /api/calendar/disconnect
Authorization: Bearer {DOCTOR_JWT_TOKEN}
```

Removes tokens and stops auto-sync.

### Benefits

**For Doctors:**

- ✅ All appointments appear in Google Calendar automatically
- ✅ **LiveKit room link** in calendar event
- ✅ Get Google Calendar mobile notifications
- ✅ Easy to see schedule
- ✅ Can share calendar with staff
- ✅ Click calendar event to join LiveKit call

**For Patients:**

- ✅ Receive Google Calendar invite (if they provide email)
- ✅ Get **LiveKit room link** for video consultation
- ✅ Google Calendar reminders
- ✅ Easy to join call (click LiveKit link in calendar)

**For System:**

- ✅ Professional appearance
- ✅ Reduces no-shows (more reminders)
- ✅ Easier for doctors to adopt
- ✅ Uses your existing LiveKit infrastructure
- ✅ Google Calendar for scheduling, LiveKit for calls (best of both!)

### Dependencies

```bash
# Google Calendar
go get golang.org/x/oauth2
go get golang.org/x/oauth2/google
go get google.golang.org/api/calendar/v3

# LiveKit
go get github.com/livekit/protocol/livekit
go get github.com/livekit/server-sdk-go
```

---

## Python Agent Integration

### Python Agent Code Example

```python
# Simple appointment agent
import requests

class AppointmentAgentAPI:
    def __init__(self, base_url: str, api_key: str):
        self.base_url = base_url
        self.headers = {
            "Authorization": f"Bearer {api_key}",
            "Content-Type": "application/json"
        }

    def start_conversation(self, phone: str, channel: str, tenant_id: str):
        resp = requests.post(
            f"{self.base_url}/api/agent/conversations",
            json={
                "guest_phone": phone,
                "channel": channel,
                "tenant_id": tenant_id
            },
            headers=self.headers
        )
        return resp.json()["data"]["conversation_id"]

    def save_message(self, conv_id: str, sender_type: str, text: str):
        requests.post(
            f"{self.base_url}/api/agent/conversations/{conv_id}/messages",
            json={
                "sender_type": sender_type,
                "message_text": text
            },
            headers=self.headers
        )

    def get_doctors(self, tenant_id: str):
        resp = requests.get(
            f"{self.base_url}/api/agent/doctors",
            params={"tenant_id": tenant_id},
            headers=self.headers
        )
        return resp.json()["data"]

    def book_appointment(self, conv_id, phone, name, email,
                        doctor_id, scheduled_at, reason, tenant_id):
        resp = requests.post(
            f"{self.base_url}/api/agent/appointments",
            json={
                "conversation_id": conv_id,
                "guest_phone": phone,
                "guest_name": name,
                "guest_email": email,
                "doctor_id": doctor_id,
                "scheduled_at": scheduled_at,
                "duration": 30,
                "reason": reason,
                "tenant_id": tenant_id
            },
            headers=self.headers
        )
        return resp.json()["data"]

    def get_appointments(self, phone: str):
        resp = requests.get(
            f"{self.base_url}/api/agent/appointments/phone/{phone}",
            headers=self.headers
        )
        return resp.json()["data"]

# Usage in agent
api = AppointmentAgentAPI("http://localhost:8080", "your-api-key")

# When WhatsApp message received
conv_id = api.start_conversation("+1234567890", "whatsapp", "tenant-id")
api.save_message(conv_id, "guest", "I need an appointment")
api.save_message(conv_id, "agent", "What's your name?")

# ... conversation continues ...

# Book appointment
appointment = api.book_appointment(
    conv_id=conv_id,
    phone="+1234567890",
    name="Alice Johnson",
    email="alice@example.com",
    doctor_id="doctor-uuid",
    scheduled_at="2025-10-08T14:00:00Z",
    reason="Annual checkup",
    tenant_id="tenant-id"
)

# Send confirmation via WhatsApp
send_whatsapp("+1234567890", appointment["confirmation_message"])
```

---

## Go Backend Implementation

### Repositories Needed

```go
type ConversationRepository interface {
    Create(ctx context.Context, conv *Conversation) error
    GetByID(ctx context.Context, id string) (*Conversation, error)
    GetActiveByPhone(ctx context.Context, phone, tenantID string) (*Conversation, error)
    SaveMessage(ctx context.Context, msg *ConversationMessage) error
    GetMessages(ctx context.Context, conversationID string) ([]*ConversationMessage, error)
    Complete(ctx context.Context, id string, appointmentID *string) error
}

type DoctorRepository interface {
    Create(ctx context.Context, doctor *Doctor) error
    GetByID(ctx context.Context, id string) (*DoctorWithUser, error)
    GetByUserID(ctx context.Context, userID string) (*Doctor, error)
    List(ctx context.Context, tenantID string, acceptingOnly bool) ([]*DoctorWithUser, error)
    Update(ctx context.Context, doctor *Doctor) error
}

type AppointmentRepository interface {
    Create(ctx context.Context, appt *Appointment) error
    GetByID(ctx context.Context, id string) (*Appointment, error)
    ListByPhone(ctx context.Context, phone string) ([]*Appointment, error)
    ListByDoctor(ctx context.Context, doctorID string, startDate, endDate time.Time) ([]*Appointment, error)
    ListByTenant(ctx context.Context, tenantID string, startDate, endDate time.Time) ([]*Appointment, error)
    Update(ctx context.Context, appt *Appointment) error
    Cancel(ctx context.Context, id, cancelledBy, reason string) error
}
```

### Services Needed

```go
type ConversationService interface {
    StartConversation(ctx, phone, channel, tenantID) (*Conversation, error)
    SaveMessage(ctx, conversationID, senderType, text) error
    GetMessages(ctx, conversationID) ([]*ConversationMessage, error)
    CompleteConversation(ctx, conversationID, appointmentID) error
}

type DoctorService interface {
    CreateDoctor(ctx, userID, tenantID, specialization, consultationFee) (*Doctor, error)
    GetDoctor(ctx, doctorID) (*DoctorWithUser, error)
    ListDoctors(ctx, tenantID, acceptingOnly) ([]*DoctorWithUser, error)
}

type AppointmentService interface {
    BookAppointment(ctx, req *BookAppointmentRequest) (*Appointment, error)
    GetAppointment(ctx, appointmentID) (*Appointment, error)
    ListByPhone(ctx, phone) ([]*Appointment, error)
    ListToday(ctx, tenantID) ([]*Appointment, error)
    CancelAppointment(ctx, appointmentID, cancelledBy, reason) error
    ConfirmAppointment(ctx, appointmentID) error
    CompleteAppointment(ctx, appointmentID) error
    MarkNoShow(ctx, appointmentID) error
}
```

---

## LiveKit Voice Agent Details

### Python LiveKit Agent Architecture

Your Python agent uses **LiveKit Agents framework** for real-time voice conversations:

```python
# agents/voice_appointment_agent.py
from livekit import agents, rtc
from livekit.agents import JobContext, WorkerOptions, cli, llm
from livekit.plugins import google, openai  # STT/TTS providers
import asyncio

class VoiceAppointmentAgent:
    def __init__(self, ctx: JobContext, huduma_api):
        self.ctx = ctx
        self.api = huduma_api
        self.conversation_id = None
        self.state = {"step": "greeting"}

    async def start(self):
        # Extract caller phone from room metadata
        caller_phone = self.ctx.room.metadata.get("caller_phone")
        tenant_id = self.ctx.room.metadata.get("tenant_id")

        # Create conversation in Go backend
        conv = self.api.create_conversation(
            guest_phone=caller_phone,
            channel="voice",
            tenant_id=tenant_id
        )
        self.conversation_id = conv["conversation_id"]

        # Start conversation
        await self.speak_and_save("Hello! I'm the clinic's AI assistant. May I have your name?")

    async def on_speech_final(self, text: str):
        """Called when user finishes speaking"""
        # Save what patient said
        self.api.save_message(self.conversation_id, "guest", text)

        # Process based on conversation state
        if self.state["step"] == "greeting":
            self.state["name"] = text
            response = f"Thank you {text}. Which doctor would you like to see?"

            # Get doctors from Go API
            doctors = self.api.get_doctors(self.state["tenant_id"])
            for i, doc in enumerate(doctors, 1):
                response += f"\n{i}. Dr. {doc['first_name']} {doc['last_name']}"

            self.state["step"] = "select_doctor"
            self.state["doctors"] = doctors
            await self.speak_and_save(response)

        elif self.state["step"] == "select_doctor":
            # Parse doctor selection
            doctor = self.parse_doctor_selection(text, self.state["doctors"])
            self.state["doctor_id"] = doctor["id"]
            response = f"Great choice! When would you like to see Dr. {doctor['last_name']}?"
            self.state["step"] = "select_time"
            await self.speak_and_save(response)

        elif self.state["step"] == "select_time":
            # Parse date/time from natural language
            scheduled_at = self.parse_datetime(text)
            self.state["scheduled_at"] = scheduled_at
            response = "What's the reason for your visit?"
            self.state["step"] = "get_reason"
            await self.speak_and_save(response)

        elif self.state["step"] == "get_reason":
            # Book the appointment!
            appointment = self.api.book_appointment(
                conversation_id=self.conversation_id,
                guest_phone=self.state["phone"],
                guest_name=self.state["name"],
                doctor_id=self.state["doctor_id"],
                scheduled_at=self.state["scheduled_at"],
                reason=text,
                tenant_id=self.state["tenant_id"]
            )

            # Confirm booking
            response = f"Perfect! Your appointment is confirmed for {self.format_date(appointment['scheduled_at'])} "
            response += f"with Dr. {appointment['doctor_name']}. "
            response += f"You'll receive a text message with the video call link. "
            response += f"Is there anything else I can help you with?"

            self.state["step"] = "completed"
            await self.speak_and_save(response)

    async def speak_and_save(self, text: str):
        """Speak using TTS and save to database"""
        # Save agent message to Go backend
        self.api.save_message(self.conversation_id, "agent", text)

        # Speak using Text-to-Speech
        await self.ctx.assistant.say(text)

# LiveKit Agents entrypoint
@agents.job_entrypoint
async def appointment_agent_worker(ctx: JobContext):
    # Connect to room
    await ctx.connect()

    # Get phone number from room metadata (set by Go backend)
    caller_phone = ctx.room.metadata.get("caller_phone")

    # Initialize Go API client
    huduma_api = HudumaAPI("http://localhost:8080", "api-key-here")

    # Create and start voice agent
    agent = VoiceAppointmentAgent(ctx, huduma_api)
    await agent.start()

    # Keep agent alive and listening
    # LiveKit framework handles:
    # - Speech-to-Text (converts patient's voice to text)
    # - Text-to-Speech (converts agent's text responses to voice)
    # - Real-time audio streaming

# Run the agent worker
if __name__ == "__main__":
    cli.run_app(WorkerOptions(
        entrypoint_fnc=appointment_agent_worker,
    ))
```

### How LiveKit Agents Framework Works

**LiveKit Agents provides:**

1. **Speech-to-Text (STT)**

   - Listens to patient's voice in real-time
   - Converts speech → text
   - Calls your `on_speech_final()` callback

2. **Text-to-Speech (TTS)**

   - Takes your text response
   - Converts to natural voice
   - Plays in LiveKit room

3. **Real-time Processing**

   - Low latency (<1 second)
   - Natural conversation flow
   - Handles interruptions

4. **Providers Supported:**
   - Google STT/TTS
   - OpenAI Whisper + TTS
   - Deepgram
   - ElevenLabs

### Twilio SIP Trunk Configuration

**Two Options for Routing Calls:**

#### Option 1: Static TwiML (Simpler)

Configure in Twilio Dashboard (Phone Number Settings):

```xml
<?xml version="1.0" encoding="UTF-8"?>
<Response>
  <Dial>
    <Sip>sip:clinic@your-livekit-domain.livekit.cloud</Sip>
  </Dial>
</Response>
```

**Flow:**

```
Twilio → SIP → LiveKit → Webhook to Go → Python Agent joins
```

#### Option 2: Dynamic TwiML via Go Webhook (More Flexible)

**Twilio Voice Webhook Handler (Go Backend):**

```go
// POST /webhooks/twilio/voice
func (h *WebhookHandler) HandleTwilioVoice(w http.ResponseWriter, r *http.Request) {
    from := r.FormValue("From")       // "+1234567890"
    callSid := r.FormValue("CallSid") // "CAxxxx"
    to := r.FormValue("To")           // "+1555CLINIC"

    // Determine tenant from called number
    tenantID := h.getTenantFromPhoneNumber(to)

    // Build SIP URI to forward to LiveKit
    // LiveKit will create room and send webhook back to us
    sipURI := fmt.Sprintf("sip:%s@your-livekit-domain.livekit.cloud?callSid=%s&from=%s&tenant=%s",
        callSid, callSid, url.QueryEscape(from), tenantID)

    // Return TwiML to forward call via SIP to LiveKit
    twiml := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
    <Response>
        <Dial>
            <Sip>%s</Sip>
        </Dial>
    </Response>`, sipURI)

    w.Header().Set("Content-Type", "text/xml")
    w.Write([]byte(twiml))
}

// POST /webhooks/livekit/sip-call
// Called BY LiveKit when SIP call arrives
func (h *WebhookHandler) HandleLiveKitSIPCall(w http.ResponseWriter, r *http.Request) {
    var event LiveKitSIPEvent
    json.NewDecoder(r.Body).Decode(&event)

    // event.RoomName = "sip-call-CAxxxx"
    // event.CallerNumber = "+1234567890"
    // event.TrunkID = "your-trunk-id"

    // 1. Create conversation in database
    conversation, _ := h.conversationService.CreateConversation(
        context.Background(),
        event.CallerNumber,
        "voice",
        event.TenantID,
    )

    // 2. Notify Python voice agent to join room
    go h.notifyVoiceAgent(VoiceCallEvent{
        RoomName: event.RoomName,
        CallerPhone: event.CallerNumber,
        ConversationID: conversation.ID,
        TenantID: event.TenantID,
    })

    w.WriteHeader(200)
}
```

**What happens:**

1. Patient calls Twilio number
2. Twilio webhooks to Go: `POST /webhooks/twilio/voice`
3. Go returns TwiML with LiveKit SIP URI
4. Twilio forwards call to LiveKit via SIP trunk
5. LiveKit receives SIP call, creates room
6. LiveKit webhooks to Go: `POST /webhooks/livekit/sip-call`
7. Go creates conversation in DB
8. Go tells Python agent to join room
9. Python agent joins LiveKit room
10. Agent starts speaking and listening
11. Full conversation happens in LiveKit
12. Agent saves every message to Go backend API

**Why Option 2?**

- Can route different numbers to different agents
- Can add metadata to SIP URI (tenant ID, call context)
- Can log Twilio webhook before forwarding
- More control over call routing

### Key Point: Same Agent, Multiple Channels

Your Python agent can handle **WhatsApp (text + voice), Phone Calls (voice), and Mobile App (text/voice)**:

**Important Update:** WhatsApp now supports voice calls via Twilio WhatsApp Business Calling! Patients can call your business directly in WhatsApp (requires Meta Business verification).

```python
# ONE Python agent with TWO interfaces

class AppointmentAgent:
    def __init__(self, huduma_api):
        self.api = huduma_api

    # WhatsApp interface (text)
    async def handle_whatsapp_message(self, phone: str, text: str):
        conv_id = self.api.get_or_create_conversation(phone, "whatsapp")
        self.api.save_message(conv_id, "guest", text)

        # Same booking logic
        response = self.process_booking_step(text, conv_id)

        self.api.save_message(conv_id, "agent", response)
        send_whatsapp(phone, response)

    # Voice interface (LiveKit)
    async def handle_voice_speech(self, phone: str, spoken_text: str, ctx):
        conv_id = self.api.get_or_create_conversation(phone, "voice")
        self.api.save_message(conv_id, "guest", spoken_text)

        # SAME booking logic
        response = self.process_booking_step(spoken_text, conv_id)

        self.api.save_message(conv_id, "agent", response)
        await ctx.assistant.say(response)  # Speak it out

    def process_booking_step(self, user_input: str, conv_id: str):
        # Common logic for both channels
        # Returns text response
        pass
```

**Benefit:** Single booking logic, works for both text and voice!

---

## Implementation Steps

### Step 1: Database Migrations

Create 4 migration files:

1. `000008_create_conversations_table.up.sql`
2. `000009_create_conversation_messages_table.up.sql`
3. `000010_create_doctors_table.up.sql`
4. `000011_create_appointments_table.up.sql`

### Step 2: SQL Queries

Create SQLC query files in `internal/repository/sqlc/queries/`:

1. `conversations.sql` - CRUD for conversations
2. `conversation_messages.sql` - CRUD for messages
3. `doctors.sql` - CRUD for doctors
4. `appointments.sql` - CRUD for appointments

### Step 3: Domain Models

Create in `internal/domain/`:

1. `conversation.go`
2. `doctor.go`
3. `appointment.go`

### Step 4: Repositories

Create in `internal/repository/`:

1. `conversation_repository.go` + `conversation_repository_impl.go`
2. `doctor_repository.go` + `doctor_repository_impl.go`
3. Update existing appointment repo

### Step 5: Services

Create in `internal/service/`:

1. `conversation_service.go`
2. `doctor_service.go`
3. `appointment_service.go` (simplified)

### Step 6: Handlers

Create in `internal/handler/`:

1. `agent_handler.go` - For AI agent endpoints
2. `doctor_handler.go` - For receptionist
3. `appointment_handler.go` - For receptionist

### Step 7: Router

Update `internal/router/router.go`:

- Add agent routes (API key auth)
- Add receptionist routes (JWT auth)

### Step 8: Main

Update `cmd/server/main.go`:

- Wire up new services
- Wire up new handlers

---

## Testing

### Create Test Doctor

```sql
-- Add to scripts/create_test_data.sql

-- First create a user for the doctor
INSERT INTO users (id, email, first_name, last_name, password, tenant_id)
VALUES (
    gen_random_uuid(),
    'doctor.smith@clinic.com',
    'Jane',
    'Smith',
    '$2a$10$...',  -- hashed password
    (SELECT id FROM tenants WHERE slug = 'acme')
);

-- Then create doctor profile
INSERT INTO doctors (user_id, tenant_id, specialization, consultation_fee, is_accepting_appointments)
VALUES (
    (SELECT id FROM users WHERE email = 'doctor.smith@clinic.com'),
    (SELECT id FROM tenants WHERE slug = 'acme'),
    'General Practitioner',
    100.00,
    true
);
```

### Makefile Command

```makefile
create-test-doctor:
	docker exec -i $(CONTAINER_NAME) psql -U $(DB_USER) -d $(DB_NAME) < scripts/create_test_data.sql
```

### Test with Postman

1. Create API key for agent
2. Test conversation endpoints
3. Test booking endpoint
4. Verify data in database

---

## File Structure

```
huduma-sasa/
├── internal/
│   ├── domain/
│   │   ├── conversation.go       # NEW
│   │   ├── doctor.go             # NEW
│   │   └── appointment.go        # NEW (simplified)
│   ├── repository/
│   │   ├── conversation_repository.go      # NEW
│   │   ├── conversation_repository_impl.go # NEW
│   │   ├── doctor_repository.go            # NEW
│   │   ├── doctor_repository_impl.go       # NEW
│   │   └── sqlc/
│   │       ├── queries/
│   │       │   ├── conversations.sql       # NEW
│   │       │   ├── conversation_messages.sql # NEW
│   │       │   ├── doctors.sql             # NEW
│   │       │   └── appointments.sql        # NEW
│   │       └── migrations/
│   │           ├── 000008_create_conversations_table.up.sql
│   │           ├── 000009_create_conversation_messages_table.up.sql
│   │           ├── 000010_create_doctors_table.up.sql
│   │           └── 000011_create_appointments_table.up.sql
│   ├── service/
│   │   ├── conversation_service.go    # NEW
│   │   ├── doctor_service.go          # NEW
│   │   └── appointment_service.go     # NEW
│   └── handler/
│       ├── agent_handler.go           # NEW (for AI agent)
│       ├── doctor_handler.go          # NEW (for receptionist)
│       └── appointment_handler.go     # NEW (for receptionist)
├── scripts/
│   └── create_test_data.sql           # NEW (test doctor + tenant)
└── docs/
    └── appointment-booking-design.md  # This file
```

---

## Summary

### What You Get

**For Python AI Agent:**

- API to save conversations
- API to list doctors
- API to book appointments
- All with API key authentication

**For Receptionist:**

- Web interface to book appointments
- View today's/upcoming appointments
- Search by phone/name
- Cancel/confirm appointments

**Database:**

- All conversations recorded
- All messages saved
- Appointments tracked
- Google Calendar events linked
- LiveKit rooms created

**Integrations:**

- ✅ Google Calendar (auto-sync appointments)
- ✅ LiveKit (video consultation rooms)
- ✅ Twilio (WhatsApp/Voice webhooks)

### What You DON'T Get (Yet)

- ❌ Triage/Support agents (just appointment agent for now)
- ❌ Human handoff
- ❌ AI transcription/recording
- ❌ Complex availability management

**We can add these later!**

---

## Ready to Implement?

I'll build this step by step:

1. Database migrations (4 tables)
2. Domain models
3. Repositories
4. Services
5. Handlers
6. Routes
7. Tests

**Estimated time: 1 day of implementation**

Say "yes" and I'll start! 🚀
