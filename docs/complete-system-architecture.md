# Complete System Architecture - All Components

## Overview

This document shows how **all components** work together: Go backend, Python agents, Twilio, LiveKit, Google Calendar, and what each user role sees.

---

## System Architecture Diagram

```
┌────────────────────────────────────────────────────────────────────┐
│                      Patient Channels                               │
│  📱 WhatsApp  📞 Phone Call  💻 Web  📲 Mobile App                 │
│  (Text+Voice) (Voice)                                               │
└────────────────────────────────────────────────────────────────────┘
      │                   │              │              │
      │ Text + Voice      │ Voice        │              │
      ↓                   ↓              ↓              ↓
┌──────────┐       ┌──────────┐    ┌──────┐    ┌────────────────┐
│  Twilio  │       │  Twilio  │    │ Web  │    │  Mobile App    │
│ WhatsApp │       │  Voice   │    │ App  │    │ (React Native) │
│ Business │       │ (Phone)  │    │      │    │                │
└──────────┘       └──────────┘    └──────┘    └────────────────┘
      │                   │              │              │
      │ Webhook           │ SIP Trunk    │ REST API     │ REST API
      │                   │              │              │ WebSocket
      ↓                   ↓              ↓              ↓
┌──────────────┐    ┌──────────────────────────────────────────┐
│ Go Backend   │    │         LiveKit Cloud/Server             │
│ Port 8080    │    │  ─────────────────────────────────────  │
│              │    │  • SIP Service (receives Twilio calls)  │
│ /webhooks/   │    │  • Room Management                       │
│  twilio/     │    │  • Recording (Egress)                    │
│  whatsapp ◄──┤    │  • Webhooks to Go backend                │
│              │    └──────────────────────────────────────────┘
│ /webhooks/   │              │              │
│  livekit ◄───┼──────────────┘              │
│              │                              │
│ /api/mobile/ │                              │
│  chat  ◄─────┼──────────────────────────────┘
│  call/start  │
└──────────────┘
      │
      │ HTTP to Python
      ↓
┌────────────────┐
│ Python Agents  │───────────────┐
│  Port 5000     │               │ Joins LiveKit rooms
│                │               │
│ WhatsApp Bot   │               ↓
│ (text chat)    │         ┌──────────────┐
│                │         │   LiveKit    │
│ Voice Agent────┼────────►│    Rooms     │
│ (joins rooms)  │         │              │
│                │         │ • Phone calls│
│ Transcriber    │         │ • Mobile voice│
└────────────────┘         │ • Video calls│
      │                    └──────────────┘
      │ Calls Go API             │
      │                          │ Uploads to S3
      ↓                          ↓
┌────────────────┐         ┌────────────────┐
│  PostgreSQL    │         │  S3 Storage    │
│                │         │  (Recordings)  │
│  Conversations │         │                │
│  Messages      │         │  MP4 files     │
│  Appointments  │◄────────│  Audio files   │
│  Recordings────┼────────►│                │
└────────────────┘         └────────────────┘
      │
      │ OAuth tokens
      ↓
┌────────────────┐
│ Google         │
│ Calendar API   │
│                │
│ Creates events │
│ with LiveKit   │
│ room links     │
└────────────────┘
```

### Key Architectural Points:

1. **WhatsApp = TEXT + VOICE** (now supports voice calls!)

   - Text: Twilio webhook → Go backend → Python text bot
   - Voice: Twilio WhatsApp Business Calling → SIP → LiveKit → Python voice agent
   - Requires Meta Business verification (1,000+ message limit)

2. **Phone Calls = Twilio → SIP → LiveKit**

   - Patient calls Twilio number directly
   - Twilio forwards via SIP trunk to LiveKit
   - LiveKit creates room, sends webhook to Go
   - Python voice agent joins room

3. **Mobile App Voice/Video = Direct to LiveKit**

   - No Twilio involved
   - Go backend creates room, returns token
   - App joins LiveKit room directly

4. **All conversations saved to PostgreSQL**
5. **All recordings stored in S3**

### WhatsApp Voice Calling Setup

**Prerequisites:**

1. **Meta/Facebook Accounts:**

   - Regular Facebook account
   - Facebook Developer account
   - Meta Business account (MUST be verified)
   - WhatsApp Business Manager account

2. **Verification Required:**

   - Complete business verification at business.facebook.com
   - Upload business documents (ID, business registration)
   - Wait for approval (can take 1-3 days)
   - Once approved, messaging limit increases to 1,000+
   - Call button appears in WhatsApp for users

3. **Twilio WhatsApp Sender:**
   - Create WhatsApp sender in Twilio
   - Link to verified Meta Business account
   - Configure TwiML bin with SIP forwarding

**Architecture:**

```
Patient opens WhatsApp chat with your business
    ↓
Call button visible (if Meta verified)
    ↓
Patient taps call button
    ↓
Twilio WhatsApp Business Calling receives call
    ↓
TwiML bin forwards via SIP to LiveKit
    ↓
LiveKit creates room + webhooks Go backend
    ↓
Python AI agent joins room
    ↓
Voice conversation (same as phone calls)
    ↓
Recording + Transcript saved
```

**Cost:** ~$0.005 per minute (half cent) - cheaper than regular phone calls!

---

## LiveKit SIP Trunk Setup (Critical for Phone Calls)

### What is SIP Trunking?

**SIP (Session Initiation Protocol)** = Standard protocol for phone calls over internet

**How it works for this system:**

```
Patient calls → Twilio Phone System → SIP Trunk → LiveKit Server → Python AI Agent
```

### Twilio Configuration

**In Twilio Console:**

1. Buy a phone number (e.g., +1-555-CLINIC)
2. Configure phone number settings:

**Option A: Static TwiML (Simpler)**

```xml
<?xml version="1.0" encoding="UTF-8"?>
<Response>
  <Dial>
    <Sip>sip:clinic@your-livekit-domain.livekit.cloud</Sip>
  </Dial>
</Response>
```

**Option B: Dynamic TwiML via Webhook (More Control)**

- Set webhook URL: `https://your-backend.com/webhooks/twilio/voice`
- Your Go backend returns TwiML that forwards to LiveKit SIP
- Allows custom routing based on caller, time, etc.

### LiveKit SIP Trunk Configuration

**In LiveKit Cloud Dashboard:**

1. Create SIP Trunk

   - Name: `twilio-clinic-calls`
   - Inbound: Allow calls from Twilio IPs
   - Outbound: Optional (for calling patients back)

2. Configure Webhook:

   - URL: `https://your-backend.com/webhooks/livekit/sip-call`
   - Events: `sip_trunk_call_started`, `sip_trunk_call_ended`

3. Get SIP Domain:
   - Example: `your-tenant.livekit.cloud`
   - Use in Twilio TwiML: `sip:clinic@your-tenant.livekit.cloud`

### Complete Phone Call Flow (Step-by-Step)

```
1. Patient dials: +1-555-CLINIC
         ↓
2. Twilio receives call on their phone network
         ↓
3. Twilio executes TwiML (either static or from your webhook)
   TwiML says: "Forward this call via SIP to LiveKit"
         ↓
4. Twilio's SIP gateway connects to LiveKit's SIP gateway
   Protocol: SIP over internet
         ↓
5. LiveKit SIP service receives the call:
   - Creates LiveKit room: "sip-call-{unique-id}"
   - Bridges phone audio into the room
   - Sends webhook to your Go backend:
     POST /webhooks/livekit/sip-call
     {
       "event": "sip_trunk_call_started",
       "room_name": "sip-call-123",
       "caller_number": "+1234567890",
       "trunk_id": "your-trunk-id"
     }
         ↓
6. Your Go Backend:
   - Receives webhook
   - Creates conversation in database
   - Tells Python agent to join room
         ↓
7. Python Voice Agent:
   - Joins LiveKit room
   - Uses LiveKit Agents SDK
   - Speech-to-Text: Hears patient speaking
   - Text-to-Speech: Talks back to patient
   - Saves all conversation to Go API
         ↓
8. Patient hears AI agent and has conversation
         ↓
9. Call ends:
   - Patient hangs up OR Agent ends call
   - LiveKit sends "call_ended" webhook
   - Recording saved to S3
   - Transcript generated
```

### Why This Approach?

✅ **No phone hardware needed** - Everything is cloud-based
✅ **Scalable** - Handle 1000s of simultaneous calls
✅ **Recordable** - LiveKit records everything automatically
✅ **AI-ready** - Python agent joins like any other participant
✅ **Low latency** - SIP is optimized for real-time audio
✅ **Cost-effective** - Pay per minute, no infrastructure

---

## LiveKit SIP Outbound Calling (Doctor Calls Patient)

### Use Case

**Scenario:** Doctor wants to call patient on their phone from the web browser

```
Doctor (Web Browser) ←→ LiveKit Room ←→ SIP ←→ Twilio ←→ Patient's Phone
```

### How It Works

**1. Doctor Dashboard Setup:**

```javascript
// Frontend (Doctor's browser)
const callPatient = async (appointmentId, patientPhone) => {
  // Call Go backend to initiate outbound call
  const response = await fetch(
    `/api/appointments/${appointmentId}/call-patient`,
    {
      method: "POST",
      headers: { Authorization: `Bearer ${doctorToken}` },
      body: JSON.stringify({ patient_phone: patientPhone }),
    }
  );

  const { room_token, room_name } = await response.json();

  // Join LiveKit room
  const room = new LiveKitRoom(room_token);
  await room.connect();

  // Enable doctor's camera and microphone
  await room.localParticipant.enableCameraAndMicrophone();

  // Show UI: "Calling patient..."
  showCallingUI();

  // Listen for patient joining
  room.on("participantConnected", (participant) => {
    if (participant.identity.includes("sip")) {
      // Patient answered!
      showConnectedUI();
    }
  });
};
```

**2. Go Backend Endpoint:**

```go
// POST /api/appointments/{id}/call-patient
func (h *AppointmentHandler) CallPatient(w http.ResponseWriter, r *http.Request) {
    appointmentID := chi.URLParam(r, "id")

    // 1. Get appointment details
    appointment, _ := h.appointmentService.GetByID(ctx, appointmentID)

    // 2. Create LiveKit room for this consultation
    roomName := fmt.Sprintf("consult-%s", appointmentID)
    room, _ := h.liveKitService.CreateRoom(roomName, map[string]string{
        "appointment_id": appointmentID,
        "type": "consultation",
    })

    // 3. Generate token for doctor (browser)
    doctorToken, _ := h.liveKitService.GenerateToken(roomName, map[string]string{
        "identity": fmt.Sprintf("doctor-%s", doctorID),
        "name": "Dr. Smith",
    })

    // 4. Initiate SIP outbound call to patient
    sipCall, _ := h.liveKitService.CreateSIPOutboundCall(&livekit.CreateSIPOutboundCallRequest{
        TrunkId:     "your-twilio-trunk-id",
        PhoneNumber: appointment.PatientPhone,  // "+1234567890"
        RoomName:    roomName,
        Identity:    "patient-sip",
    })

    // 5. Update appointment status
    h.appointmentService.UpdateStatus(ctx, appointmentID, "in_progress")

    // 6. Return token to doctor
    json.NewEncoder(w).Encode(map[string]string{
        "room_token": doctorToken,
        "room_name":  roomName,
        "sip_call_id": sipCall.CallId,
    })
}
```

**3. LiveKit SIP Outbound API Call:**

```go
// In LiveKit service
func (s *LiveKitService) CreateSIPOutboundCall(req *CreateSIPOutboundCallRequest) (*SIPCall, error) {
    // Call LiveKit API
    url := "https://api.livekit.io/v1/sip/create_trunk_call"

    payload := map[string]interface{}{
        "trunk_id":     req.TrunkId,
        "phone_number": req.PhoneNumber,
        "room_name":    req.RoomName,
        "participant_identity": req.Identity,
        "metadata": map[string]string{
            "type": "doctor_initiated",
        },
    }

    // Make HTTP request to LiveKit API
    resp, err := s.httpClient.Post(url, payload)

    return &SIPCall{
        CallId:   resp.CallId,
        RoomName: req.RoomName,
    }, nil
}
```

**4. What Happens:**

```
1. Doctor clicks "Call Patient" button in browser
         ↓
2. Go backend:
   - Creates LiveKit room
   - Generates doctor token
   - Calls LiveKit API to dial patient's phone
         ↓
3. LiveKit:
   - Connects to Twilio via SIP trunk
   - Twilio dials patient's phone number
         ↓
4. Patient's phone rings
   - Caller ID: Shows clinic number
         ↓
5. Patient answers:
   - Patient is bridged into LiveKit room (SIP participant)
   - Doctor sees "Patient connected" in browser
         ↓
6. Consultation:
   - Doctor: Video + Audio (browser)
   - Patient: Audio only (phone)
   - Both in same LiveKit room
   - Conversation recorded
         ↓
7. Call ends:
   - Recording saved
   - Transcript generated
   - Appointment marked complete
```

### SIP Outbound Configuration

**LiveKit Cloud Dashboard:**

```yaml
SIP Trunk: twilio-outbound
  Type: Outbound
  Provider: Twilio
  SIP URI: sip.twilio.com
  Credentials:
    - Username: your-twilio-account-sid
    - Password: your-twilio-auth-token
  Caller ID: +1-555-CLINIC (your Twilio number)
```

**Twilio Configuration:**

- Enable SIP for your account
- Whitelist LiveKit's IP addresses
- Configure Elastic SIP Trunking (if needed)

### Benefits

✅ **Doctor Control** - Doctor initiates call when ready
✅ **No App Required** - Patient just answers phone
✅ **Visual Interface** - Doctor sees patient data, notes, history in browser
✅ **Recorded** - All calls automatically recorded
✅ **Transcribed** - Automatic transcription for medical records
✅ **HIPAA-ready** - LiveKit supports encryption and compliance
✅ **Fallback Option** - If patient can't use video/app

---

## Complete SIP Calling Overview

### Two Types of Phone Calls:

**1. Inbound: Patient Calls Clinic (AI Agent Answers)**

```
Patient dials clinic → Twilio → SIP → LiveKit → Python AI Agent
```

**Use Cases:**

- Book appointment (voice)
- Ask questions
- Get information
- Check appointment status

**2. Outbound: Doctor Calls Patient (From Browser)**

```
Doctor (browser) → Go Backend → LiveKit API → SIP → Twilio → Patient's Phone
```

**Use Cases:**

- Scheduled consultation
- Follow-up call
- Emergency contact
- Results discussion

### Side-by-Side Comparison:

| Aspect           | Inbound (Patient → AI)           | Outbound (Doctor → Patient)        |
| ---------------- | -------------------------------- | ---------------------------------- |
| **Initiator**    | Patient                          | Doctor                             |
| **Twilio Flow**  | Receives call → Forwards via SIP | Receives SIP → Dials patient       |
| **LiveKit Room** | Created by LiveKit SIP service   | Created by Go backend              |
| **Who Joins**    | Python AI agent                  | Doctor (browser) + Patient (phone) |
| **Purpose**      | Appointment booking              | Medical consultation               |
| **Recording**    | Yes (audio only)                 | Yes (audio + doctor's video)       |
| **Transcript**   | Yes                              | Yes                                |
| **Go Webhook**   | `/webhooks/livekit/sip-call`     | Called via API                     |

### Complete Architecture Diagram:

```
┌─────────────────────────────────────────────────────────────┐
│                    PHONE CALL SCENARIOS                      │
└─────────────────────────────────────────────────────────────┘

INBOUND: Patient Books Appointment
──────────────────────────────────────────────
Patient calls +1-555-CLINIC
       ↓
   Twilio Voice
       ↓ (SIP forward)
   LiveKit SIP Service
       ↓ (creates room + webhook)
   Go Backend
       ↓ (notifies agent)
   Python AI Agent joins room
       ↓
   Conversation (booking)
       ↓
   Recording → S3 + Transcript


OUTBOUND: Doctor Calls Patient
──────────────────────────────────────────────
Doctor clicks "Call Patient"
       ↓
   Go Backend API
       ↓ (creates room + initiates SIP call)
   LiveKit API
       ↓ (SIP outbound)
   Twilio
       ↓ (dials patient)
   Patient's Phone RINGS
       ↓ (patient answers)
   Patient ←→ LiveKit Room ←→ Doctor (browser)
       ↓
   Consultation (audio/video)
       ↓
   Recording → S3 + Transcript
```

### Configuration Needed:

**LiveKit SIP Trunk (Bidirectional):**

```yaml
SIP Trunk: twilio-clinic
  Name: Twilio Clinic Calls

  Inbound:
    Enabled: true
    Allow from: Twilio IPs
    Webhook: https://your-backend.com/webhooks/livekit/sip-call

  Outbound:
    Enabled: true
    SIP URI: sip.twilio.com
    Auth:
      Username: {twilio-account-sid}
      Password: {twilio-auth-token}
    Caller ID: +1-555-CLINIC
```

**Twilio Configuration:**

```
Phone Number: +1-555-CLINIC
  Voice Calls:
    A CALL COMES IN: TwiML
    <?xml version="1.0" encoding="UTF-8"?>
    <Response>
      <Dial>
        <Sip>sip:clinic@your-tenant.livekit.cloud</Sip>
      </Dial>
    </Response>

  SIP Settings:
    Enable SIP Calling: ✅
    Whitelist IPs: LiveKit IP addresses
```

### Important Update: WhatsApp Voice Calls ARE NOW POSSIBLE! 🎉

According to [Twilio's WhatsApp Business Calling](https://www.twilio.com/en-us/voice/whatsapp-business-calling), you CAN now handle WhatsApp voice calls!

| Feature             | WhatsApp                                      | Regular Phone Calls         |
| ------------------- | --------------------------------------------- | --------------------------- |
| **Text Messages**   | ✅ Via Twilio API                             | ❌ SMS is separate          |
| **Voice Calls**     | ✅ Via Twilio WhatsApp Business Calling       | ✅ Via SIP trunk            |
| **Video Calls**     | ❌ Not accessible yet                         | ✅ Upgrade to LiveKit video |
| **How AI Accesses** | Text: Webhook → Python / Voice: SIP → LiveKit | SIP → LiveKit → Full audio  |
| **Pricing**         | ~$0.005/min (half cent)                       | Varies by country           |

**Key Points:**

✅ **WhatsApp Voice Calls:** Now supported via Twilio's WhatsApp Business Calling feature
✅ **Same Architecture:** Uses SIP trunk to LiveKit (just like regular phone calls)
❌ **WhatsApp Video Calls:** Still not accessible (end-to-end encrypted)

**Requirements for WhatsApp Voice Calls:**

1. **Meta Business Verification Required**

   - Complete verification at business.facebook.com
   - Messaging limit must be 1,000+ messages
   - Without verification, call button won't appear in WhatsApp

2. **Twilio Setup**

   - WhatsApp sender configured
   - TwiML bin with SIP forwarding to LiveKit
   - Same setup as regular phone calls

3. **Patient Experience**
   - Call button appears in WhatsApp chat (if verified)
   - Calls work just like regular phone calls
   - Goes through SIP → LiveKit → AI Agent

**Three Ways for Voice AI:**

1. **WhatsApp Voice Call** (requires Meta verification)
2. **Regular Phone Call** (call Twilio number directly)
3. **Mobile App Voice** (direct to LiveKit)

---

## Patient Channels Comparison

| Channel        | Technology                     | AI Agent                      | Recording       | Use Case                       |
| -------------- | ------------------------------ | ----------------------------- | --------------- | ------------------------------ |
| WhatsApp       | Twilio WhatsApp Business       | Text bot + Voice bot (Python) | Text + Audio    | Quick booking, no app needed   |
| Phone Call     | Twilio → SIP → LiveKit         | Voice bot (Python in LiveKit) | Audio (MP3)     | Older patients, accessibility  |
| Web Browser    | Direct HTTP                    | Optional chat widget          | No              | Desktop users                  |
| **Mobile App** | **HTTP + WebSocket + LiveKit** | **Text chat + Voice call**    | **Audio/Video** | **Primary patient experience** |

**Important Notes:**

- ✅ **WhatsApp Voice calls NOW POSSIBLE** via Twilio WhatsApp Business Calling
- ✅ WhatsApp TEXT messages via Twilio API
- ❌ WhatsApp Video calls NOT accessible (end-to-end encrypted by Meta)
- ✅ Requires Meta Business verification to enable call button
- ✅ Regular phone calls use Twilio SIP trunk to LiveKit (not direct webhook)

---

## Mobile App Patient Experience

### Mobile App Features

**Home Screen:**

```
┌────────────────────────────────────────┐
│  🏥 Huduma Health                      │
│  👋 Hi, John                           │
├────────────────────────────────────────┤
│                                        │
│  📅 Your Next Appointment              │
│  ┌────────────────────────────────┐   │
│  │  Oct 8, 2025 at 2:00 PM        │   │
│  │  Dr. Jane Smith                 │   │
│  │  Annual Checkup                 │   │
│  │  📹 [Join Video Call]           │   │
│  └────────────────────────────────┘   │
│                                        │
│  🩺 Quick Actions                      │
│  ┌──────────┬──────────┬──────────┐   │
│  │ 📅 Book  │ 💬 Chat  │ 📞 Call  │   │
│  │Appointment│ with AI  │ Clinic   │   │
│  └──────────┴──────────┴──────────┘   │
│                                        │
│  📋 Past Appointments (3)              │
│  ├─ Sep 15 - Dr. Doe ✅               │
│  ├─ Aug 3 - Dr. Smith ✅              │
│  └─ [View All]                         │
│                                        │
│  💊 Prescriptions (2)                  │
│  📄 Medical Records                    │
└────────────────────────────────────────┘
```

### Option 1: In-App Chat with AI Bot

**Patient taps "💬 Chat with AI":**

```
┌────────────────────────────────────────┐
│  ← Chat with AI Assistant              │
├────────────────────────────────────────┤
│                                        │
│              🤖 AI Assistant           │
│  ┌────────────────────────────────┐   │
│  │ Hi! I can help you book an     │   │
│  │ appointment. What's your name? │   │
│  └────────────────────────────────┘   │
│                                        │
│  ┌────────────────────┐                │
│  │ John Smith         │      You       │
│  └────────────────────┘                │
│                                        │
│              🤖 AI Assistant           │
│  ┌────────────────────────────────┐   │
│  │ Thank you John. Which doctor   │   │
│  │ would you like to see?         │   │
│  │                                │   │
│  │ [Dr. Jane Smith - GP]          │   │
│  │ [Dr. John Doe - Cardiology]    │   │
│  └────────────────────────────────┘   │
│                                        │
│  ─────────────────────────────────    │
│  [Type a message...]          [Send]  │
└────────────────────────────────────────┘
```

**Technical Implementation:**

```
Mobile App ↔ WebSocket ↔ Go Backend ↔ Python Chat Bot

1. User types message in app
2. App sends via WebSocket to Go
3. Go forwards to Python Chat Bot
4. Bot responds
5. Go sends back via WebSocket
6. App displays bot message
```

**Go Backend Endpoints:**

```
WebSocket /api/mobile/chat
POST /api/mobile/chat/send
GET  /api/mobile/chat/history/{conversation_id}
```

### Option 2: In-App Voice Call with AI

**Patient taps "📞 Call Clinic":**

```
┌────────────────────────────────────────┐
│  📞 Calling Clinic AI Assistant...     │
├────────────────────────────────────────┤
│                                        │
│         🎙️ Speaking with AI           │
│                                        │
│         [🔴 Recording: 1:23]           │
│                                        │
│  ┌────────────────────────────────┐   │
│  │                                │   │
│  │        🔊 Listening...          │   │
│  │                                │   │
│  │  "Hello! I can help you book   │   │
│  │   an appointment. May I have   │   │
│  │   your name?"                  │   │
│  │                                │   │
│  └────────────────────────────────┘   │
│                                        │
│         [🎤 Tap to Speak]              │
│                                        │
│         [End Call]                     │
│                                        │
│  Live Transcript:                      │
│  ─────────────                         │
│  AI: Hello! I can help you...          │
│  You: My name is John Smith            │
│  AI: Thank you John...                 │
│                                        │
└────────────────────────────────────────┘
```

**Technical Implementation:**

```
Mobile App ↔ LiveKit SDK ↔ LiveKit Room ↔ Python Voice Agent

1. User taps "Call"
2. App calls Go API: POST /api/mobile/call/start
3. Go creates LiveKit room
4. Go returns LiveKit token
5. App joins LiveKit room (audio only)
6. Python Voice Agent auto-joins room
7. Real-time voice conversation
8. All saved to database
```

**Go Backend Endpoints:**

```
POST /api/mobile/call/start     - Create room, return token
POST /api/mobile/call/end       - End call, save metadata
GET  /api/mobile/call/transcript/{id} - Get call transcript
```

### Option 3: In-App Video Call (Scheduled Consultation)

**Appointment Day - Patient Opens App:**

```
┌────────────────────────────────────────┐
│  🏥 Huduma Health                      │
├────────────────────────────────────────┤
│                                        │
│  🔔 Your appointment starts in 5 min  │
│  ┌────────────────────────────────┐   │
│  │  Dr. Jane Smith                 │   │
│  │  Today at 2:00 PM               │   │
│  │  Annual Checkup                 │   │
│  │                                │   │
│  │  📹 [Join Video Call Now]      │   │
│  │  ⏰ Starts in 5 minutes         │   │
│  └────────────────────────────────┘   │
│                                        │
└────────────────────────────────────────┘
```

**Patient Taps "Join Video Call":**

```
┌────────────────────────────────────────┐
│  Video Call with Dr. Jane Smith       │
├────────────────────────────────────────┤
│  ┌────────────────────────────────┐   │
│  │                                │   │
│  │                                │   │
│  │    [Doctor's Video Feed]       │   │
│  │                                │   │
│  │                                │   │
│  └────────────────────────────────┘   │
│                                        │
│  ┌──────┐                              │
│  │ You  │ [Your Camera]                │
│  └──────┘                              │
│                                        │
│  🎙️ 🎥 💬 [End Call]                  │
│                                        │
│  Chat with Doctor:                     │
│  [Type message...]                     │
└────────────────────────────────────────┘
```

**Technical Implementation:**

```
Mobile App ↔ LiveKit SDK ↔ LiveKit Room ↔ Doctor (Web)

1. Patient taps "Join"
2. App calls: POST /api/appointments/{id}/join
3. Go returns LiveKit token
4. App joins room with video
5. Doctor also in room
6. Video consultation
7. LiveKit records automatically
```

---

## Updated Architecture with Mobile App

### Patient Can Choose:

**4 Ways to Book Appointment:**

1. **WhatsApp** (No app needed)

   - Text with AI bot via WhatsApp
   - Best for: Quick booking, international users

2. **Phone Call** (No app needed)

   - Call clinic number
   - Speak with AI voice agent
   - Best for: Older patients, accessibility

3. **Mobile App - Chat** (Requires app install)

   - In-app chat with AI bot
   - Best for: Registered users, frequent patients

4. **Mobile App - Voice Call** (Requires app install)

   - In-app voice call to AI
   - Best for: Quick verbal booking

5. **Mobile App - Book Manually** (Requires app install)
   - Fill form, select doctor, pick time
   - No AI interaction
   - Best for: Users who prefer forms

### Mobile App Patient Journey

**Booking via Mobile App Chat:**

```
1. Open app → Tap "Book Appointment"
         ↓
2. Choose: [💬 Chat with AI] or [📝 Manual Form]
         ↓
3. If "Chat with AI":
   → WebSocket opens
   → Connected to Python Chat Bot
   → Same conversation as WhatsApp
   → But in-app, not WhatsApp
         ↓
4. Chat happens (same as WhatsApp flow)
         ↓
5. Appointment booked
   → Shows confirmation screen
   → Adds to "My Appointments"
   → Push notification enabled
```

**Booking via Mobile App Voice:**

```
1. Open app → Tap "Call AI Assistant"
         ↓
2. App calls Go API:
   POST /api/mobile/call/start
   {
     "user_id": "user-uuid",  // If registered
     "phone": "+1234567890",   // Guest
     "type": "booking"
   }
         ↓
3. Go Backend:
   - Creates LiveKit room
   - Returns room token
         ↓
4. App joins LiveKit room (audio only)
         ↓
5. Python Voice Agent auto-joins
         ↓
6. Voice conversation (same as phone call flow)
         ↓
7. Appointment booked
   → App shows confirmation
   → Adds to calendar
```

**Video Consultation via Mobile App:**

```
Appointment time → Push notification
         ↓
1. Patient opens app
2. Sees "Join Video Call" button
3. Taps button
         ↓
4. App calls: POST /api/appointments/{id}/join
   Returns: LiveKit token
         ↓
5. App initializes LiveKit SDK:
   - Enables camera
   - Enables microphone
   - Joins room
         ↓
6. Doctor already in room (from web)
7. Video consultation
8. Recording happens automatically
```

---

## Database Schema Updates for Mobile App

### Add to conversations table:

```sql
ALTER TABLE conversations ADD COLUMN user_id UUID REFERENCES users(id);
-- For registered mobile app users (not just guests)
```

### Mobile app can have registered users OR guests:

```sql
-- Registered user using app
conversation: {
  user_id: "user-uuid",
  guest_phone: null,
  channel: "mobile_app_chat"
}

-- Guest user using app
conversation: {
  user_id: null,
  guest_phone: "+1234567890",
  channel: "mobile_app_chat"
}
```

---

## API Endpoints for Mobile App

### Authentication

```
POST /api/mobile/auth/register    - Register new user
POST /api/mobile/auth/login       - Login
POST /api/mobile/auth/guest       - Continue as guest (phone number only)
```

### In-App Chat (with AI Bot)

```
WebSocket /api/mobile/chat        - Real-time chat with AI
POST /api/mobile/chat/send        - Send message (REST fallback)
GET  /api/mobile/chat/history     - Get chat history
```

### In-App Voice Call (to AI)

```
POST /api/mobile/call/start       - Start voice call with AI
  → Returns LiveKit room token

POST /api/mobile/call/end         - End voice call
GET  /api/mobile/call/transcript/{id} - Get call transcript
```

### Video Consultation

```
POST /api/appointments/{id}/join  - Join scheduled appointment
  → Returns LiveKit room token for video call

GET  /api/appointments/{id}/recording - Get consultation recording
GET  /api/appointments/{id}/transcript - Get consultation transcript
```

### Appointments

```
GET  /api/mobile/appointments           - My appointments
GET  /api/mobile/appointments/upcoming  - Upcoming only
POST /api/mobile/appointments           - Book appointment (manual form)
DELETE /api/mobile/appointments/{id}    - Cancel appointment
```

### Doctors

```
GET  /api/mobile/doctors                - List all doctors
GET  /api/mobile/doctors/{id}           - Doctor details
GET  /api/mobile/doctors/{id}/availability - Available slots
```

---

## Mobile App Technical Stack

**Frontend (React Native):**

```javascript
// LiveKit SDK for video/voice
import { LiveKitRoom, AudioConference } from "@livekit/react-native";

// WebSocket for chat
import { io } from "socket.io-client";

// Example: Join video consultation
const joinConsultation = async (appointmentId) => {
  // Get LiveKit token from Go API
  const response = await fetch(`/api/appointments/${appointmentId}/join`, {
    headers: { Authorization: `Bearer ${userToken}` },
  });

  const { livekit_token, room_name } = await response.json();

  // Join LiveKit room
  return { token: livekit_token, roomName: room_name };
};

// Example: Chat with AI
const chatWithAI = () => {
  const socket = io("wss://your-backend.com/api/mobile/chat");

  socket.on("agent_message", (message) => {
    // Display AI response
    addMessageToChat("agent", message.text);
  });

  const sendMessage = (text) => {
    socket.emit("user_message", { text });
    addMessageToChat("user", text);
  };
};

// Example: Voice call with AI
const callAI = async () => {
  // Request room from Go backend
  const response = await fetch("/api/mobile/call/start", {
    method: "POST",
    body: JSON.stringify({ type: "booking" }),
  });

  const { livekit_token, room_name } = await response.json();

  // Join LiveKit room (audio only)
  // Python voice agent will auto-join and start speaking
};
```

---

## Updated Complete Flows

### Flow D: Mobile App In-App Chat Booking

```
1. Patient opens mobile app (registered or guest)
         ↓
2. Taps "Chat with AI Assistant"
         ↓
3. Mobile App:
   WebSocket connects to: wss://backend.com/api/mobile/chat
         ↓
4. Go Backend:
   - Accepts WebSocket connection
   - Creates conversation in database
   - Forwards messages to Python Chat Bot
         ↓
5. Patient: "I need an appointment"
   App → WebSocket → Go → Python Bot
         ↓
6. Python Bot: "What's your name?"
   Python → Go → WebSocket → App
   (Also saved to database)
         ↓
7. ... conversation continues via WebSocket ...
         ↓
8. Bot books appointment via Go API
         ↓
9. App receives confirmation:
   → Shows booking confirmation screen
   → Appointment added to "My Appointments"
   → Push notification scheduled
```

### Flow E: Mobile App Voice Call Booking

```
1. Patient taps "Call AI Assistant" in app
         ↓
2. App calls Go API:
   POST /api/mobile/call/start
   { user_id: "uuid" or phone: "+1234" }
         ↓
3. Go Backend:
   - Creates LiveKit room: "mobile-call-{uuid}"
   - Creates conversation in database
   - Generates LiveKit token
   - Returns to app
         ↓
4. App joins LiveKit room (audio only):
   - Initializes microphone
   - Shows "Speaking with AI" UI
         ↓
5. Python Voice Agent auto-joins room
         ↓
6. Agent: "Hello! How can I help you?"
   (Text-to-Speech)
         ↓
7. Patient speaks: "I need an appointment"
   (Speech-to-Text)
   → Saved to database
         ↓
8. ... voice conversation continues ...
   → Every exchange saved to database
         ↓
9. Agent books appointment
10. Agent confirms verbally
11. Patient taps "End Call"
12. App shows booking confirmation
```

### Flow F: Mobile App Video Consultation

```
Appointment Day:
         ↓
1. Push Notification:
   "Your appointment starts in 5 minutes. Tap to join."
         ↓
2. Patient taps notification → Opens app
         ↓
3. App shows: [Join Video Call] button
         ↓
4. Patient taps "Join"
   → App calls: POST /api/appointments/{id}/join
   → Returns: LiveKit token
         ↓
5. App joins LiveKit room with video:
   - Camera preview shown
   - Microphone enabled
   - Waiting for doctor...
         ↓
6. Doctor joins from web browser
         ↓
7. Video consultation starts
   → Recording auto-starts (LiveKit Egress)
         ↓
8. Consultation ends
   → Both leave room
   → Recording saved to S3
   → Webhook → Go backend
   → Transcript generated
         ↓
9. App shows:
   "Consultation completed. View recording in 'Past Appointments'"
```

---

## What Each Dashboard Shows for Mobile App Users

### Doctor Dashboard Updates:

```
Appointment shows:
  👤 John Smith (john@email.com)
  📝 Annual checkup
  💬 Source: Mobile App Chat  ← NEW
  Status: Scheduled
  [View Chat History] [Join Video Call]

or

  👤 Jane Doe (+1234567890)
  📝 Follow-up
  💬 Source: Mobile App Voice Call  ← NEW
  [Listen to Booking Call] [Read Transcript]
```

### Receptionist Dashboard Updates:

```
📊 Today's Overview
├─ Total: 23 appointments
├─ WhatsApp AI: 8
├─ Phone AI: 4
├─ Mobile App Chat: 6  ← NEW
├─ Mobile App Voice: 3  ← NEW
└─ Manual: 2

🤖 AI Agent Activity
├─ WhatsApp: 3 active
├─ Mobile Chat: 2 active  ← NEW
└─ Voice (Phone + Mobile): 1 active
```

### Admin Can See:

```
📈 Booking Channels (Last 30 Days)
├─ WhatsApp: 245 (50%)
├─ Phone Calls: 140 (29%)
├─ Mobile App Chat: 75 (15%)  ← NEW
├─ Mobile App Voice: 22 (5%)  ← NEW
└─ Manual: 5 (1%)
```

---

## Mobile App vs Other Channels

### Why Mobile App?

**Advantages:**

- ✅ Registered users (better patient tracking)
- ✅ Push notifications (appointment reminders)
- ✅ Richer UI (buttons, images, forms)
- ✅ Direct LiveKit integration (better quality)
- ✅ Offline support (view past appointments)
- ✅ One-tap video call join
- ✅ Store medical records locally

**vs WhatsApp:**

- WhatsApp: No app install needed
- Mobile App: Better UX, more features

**vs Phone Call:**

- Phone: No smartphone needed
- Mobile App: Visual feedback, transcript visible

---

## Questions About Mobile App

### 1. **User Types in Mobile App:**

- Should mobile app require registration?
- OR also support guest mode (phone number only)?
- My recommendation: Both

### 2. **Chat Bot:**

- Same Python bot for WhatsApp and Mobile App?
- OR separate bot for mobile (different UX)?
- My recommendation: Same bot, different transport (WebSocket vs Twilio)

### 3. **Voice Call Quality:**

- In-app voice call via LiveKit (better quality)?
- OR also support regular phone call (compatibility)?
- My recommendation: Both options

### 4. **Video Call:**

- Only for scheduled consultations?
- OR can patient request immediate video call?
- My recommendation: Scheduled only (for now)

### 5. **Offline Features:**

- What should work offline?
  - View past appointments? ✅
  - View recordings? ✅
  - Book new appointment? ❌ (needs internet)

### 6. **Push Notifications:**

- When to send?
  - Appointment booked ✅
  - 24 hours before ✅
  - 1 hour before ✅
  - Doctor joined video call ✅
  - Recording ready ✅

### 7. **Authentication:**

- Email/password?
- Phone number + OTP?
- Social login (Google/Apple)?
- My recommendation: Phone + OTP (healthcare standard)

### 8. **Data Sync:**

- Should mobile app sync with WhatsApp conversations?
  - User books via WhatsApp → Sees in mobile app?
  - My recommendation: Yes (same phone number links them)

---

## Summary: All Patient Channels

| Channel              | Agent Type | Connection                      | Recording     | Best For                      |
| -------------------- | ---------- | ------------------------------- | ------------- | ----------------------------- |
| **WhatsApp Text**    | Text bot   | Twilio webhook → Go → Python    | Text only     | No app needed, international  |
| **WhatsApp Voice**   | Voice bot  | Twilio → SIP → LiveKit → Python | Audio (MP3)   | WhatsApp users, lowest cost   |
| **Phone Call**       | Voice bot  | Twilio → SIP → LiveKit → Python | Audio (MP3)   | Older patients, accessibility |
| **Mobile App Chat**  | Text bot   | WebSocket → Go → Python         | Text only     | Registered users, rich UI     |
| **Mobile App Voice** | Voice bot  | Go → LiveKit direct → Python    | Audio (MP3)   | In-app experience, quality    |
| **Mobile App Video** | No bot     | Go → LiveKit direct (w/ Doctor) | Audio + Video | Scheduled consultations       |
| **Web Browser**      | Optional   | HTTP/WebSocket                  | No            | Desktop users                 |

**All channels save to same database!**

**All use same Python agents!**

**Key Differences:**

- ✅ **WhatsApp** = TEXT + VOICE (requires Meta Business verification)
- ✅ **Phone Calls** = Use Twilio SIP trunk to LiveKit (NOT direct webhook)
- ✅ **Mobile App** = Direct LiveKit integration (better quality, lower latency)
- 💰 **WhatsApp Voice** = Cheapest option (~$0.005/min vs regular phone rates)

---

## Ready to Implement?

Now your system supports:

### Patient Booking Channels:

- ✅ **WhatsApp text booking** (AI text bot)
- ✅ **WhatsApp voice booking** (AI voice bot via Twilio WhatsApp Business Calling) 🆕
- ✅ Phone call booking (AI voice bot via Twilio SIP)
- ✅ Mobile app chat booking (AI text bot)
- ✅ Mobile app voice booking (AI voice bot)
- ✅ Manual booking (web form)

### Consultation Methods:

- ✅ Video consultations (patient joins via web/mobile app)
- ✅ **Doctor calls patient on phone** (SIP outbound from browser)
- ✅ Audio-only consultations
- ✅ Mobile app video consultations

### Features:

- ✅ Web receptionist interface
- ✅ Web doctor dashboard
- ✅ Google Calendar integration (auto-creates events with LiveKit room links)
- ✅ All conversations recorded (text, audio, video)
- ✅ All recordings transcribed (AI-powered)
- ✅ Real-time conversation tracking
- ✅ Doctor can initiate outbound calls to patients

### Infrastructure:

- ✅ Twilio for WhatsApp messaging and phone calls
- ✅ LiveKit SIP trunk (inbound + outbound)
- ✅ LiveKit for video/audio rooms and recording
- ✅ Go backend for API and orchestration
- ✅ Python agents for AI conversations
- ✅ PostgreSQL for all data
- ✅ S3 for recordings storage

Want me to start implementing the Go backend for all these channels? 🚀

---

## User Dashboards & Interfaces

### 1. Doctor Dashboard (After Login)

**Main Screen:**

```
┌────────────────────────────────────────────────────────────┐
│  Dr. Jane Smith                    🔔 3  ⚙️ Settings      │
├────────────────────────────────────────────────────────────┤
│  📅 Today's Schedule (Oct 7, 2025)                         │
│  ──────────────────────────────────────────────────────   │
│  8 appointments scheduled | 2 completed | 6 upcoming       │
├────────────────────────────────────────────────────────────┤
│                                                             │
│  🕐 2:00 PM - 2:30 PM                                      │
│  👤 Alice Johnson (+1234567890)                            │
│  📝 Reason: Annual checkup                                  │
│  💬 Source: WhatsApp AI Agent (5 messages)                 │
│  📹 [Join Video Call]  [View Chat History]  [Cancel]      │
│                                                             │
│  ─────────────────────────────────────────────────────    │
│                                                             │
│  🕐 3:00 PM - 3:45 PM                                      │
│  👤 Bob Williams (+0987654321) ✉️ bob@email.com           │
│  📝 Reason: Follow-up consultation                          │
│  💬 Source: Receptionist (Sarah) - Manual booking          │
│  ⚠️ Notes: Patient requested morning slot                  │
│  📹 [Join Video Call]  [View Details]  [Reschedule]       │
│                                                             │
│  ─────────────────────────────────────────────────────    │
│                                                             │
│  🕐 4:30 PM - 5:00 PM                                      │
│  👤 Carol Davis (carol@email.com)                          │
│  📝 Reason: First visit - persistent cough                  │
│  💬 Source: Voice Call AI Agent (3 min conversation)       │
│  🎙️ [Listen to Booking Call]  [Read Transcript]           │
│  📹 [Join Video Call]  [Add Pre-consultation Notes]       │
│                                                             │
│  ─────────────────────────────────────────────────────    │
│                                                             │
│  ✅ 10:00 AM - David Lee - COMPLETED                       │
│  📹 [View Consultation Recording]  [Read Transcript]       │
│  📝 [Add Post-consultation Notes]                          │
│                                                             │
├────────────────────────────────────────────────────────────┤
│  View: [📅 Today] [📊 Week] [📆 Month] [🔍 Search]        │
└────────────────────────────────────────────────────────────┘
```

**When Doctor Clicks "View Chat History":**

```
┌────────────────────────────────────────────────┐
│  Conversation History - Alice Johnson          │
│  WhatsApp | Started: Oct 7, 1:45 PM           │
├────────────────────────────────────────────────┤
│                                                 │
│  🤖 Agent (1:45 PM)                            │
│  Hi! I can help you book an appointment.       │
│  What's your name?                              │
│                                                 │
│  👤 Guest (1:45 PM)                            │
│  Alice Johnson                                  │
│                                                 │
│  🤖 Agent (1:45 PM)                            │
│  Thank you Alice. Which doctor would you       │
│  like to see?                                   │
│  1. Dr. Jane Smith - General Practitioner      │
│  2. Dr. John Doe - Cardiologist                │
│                                                 │
│  👤 Guest (1:46 PM)                            │
│  Dr. Smith                                      │
│                                                 │
│  🤖 Agent (1:46 PM)                            │
│  Great! When would you like your appointment?  │
│                                                 │
│  👤 Guest (1:46 PM)                            │
│  Tomorrow at 2pm                                │
│                                                 │
│  🤖 Agent (1:47 PM)                            │
│  What's the reason for your visit?             │
│                                                 │
│  👤 Guest (1:47 PM)                            │
│  Annual checkup                                 │
│                                                 │
│  🤖 Agent (1:47 PM)                            │
│  ✅ Perfect! Your appointment is confirmed     │
│  for Oct 8 at 2:00 PM with Dr. Jane Smith.    │
│                                                 │
│  [Close]                            [Export]   │
└────────────────────────────────────────────────┘
```

**Settings Page:**

```
┌────────────────────────────────────────────┐
│  Doctor Settings - Dr. Jane Smith         │
├────────────────────────────────────────────┤
│  📅 Calendar Integration                   │
│  ─────────────────────────────────────    │
│                                            │
│  Google Calendar: ✅ Connected             │
│  └─ Email: jane.smith@gmail.com            │
│  └─ Calendar: Primary                      │
│  └─ Last synced: 2 minutes ago             │
│                                            │
│  Sync Settings:                            │
│  ☑ Auto-create calendar events             │
│  ☑ Auto-create video call links            │
│  ☑ Send calendar invites to patients       │
│  ☑ Set default reminders (1hr, 10min)      │
│                                            │
│  [Sync Now]  [Disconnect Google Calendar]  │
│                                            │
│  ─────────────────────────────────────    │
│  🩺 Professional Information               │
│  ─────────────────────────────────────    │
│                                            │
│  Specialization: [General Practitioner]    │
│  Consultation Fee: [$100.00]               │
│  Default Duration: [30 minutes]            │
│                                            │
│  ☑ Accepting new appointments              │
│                                            │
│  [Save Changes]                            │
└────────────────────────────────────────────┘
```

---

### 2. Receptionist Dashboard

**Main Screen:**

```
┌─────────────────────────────────────────────────────────────┐
│  Reception Desk                        👤 Sarah Johnson     │
├─────────────────────────────────────────────────────────────┤
│  [🆕 New Appointment]  [🔍 Search]  [📋 Today]  [📆 Week]  │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  📊 Today's Overview (Oct 7, 2025)                          │
│  ────────────────────────────────────────────────────      │
│  Total: 23 appointments | Completed: 2 | Upcoming: 21      │
│                                                              │
│  🤖 AI Agent Activity (Live)                                │
│  ├─ WhatsApp conversations: 3 active                        │
│  ├─ Voice calls: 1 in progress (Dr. Doe's line)            │
│  ├─ Completed today: 18 bookings                            │
│  └─ Last booking: Alice Johnson - 5 min ago                 │
│                                                              │
│  ─────────────────────────────────────────────────────     │
│                                                              │
│  👨‍⚕️ Dr. Jane Smith (8 appointments)                        │
│  ├─ 2:00 PM | Alice Johnson | 📱 WhatsApp bot              │
│  │           Annual checkup                                 │
│  │           [View Conversation] [Edit] [Cancel]            │
│  │                                                           │
│  ├─ 3:00 PM | Bob Williams | 👤 Manual (by me)             │
│  │           Follow-up consultation                         │
│  │           [View Details] [Edit] [Send Reminder]          │
│  │                                                           │
│  └─ 4:30 PM | Carol Davis | 📞 Voice AI                    │
│              First visit - persistent cough                  │
│              [Listen to Call] [View Transcript] [Edit]      │
│                                                              │
│  👨‍⚕️ Dr. John Doe (6 appointments)                          │
│  ├─ 10:00 AM | David Lee | 📱 WhatsApp bot                 │
│  └─ ...                                                      │
│                                                              │
├─────────────────────────────────────────────────────────────┤
│  🔍 Quick Search: [Search by name, phone, or email...]     │
└─────────────────────────────────────────────────────────────┘
```

**New Appointment Form:**

```
┌──────────────────────────────────────────────────────┐
│  Book New Appointment                                 │
├──────────────────────────────────────────────────────┤
│                                                        │
│  Patient Information                                   │
│  ──────────────────                                   │
│  Phone Number: * [+1 (___) ___-____]                 │
│  Full Name: *    [_____________________]              │
│  Email:          [_____________________]  (Optional)  │
│                                                        │
│  💡 Email needed for Google Calendar invite           │
│                                                        │
│  ─────────────────────────────────────────────────   │
│                                                        │
│  Appointment Details                                   │
│  ──────────────────                                   │
│  Select Doctor: * [Select doctor...        ▼]        │
│                   ├─ Dr. Jane Smith (GP)              │
│                   │   Next available: Today 4:30 PM   │
│                   ├─ Dr. John Doe (Cardiology)        │
│                   │   Next available: Tomorrow 10 AM  │
│                   └─ ...                               │
│                                                        │
│  Date: *          [Oct 8, 2025      📅]              │
│  Time: *          [2:00 PM          🕐]              │
│  Duration:        [30 minutes       ▼]               │
│                                                        │
│  Reason: *        [___________________________]       │
│                   [___________________________]       │
│                                                        │
│  Internal Notes:  [___________________________]       │
│  (not shared)     [___________________________]       │
│                                                        │
│  ─────────────────────────────────────────────────   │
│                                                        │
│  Notifications                                         │
│  ──────────────                                       │
│  ☑ Send SMS confirmation to patient                   │
│  ☑ Send email invite (if email provided)              │
│  ☑ Add to doctor's Google Calendar                    │
│                                                        │
│  ─────────────────────────────────────────────────   │
│                                                        │
│  [Cancel]                    [Book Appointment] 📅   │
│                                                        │
└──────────────────────────────────────────────────────┘
```

**After Booking:**

```
┌────────────────────────────────────────────┐
│  ✅ Appointment Booked Successfully        │
├────────────────────────────────────────────┤
│                                             │
│  Patient: Bob Williams                      │
│  Doctor: Dr. Jane Smith                     │
│  Date/Time: Oct 8, 2025 at 2:00 PM         │
│  Duration: 30 minutes                       │
│                                             │
│  ✅ SMS sent to +1234567890                │
│  ✅ Added to Dr. Smith's Google Calendar   │
│  ✅ Calendar invite sent to bob@email.com  │
│  ✅ Video call link created                │
│                                             │
│  Video Call: https://your-app.com/room/... │
│  [Copy Link]                                │
│                                             │
│  [Book Another]        [View All Today]    │
└────────────────────────────────────────────┘
```

**Search Interface:**

```
┌─────────────────────────────────────────────────────┐
│  Search Appointments                                 │
├─────────────────────────────────────────────────────┤
│  🔍 [Search by phone, name, or email...]            │
│                                                      │
│  Results for "+1234567890" (3 found)                │
│  ──────────────────────────────────────────────     │
│                                                      │
│  📅 Oct 8, 2:00 PM - Upcoming                       │
│  Dr. Jane Smith | Annual checkup                    │
│  Booked via: WhatsApp AI Agent                      │
│  [View] [Edit] [Cancel]                             │
│                                                      │
│  📅 Sep 15, 10:00 AM - Completed ✅                 │
│  Dr. John Doe | Follow-up                           │
│  [View Recording] [View Notes]                      │
│                                                      │
│  📅 Aug 3, 3:00 PM - Completed ✅                   │
│  Dr. Jane Smith | Initial consultation              │
│  [View Recording] [View Notes]                      │
│                                                      │
└─────────────────────────────────────────────────────┘
```

**View AI Agent Conversation:**

```
┌────────────────────────────────────────────────┐
│  AI Agent Conversation - Alice Johnson         │
│  Channel: WhatsApp | Duration: 2 min          │
│  Started: Oct 7, 1:45 PM | Status: Completed  │
├────────────────────────────────────────────────┤
│                                                 │
│  🤖 Agent (1:45:23 PM)                         │
│  Hi! I can help you book an appointment.       │
│  What's your name?                              │
│                                                 │
│  👤 Guest (1:45:31 PM)                         │
│  Alice Johnson                                  │
│                                                 │
│  🤖 Agent (1:45:32 PM)                         │
│  Thank you Alice. Which doctor would you       │
│  like to see?                                   │
│  1. Dr. Jane Smith - General Practitioner      │
│  2. Dr. John Doe - Cardiologist                │
│                                                 │
│  👤 Guest (1:45:48 PM)                         │
│  Dr. Smith                                      │
│                                                 │
│  🤖 Agent (1:45:49 PM)                         │
│  Great! When would you like your appointment?  │
│                                                 │
│  👤 Guest (1:46:05 PM)                         │
│  Tomorrow at 2pm                                │
│                                                 │
│  🤖 Agent (1:46:06 PM)                         │
│  What's the reason for your visit?             │
│                                                 │
│  👤 Guest (1:46:15 PM)                         │
│  Annual checkup                                 │
│                                                 │
│  🤖 Agent (1:46:16 PM)                         │
│  ✅ Perfect! Your appointment is confirmed     │
│  for Oct 8 at 2:00 PM with Dr. Jane Smith.    │
│  You'll receive a text with the video link.   │
│                                                 │
│  Conversation ended at 1:47 PM                  │
│                                                 │
│  [Close]  [Export PDF]  [Mark for Review]     │
└────────────────────────────────────────────────┘
```

**What Doctor Can Do:**

- ✅ See all their appointments
- ✅ Click "Join Video Call" → Opens LiveKit room in browser
- ✅ View full conversation history with AI agent
- ✅ Listen to voice call recordings
- ✅ Read AI-generated transcripts
- ✅ Cancel/reschedule appointments
- ✅ Add consultation notes
- ✅ View patient's previous appointments
- ✅ Connect/disconnect Google Calendar
- ✅ Search patients by phone/name/email
- ✅ Export data

---

### 2. Receptionist Dashboard

**Main Screen:**

```
┌─────────────────────────────────────────────────────────────────┐
│  Reception Desk                              👤 Sarah Johnson   │
├─────────────────────────────────────────────────────────────────┤
│  [🆕 New Appointment]  [🔍 Search]  [📋 Today]  [📊 Analytics] │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  📊 Today's Dashboard (Oct 7, 2025)                             │
│  ───────────────────────────────────────────────────────────   │
│                                                                  │
│  📈 Quick Stats                                                 │
│  ┌──────────┬──────────┬──────────┬──────────┐                │
│  │ Total    │ AI Booked│ Manual   │ Completed│                │
│  │ 23       │ 18 (78%) │ 5 (22%)  │ 2        │                │
│  └──────────┴──────────┴──────────┴──────────┘                │
│                                                                  │
│  🤖 AI Agent Activity (Live)                                    │
│  ──────────────────────────────────────                        │
│  WhatsApp: 🟢 3 active | 💬 12 completed today                │
│  Voice: 🟢 1 in progress | 📞 6 completed today                │
│                                                                  │
│  Current Active:                                                │
│  • +1555-0100 (WhatsApp) - Asking for doctor selection         │
│  • +1555-0200 (WhatsApp) - Collecting appointment time         │
│  • +1555-0300 (Voice) - 🔴 LIVE CALL (1:23 elapsed)           │
│  • +1555-0400 (WhatsApp) - Booking confirmation sent           │
│                                                                  │
│  [View All Conversations] [AI Performance Report]               │
│                                                                  │
│  ─────────────────────────────────────────────────────────     │
│                                                                  │
│  👨‍⚕️ Appointments by Doctor                                     │
│  ──────────────────────────────                                │
│                                                                  │
│  Dr. Jane Smith (8 appointments) [Expand ▼]                    │
│  │                                                              │
│  ├─ 🕐 2:00 PM | Alice Johnson (+1234567890)                  │
│  │   📱 WhatsApp bot | Annual checkup                          │
│  │   Status: Scheduled | [View Chat] [Edit] [Cancel]          │
│  │                                                              │
│  ├─ 🕐 3:00 PM | Bob Williams (+0987654321)                   │
│  │   👤 Manual (by me) | Follow-up                             │
│  │   Status: Confirmed | [View] [Send Reminder] [Edit]        │
│  │                                                              │
│  └─ 🕐 4:30 PM | Carol Davis (carol@email.com)                │
│      📞 Voice AI | First visit                                  │
│      Status: Scheduled | [Listen to Call] [View] [Edit]        │
│                                                                  │
│  Dr. John Doe (6 appointments) [Expand ▼]                      │
│                                                                  │
│  ─────────────────────────────────────────────────────────     │
│                                                                  │
│  🔍 Quick Actions                                               │
│  [Search Patient]  [View All Recordings]  [Daily Report]       │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

**AI Agent Live Monitor (Modal):**

```
┌──────────────────────────────────────────────┐
│  🤖 Live AI Agent Activity                   │
├──────────────────────────────────────────────┤
│                                               │
│  Active Conversations (4)                     │
│                                               │
│  📱 WhatsApp #1 - In Progress                │
│  └─ +1555-0100 | Step: Selecting doctor      │
│     Last message: "I'd like Dr. Smith"        │
│     [View Full Conversation]                  │
│                                               │
│  📱 WhatsApp #2 - In Progress                │
│  └─ +1555-0200 | Step: Choosing time         │
│     Last message: "Tomorrow at 3pm"           │
│     [View Full Conversation]                  │
│                                               │
│  📞 Voice Call #1 - 🔴 LIVE (1:45 elapsed)   │
│  └─ +1555-0300 | With Dr. Doe                │
│     Current: Booking appointment...           │
│     [Listen Live] [View Transcript]           │
│                                               │
│  📱 WhatsApp #3 - Finalizing                 │
│  └─ +1555-0400 | Sending confirmation        │
│     Appointment: Oct 8, 2pm, Dr. Smith        │
│     [View Conversation]                       │
│                                               │
│  ────────────────────────────────────────    │
│                                               │
│  Completed Today: 18                          │
│  Success Rate: 95% (17 booked, 1 abandoned)  │
│                                               │
│  [Close]                    [Export Report]  │
└──────────────────────────────────────────────┘
```

**What Receptionist Can Do:**

- ✅ Book appointments manually
- ✅ See ALL appointments (all doctors)
- ✅ See which were booked by AI vs manually
- ✅ **Monitor AI agent activity in real-time**
- ✅ View WhatsApp conversations
- ✅ Listen to voice call recordings
- ✅ Read transcripts
- ✅ Search by phone/name/email
- ✅ Cancel/reschedule any appointment
- ✅ Send manual reminders
- ✅ Generate reports
- ✅ Override/edit AI bookings if needed

---

### 3. Admin Dashboard

**Main Screen:**

```
┌────────────────────────────────────────────────────────────────┐
│  Admin Panel                                    👑 Admin User   │
├────────────────────────────────────────────────────────────────┤
│  [📊 Analytics] [👨‍⚕️ Doctors] [🤖 AI Agents] [⚙️ Settings]     │
├────────────────────────────────────────────────────────────────┤
│                                                                 │
│  📈 System Analytics (Last 30 Days)                            │
│  ───────────────────────────────────────────────────────────  │
│                                                                 │
│  Total Appointments: 487                                        │
│  ├─ AI Agent Booked: 385 (79%)  📈 +15% from last month       │
│  │   ├─ WhatsApp: 245 (50%)                                   │
│  │   └─ Voice: 140 (29%)                                       │
│  ├─ Reception Booked: 92 (19%)                                 │
│  └─ No-shows: 10 (2%)                                          │
│                                                                 │
│  ┌─────────────────────────────────────────────────────────┐  │
│  │        Booking Trend (Last 7 Days)                      │  │
│  │   50 │     ╱╲                                            │  │
│  │   40 │    ╱  ╲     ╱╲                                   │  │
│  │   30 │   ╱    ╲   ╱  ╲                                  │  │
│  │   20 │  ╱      ╲ ╱    ╲                                 │  │
│  │   10 │ ╱        ╲      ╲                                │  │
│  │    0 └───────────────────────────                        │  │
│  │      Mon Tue Wed Thu Fri Sat Sun                         │  │
│  │      📱 WhatsApp  📞 Voice  👤 Manual                    │  │
│  └─────────────────────────────────────────────────────────┘  │
│                                                                 │
│  🤖 AI Agent Performance                                       │
│  ───────────────────────────────────────                      │
│  Success Rate: 95%                                             │
│  Avg Conversation: 2.5 minutes                                 │
│  Abandoned Chats: 5% (usually spam/test)                       │
│  Patient Satisfaction: 4.8/5 ⭐                                │
│                                                                 │
│  ─────────────────────────────────────────────────────────    │
│                                                                 │
│  👨‍⚕️ Doctors (3 active)                                        │
│  ───────────────                                               │
│                                                                 │
│  ✅ Dr. Jane Smith [Edit] [View Schedule]                     │
│     ├─ Specialization: General Practitioner                    │
│     ├─ Appointments today: 8                                   │
│     ├─ Google Calendar: Connected ✅                           │
│     ├─ Accepting appointments: Yes                             │
│     └─ Consultation fee: $100                                  │
│                                                                 │
│  ✅ Dr. John Doe [Edit] [View Schedule]                       │
│     ├─ Specialization: Cardiologist                            │
│     ├─ Appointments today: 6                                   │
│     ├─ Google Calendar: Not connected ⚠️                       │
│     └─ Accepting appointments: Yes                             │
│                                                                 │
│  ➕ [Add New Doctor]                                           │
│                                                                 │
│  ─────────────────────────────────────────────────────────    │
│                                                                 │
│  💬 Recent Conversations (Last 24 hours)                       │
│  ──────────────────────────────────────────                   │
│  487 total | 385 completed | 10 abandoned                      │
│                                                                 │
│  [View All Conversations] [Download Recordings] [Export Data]  │
│                                                                 │
└────────────────────────────────────────────────────────────────┘
```

**Doctor Management:**

```
┌────────────────────────────────────────────┐
│  Manage Doctors                             │
├────────────────────────────────────────────┤
│                                             │
│  Dr. Jane Smith                             │
│  ─────────────                             │
│  User Email: jane.smith@clinic.com          │
│  Specialization: General Practitioner       │
│  License #: MD123456                        │
│  Consultation Fee: $100                     │
│                                             │
│  Google Calendar:                           │
│  ☑ Connected (jane.smith@gmail.com)         │
│  Last sync: 5 minutes ago                   │
│                                             │
│  AI Booking Settings:                       │
│  ☑ Allow AI agent to book                   │
│  ☑ Require confirmation for new patients    │
│  ☐ Limit bookings to 10 per day             │
│                                             │
│  Status:                                    │
│  ☑ Accepting appointments                   │
│  ☐ On leave                                 │
│                                             │
│  [Save Changes]            [Delete Doctor]  │
└────────────────────────────────────────────┘
```

**AI Agent Settings:**

```
┌─────────────────────────────────────────────────┐
│  AI Agent Configuration                          │
├─────────────────────────────────────────────────┤
│                                                  │
│  🤖 Appointment Agent Settings                  │
│  ─────────────────────────────                 │
│                                                  │
│  WhatsApp Bot:                                   │
│  ☑ Enabled                                      │
│  Twilio Number: +14155238886                    │
│  Max concurrent conversations: 50               │
│                                                  │
│  Voice Agent (LiveKit):                          │
│  ☑ Enabled                                      │
│  Clinic Phone: +1-555-CLINIC                    │
│  Voice: [Google TTS    ▼]                      │
│  Language: [English (US) ▼]                    │
│  Max concurrent calls: 10                       │
│                                                  │
│  Booking Rules:                                  │
│  ☑ Allow bookings up to 30 days in advance     │
│  ☑ Require phone number verification            │
│  ☑ Auto-confirm bookings                        │
│  ☐ Send confirmation SMS                        │
│  ☑ Create Google Calendar events                │
│  ☑ Create LiveKit video rooms                  │
│                                                  │
│  Recording Settings:                             │
│  ☑ Record all voice calls                       │
│  ☑ Record all video consultations               │
│  ☑ Auto-transcribe recordings                   │
│  Retention: [90 days      ▼]                   │
│  Storage: S3 (bucket: huduma-recordings)        │
│                                                  │
│  [Save Configuration]                           │
└─────────────────────────────────────────────────┘
```

**What Admin Can Do:**

- ✅ View system-wide analytics
- ✅ Manage all doctors
- ✅ Configure AI agents
- ✅ View all conversations (compliance/audit)
- ✅ Access all recordings
- ✅ Manage tenants
- ✅ Configure integrations (Twilio, LiveKit, Google)
- ✅ Generate reports
- ✅ Export data
- ✅ Monitor system health

---

## Complete Data Flows

### Flow A: WhatsApp Booking Journey

**Patient Side:**

1. Patient sends WhatsApp message
2. Chats with AI agent (back and forth)
3. Appointment gets booked
4. Receives SMS confirmation

**What Gets Saved in Database:**

- Conversation record (channel: whatsapp)
- Every message (patient + agent)
- Appointment record
- Google Calendar event ID (if doctor connected)

**What Doctor Sees:**

- New appointment appears in dashboard
- Shows "Booked via: WhatsApp AI Agent"
- Can click "View Chat History"
- Appointment in Google Calendar

**What Receptionist Sees:**

- Same as doctor
- Can see conversation was handled by AI
- No action needed (fully automated)

### Flow B: Voice Call Booking Journey

**Patient Side:**

1. Patient calls clinic number
2. Hears AI voice: "Hello! This is the clinic..."
3. Speaks with AI agent
4. Appointment gets booked
5. Receives SMS confirmation

**What Gets Saved in Database:**

- Conversation record (channel: voice)
- Every exchange as text (transcribed real-time)
- Recording file (MP4 on S3)
- Full transcript (from Whisper post-call)
- Appointment record

**What Doctor Sees:**

- New appointment appears
- Shows "Booked via: Voice Call AI Agent"
- Can click "Listen to Booking Call"
- Can click "Read Transcript"
- Appointment in Google Calendar

**What Receptionist Sees:**

- See it's a voice booking
- Can listen to recording
- Can read transcript
- May review for quality assurance

### Flow C: Video Consultation

**Appointment Time Arrives:**

**Doctor Dashboard:**

```
┌────────────────────────────────────────┐
│  🔴 Appointment Starting Soon          │
│  Alice Johnson - 2:00 PM (in 5 min)   │
│  Phone: +1-234-567-8900                │
│                                        │
│  [Join Video Call Now]                 │
│  [📞 Call Patient on Phone]            │
└────────────────────────────────────────┘
```

**Option 1: Patient Joins via Link (Web/Mobile App)**

**Patient receives SMS:**

```
"Your appointment with Dr. Smith starts in 5 minutes.
Join video call: https://your-app.com/room/appointment-xyz"
```

**Both Join LiveKit Room:**

1. Doctor clicks "Join Video Call Now" (joins via browser)
2. Patient clicks SMS link (joins via browser/app)
3. Video consultation happens
4. LiveKit automatically records
5. Recording saved to S3
6. Webhook → Go backend
7. Go triggers Python transcription
8. Transcript saved

**Option 2: Doctor Calls Patient's Phone (SIP Outbound)**

**If patient doesn't have app or can't use video:**

**Doctor clicks "📞 Call Patient on Phone":**

```
1. Doctor clicks "Call Patient" button
         ↓
2. Go Backend:
   POST /api/appointments/{id}/call-patient
   {
     "patient_phone": "+1234567890",
     "doctor_id": "doctor-uuid"
   }
         ↓
3. Go Backend:
   a) Creates LiveKit room: "consult-{appointment-id}"
   b) Generates LiveKit token for doctor (browser)
   c) Initiates SIP outbound call to patient via LiveKit:
      POST https://api.livekit.io/v1/sip/create_trunk_call
      {
        "trunk_id": "your-twilio-trunk",
        "phone_number": "+1234567890",
        "room_name": "consult-{appointment-id}"
      }
   d) Returns room token to doctor
         ↓
4. Doctor's Browser:
   - Receives room token
   - Joins LiveKit room (audio/video enabled)
   - Shows "Calling patient..."
         ↓
5. Patient's Phone Rings:
   - LiveKit → SIP → Twilio → Patient's phone
   - Caller ID shows clinic number
         ↓
6. Patient Answers:
   - Patient connected to LiveKit room via SIP bridge
   - Doctor sees "Patient connected"
   - Audio consultation begins
         ↓
7. Consultation:
   - Doctor: Video + Audio (browser)
   - Patient: Audio only (phone)
   - LiveKit records everything
         ↓
8. Call Ends:
   - Either party hangs up
   - Recording saved to S3
   - Transcript generated
   - Appointment marked complete
```

**Why This is Useful:**

- ✅ Patient doesn't need app or internet
- ✅ Doctor can initiate call (better control)
- ✅ Works for elderly patients without smartphones
- ✅ Still recorded and transcribed
- ✅ Doctor has visual interface (can see patient data while talking)

**After Consultation - Doctor Sees:**

```
┌────────────────────────────────────────┐
│  ✅ Appointment Completed              │
│  Alice Johnson - 2:00 PM               │
│                                        │
│  Duration: 28 minutes                  │
│  📹 [View Recording]                   │
│  📄 [Read Transcript]                  │
│  📝 [Add Clinical Notes]               │
└────────────────────────────────────────┘
```

---

## API Calls Per Action

### When Doctor Views Today's Schedule:

```http
GET /api/appointments/today
Authorization: Bearer {DOCTOR_JWT_TOKEN}
```

Returns all appointments with:

- Patient info (name, phone, email)
- Time, duration, reason
- Source (whatsapp_bot, voice_bot, manual)
- Conversation ID (if AI-booked)
- Recording ID (if exists)
- LiveKit room URL

### When Doctor Clicks "View Chat History":

```http
GET /api/conversations/{conversation_id}/messages
Authorization: Bearer {DOCTOR_JWT_TOKEN}
```

Returns array of all messages (user ↔ agent)

### When Doctor Clicks "Join Video Call":

```http
POST /api/appointments/{appointment_id}/join
Authorization: Bearer {DOCTOR_JWT_TOKEN}
```

Returns:

```json
{
  "room_token": "eyJhbGc...",
  "room_name": "consult-appointment-123",
  "room_url": "https://your-app.com/room/consult-appointment-123"
}
```

### When Doctor Clicks "Call Patient on Phone":

```http
POST /api/appointments/{appointment_id}/call-patient
Authorization: Bearer {DOCTOR_JWT_TOKEN}
Content-Type: application/json

{
  "patient_phone": "+1234567890"
}
```

Returns:

```json
{
  "room_token": "eyJhbGc...",
  "room_name": "consult-appointment-123",
  "sip_call_id": "sip-call-xyz",
  "status": "calling"
}
```

**What happens:**

1. Go backend creates LiveKit room
2. Go calls LiveKit API to dial patient's phone via SIP
3. Doctor's browser receives token and joins room
4. Patient's phone rings
5. When patient answers, both are in LiveKit room
6. Doctor has video+audio, patient has audio only

### When Receptionist Views AI Activity:

```http
GET /api/agent/conversations/active
Authorization: Bearer {RECEPTIONIST_JWT_TOKEN}
```

Returns currently active conversations

### When Admin Views Analytics:

```http
GET /api/analytics/appointments?period=30d
Authorization: Bearer {ADMIN_JWT_TOKEN}
```

Returns stats, graphs, breakdowns

---

## Open Questions for You

### 1. **Conversation Privacy**

- Can doctors see AI conversations for their own patients only?
- Can receptionists see all conversations?
- Can admin see everything?

### 2. **Recording Access**

- Who can view voice call recordings?
  - Only doctor?
  - Patient can request their own?
  - Admin for compliance?

### 3. **Live Monitoring**

- Should receptionist see live "AI is talking to someone right now"?
- Or only see completed bookings?
- Real-time dashboard updates?

### 4. **Transcript Access**

- Who can read consultation transcripts?
- Should transcripts be encrypted?
- Patient access to their own transcripts?

### 5. **Manual Overrides**

- Can receptionist modify AI-booked appointments?
- Can doctor cancel AI bookings?
- Need approval workflow?

### 6. **Notifications**

- What notifications should doctor receive?
  - When AI books appointment?
  - 1 hour before appointment?
  - When patient joins video call?

### 7. **Google Calendar**

- Only doctor gets calendar events?
- OR patient also gets invite (needs email)?
- What if patient has no email? (SMS only)

### 8. **Multi-Doctor Selection**

- Can AI agent book with any available doctor?
- Or patient must specify doctor?
- Should AI suggest based on availability?

### 9. **Appointment Confirmation**

- Auto-confirm AI bookings?
- OR doctor must approve first?
- Different rules for new vs returning patients?

### 10. **Data Retention**

- How long to keep:
  - Conversations?
  - Recordings?
  - Transcripts?
- HIPAA/compliance requirements?

---

## Recommended Answers (My Suggestions)

Based on typical healthcare systems:

1. **Privacy:** Doctors see only their patients, receptionists see all, admin sees everything
2. **Recordings:** Doctor + patient can view, admin can view all (audit)
3. **Live Monitoring:** Yes - receptionist sees active conversations (for oversight)
4. **Transcripts:** Doctor + patient access, encrypted at rest
5. **Overrides:** Yes - receptionist can modify any appointment
6. **Notifications:** Email when AI books, SMS 1hr before, notification when patient joins
7. **Calendar:** Doctor always gets event, patient gets invite if email provided
8. **Doctor Selection:** AI presents options, patient chooses
9. **Confirmation:** Auto-confirm, but doctor can cancel within 2 hours
10. **Retention:** Conversations 1 year, recordings 90 days (configurable)

---

## Next Steps

Once you answer these questions, I can:

1. ✅ Finalize the architecture document
2. ✅ Create detailed frontend wireframes
3. ✅ Define exact API endpoints for each dashboard
4. ✅ Start implementing Go backend

What are your preferences for the questions above? 🎯
