# Go Backend for AI Agents - Simple Spec

## Overview

Your Go backend provides APIs for 3 Python agents:

1. **Triage Agent** - Collects symptoms, assesses urgency
2. **Appointment Agent** - Books appointments
3. **Support Agent** - Answers questions

## What Go Backend Must Do

### ✅ 1. Store All Conversations

### ✅ 2. Enable Appointment Booking

### ✅ 3. Handle Human Handoff (LiveKit dispatch)

---

## Database Tables (4 Simple Tables)

### Table 1: Conversations

**Purpose:** Store every interaction with AI agents or humans

```sql
CREATE TABLE conversations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,

    -- Who's the user?
    user_id UUID REFERENCES users(id), -- Null if guest
    guest_phone VARCHAR(50), -- For guest users
    guest_name VARCHAR(255),

    -- Conversation metadata
    channel VARCHAR(50) NOT NULL, -- 'whatsapp', 'voice', 'sms', 'web_chat'
    external_conversation_id VARCHAR(255), -- Twilio conversation SID or LiveKit room ID

    -- Current state
    status VARCHAR(50) NOT NULL DEFAULT 'active', -- 'active', 'completed', 'transferred_to_human'
    current_agent VARCHAR(50), -- 'triage', 'appointment', 'support', 'human'

    -- Summary
    intent VARCHAR(100), -- 'book_appointment', 'ask_question', 'emergency', etc.
    summary TEXT, -- AI-generated summary of conversation

    -- Handoff tracking
    transferred_to_human_at TIMESTAMPTZ,
    human_agent_id UUID REFERENCES users(id), -- Which human took over

    -- Timestamps
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ended_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_conversations_user_id ON conversations(user_id);
CREATE INDEX idx_conversations_guest_phone ON conversations(guest_phone);
CREATE INDEX idx_conversations_status ON conversations(status);
CREATE INDEX idx_conversations_tenant_id ON conversations(tenant_id);
```

### Table 2: Conversation Messages

**Purpose:** Every message in the conversation

```sql
CREATE TABLE conversation_messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id UUID NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,

    -- Message details
    sender_type VARCHAR(50) NOT NULL, -- 'user', 'ai_agent', 'human_agent'
    sender_id VARCHAR(255), -- agent name or user_id
    message_text TEXT NOT NULL,

    -- Message metadata
    message_type VARCHAR(50) DEFAULT 'text', -- 'text', 'audio', 'image', 'file'
    media_url TEXT, -- If audio/image/file

    -- AI metadata (if from AI)
    ai_confidence DECIMAL(3, 2), -- 0.00 to 1.00
    intent_detected VARCHAR(100), -- What AI understood

    -- External ID
    external_message_id VARCHAR(255), -- Twilio message SID

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_conversation_messages_conversation_id ON conversation_messages(conversation_id);
CREATE INDEX idx_conversation_messages_created_at ON conversation_messages(created_at);
```

### Table 3: Simple Appointments

**Purpose:** Store booked appointments (simplified)

```sql
CREATE TABLE appointments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    conversation_id UUID REFERENCES conversations(id), -- Link to how it was booked

    -- Who?
    doctor_user_id UUID NOT NULL REFERENCES users(id), -- Doctor
    patient_user_id UUID REFERENCES users(id), -- Registered patient (OR guest below)
    guest_phone VARCHAR(50), -- Guest patient phone
    guest_name VARCHAR(255), -- Guest patient name

    -- Ensure one patient type
    CONSTRAINT check_patient CHECK (
        (patient_user_id IS NOT NULL AND guest_phone IS NULL) OR
        (patient_user_id IS NULL AND guest_phone IS NOT NULL)
    ),

    -- When?
    scheduled_at TIMESTAMPTZ NOT NULL,
    duration INT NOT NULL DEFAULT 30, -- minutes

    -- Details
    reason TEXT,
    symptoms TEXT, -- From triage
    urgency VARCHAR(50), -- 'low', 'medium', 'high', 'emergency'
    notes TEXT,

    -- Status
    status VARCHAR(50) NOT NULL DEFAULT 'scheduled',
    -- 'scheduled', 'confirmed', 'in_progress', 'completed', 'cancelled', 'no_show'

    -- LiveKit room for video consultation
    livekit_room_id VARCHAR(255),
    livekit_room_url TEXT,

    -- Who created it?
    created_by_agent VARCHAR(50), -- 'triage_agent', 'appointment_agent', 'human', etc.

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_appointments_doctor ON appointments(doctor_user_id);
CREATE INDEX idx_appointments_patient ON appointments(patient_user_id);
CREATE INDEX idx_appointments_guest_phone ON appointments(guest_phone);
CREATE INDEX idx_appointments_scheduled_at ON appointments(scheduled_at);
CREATE INDEX idx_appointments_conversation_id ON appointments(conversation_id);
```

### Table 4: Human Agent Queue

**Purpose:** Track when AI transfers to human

```sql
CREATE TABLE human_agent_queue (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id UUID NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,

    -- Queue info
    status VARCHAR(50) NOT NULL DEFAULT 'waiting', -- 'waiting', 'assigned', 'completed'
    priority INT DEFAULT 5, -- 1-10, higher = more urgent

    -- Who's waiting?
    guest_phone VARCHAR(50),
    guest_name VARCHAR(255),

    -- Why do they need human?
    reason VARCHAR(255), -- 'requested_human', 'ai_confused', 'complex_issue', 'emergency'
    context TEXT, -- Summary of conversation so far

    -- Assignment
    assigned_to UUID REFERENCES users(id), -- Human agent assigned
    assigned_at TIMESTAMPTZ,

    -- LiveKit for human call
    livekit_room_id VARCHAR(255), -- Room created for human handoff
    livekit_room_url TEXT,

    -- Resolution
    resolved_at TIMESTAMPTZ,
    resolution_notes TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_human_agent_queue_status ON human_agent_queue(status);
CREATE INDEX idx_human_agent_queue_priority ON human_agent_queue(priority DESC);
CREATE INDEX idx_human_agent_queue_assigned_to ON human_agent_queue(assigned_to);
```

---

## API Endpoints for Python Agents

### 1. Conversation Management

```
POST   /api/conversations                  - Start new conversation
GET    /api/conversations/{id}             - Get conversation details
PUT    /api/conversations/{id}             - Update conversation (status, summary)
POST   /api/conversations/{id}/transfer    - Transfer to human
POST   /api/conversations/{id}/end         - End conversation
```

**Example: Start Conversation**

```http
POST /api/conversations
Authorization: Bearer {API_KEY}
X-Agent-ID: triage-agent

{
  "channel": "whatsapp",
  "guest_phone": "+1234567890",
  "guest_name": "John Doe",
  "external_conversation_id": "twilio-conv-123",
  "current_agent": "triage",
  "tenant_id": "tenant-uuid"
}
```

**Response:**

```json
{
  "success": true,
  "data": {
    "id": "conv-uuid",
    "conversation_id": "conv-uuid",
    "status": "active"
  }
}
```

### 2. Save Messages

```
POST   /api/conversations/{id}/messages    - Add message to conversation
GET    /api/conversations/{id}/messages    - Get all messages
```

**Example: Save Message**

```http
POST /api/conversations/{conv_id}/messages
Authorization: Bearer {API_KEY}

{
  "sender_type": "user",
  "sender_id": "+1234567890",
  "message_text": "I have a fever and headache",
  "message_type": "text",
  "external_message_id": "twilio-msg-123"
}
```

**Response:**

```json
{
  "success": true,
  "data": {
    "message_id": "msg-uuid",
    "saved_at": "2025-10-07T14:30:00Z"
  }
}
```

**Python Agent Usage:**

```python
# After receiving WhatsApp message from user
huduma_api.save_message(
    conversation_id=conv_id,
    sender_type="user",
    message_text=user_message,
    external_message_id=twilio_message_sid
)

# After AI responds
huduma_api.save_message(
    conversation_id=conv_id,
    sender_type="ai_agent",
    sender_id="triage_agent",
    message_text=agent_response,
    ai_confidence=0.95,
    intent_detected="symptoms_collection"
)
```

### 3. Appointment Booking (from Agents)

```
POST   /api/appointments/agent             - Book appointment (agent auth)
GET    /api/appointments/phone/{number}    - Get appointments by phone
```

**Example: Agent Books Appointment**

```http
POST /api/appointments/agent
Authorization: Bearer {API_KEY}
X-Agent-ID: appointment-agent

{
  "conversation_id": "conv-uuid",
  "guest_phone": "+1234567890",
  "guest_name": "John Doe",
  "doctor_user_id": "doctor-uuid",
  "scheduled_at": "2025-10-08T14:00:00Z",
  "duration": 30,
  "reason": "Fever and headache for 3 days",
  "symptoms": "Fever 102F, headache, body ache",
  "urgency": "medium",
  "created_by_agent": "appointment_agent"
}
```

**Response:**

```json
{
  "success": true,
  "data": {
    "appointment_id": "appt-uuid",
    "scheduled_at": "2025-10-08T14:00:00Z",
    "doctor_name": "Dr. Jane Smith",
    "confirmation_sent": true
  }
}
```

### 4. Human Handoff

```
POST   /api/handoff/request                - Request human agent
GET    /api/handoff/queue                  - Get waiting queue (for human agents)
POST   /api/handoff/{id}/accept            - Human accepts the handoff
POST   /api/handoff/{id}/complete          - Mark handoff complete
GET    /api/handoff/active                 - Get active handoffs for logged-in agent
```

**Example: Agent Requests Human**

```http
POST /api/handoff/request
Authorization: Bearer {API_KEY}
X-Agent-ID: triage-agent

{
  "conversation_id": "conv-uuid",
  "guest_phone": "+1234567890",
  "guest_name": "John Doe",
  "reason": "requested_human",
  "context": "Patient has chest pain, needs immediate assessment",
  "priority": 10,
  "channel": "whatsapp"
}
```

**Response:**

```json
{
  "success": true,
  "data": {
    "queue_id": "queue-uuid",
    "status": "waiting",
    "estimated_wait_time": 120,
    "position_in_queue": 2
  }
}
```

**Python Agent After Creating Handoff:**

```python
# 1. Agent creates handoff request
queue_entry = huduma_api.request_human_handoff(
    conversation_id=conv_id,
    reason="requested_human",
    context="Patient asked to speak with human. Conversation history: ..."
)

# 2. Notify patient
send_whatsapp("A human agent will be with you shortly. Your position in queue: 2")

# 3. Agent goes into "waiting" mode - stops responding
# 4. When human accepts, Go backend will notify Python agent to exit
```

### 5. LiveKit Room Creation (for Human Calls)

```
POST   /api/livekit/room/create            - Create LiveKit room
POST   /api/livekit/token                  - Generate participant token
POST   /api/livekit/room/{id}/invite       - Send invite to join room
```

**Example: Create Room for Human Handoff**

```http
POST /api/livekit/room/create
Authorization: Bearer {API_KEY}

{
  "conversation_id": "conv-uuid",
  "purpose": "human_handoff",
  "participants": [
    {
      "type": "guest",
      "phone": "+1234567890",
      "name": "John Doe"
    },
    {
      "type": "human_agent",
      "user_id": "agent-uuid"
    }
  ]
}
```

**Response:**

```json
{
  "success": true,
  "data": {
    "room_id": "room-abc123",
    "room_name": "handoff-conv-uuid",
    "guest_token": "eyJhbGc...",
    "agent_token": "eyJhbGc...",
    "room_url": "https://your-app.com/call/room-abc123",
    "call_sid": "CA..." // Twilio call SID if initiated from phone
  }
}
```

---

## Complete Flows

### Flow 1: Triage via WhatsApp (Full Conversation Recorded)

```
1. Patient sends WhatsApp: "I don't feel well"
         ↓
2. Twilio → Go webhook → Python Triage Agent

3. Python Triage Agent:
   ┌─────────────────────────────────────────────┐
   │ a) Create conversation:                     │
   │    POST /api/conversations                  │
   │    Returns: conversation_id                 │
   │                                             │
   │ b) Save user message:                       │
   │    POST /api/conversations/{id}/messages    │
   │    { sender_type: "user", text: "..." }     │
   │                                             │
   │ c) AI processes, generates response         │
   │                                             │
   │ d) Save AI message:                         │
   │    POST /api/conversations/{id}/messages    │
   │    { sender_type: "ai_agent",               │
   │      sender_id: "triage_agent",             │
   │      text: "I'm here to help. What          │
   │             symptoms are you experiencing?" }│
   │                                             │
   │ e) Send WhatsApp reply (via Twilio)         │
   └─────────────────────────────────────────────┘

4. Patient: "Fever and headache for 3 days"
         ↓
5. Repeat steps 3b-3e (save user msg, AI responds, save AI msg)

6. After collecting symptoms, Triage Agent:
   ┌─────────────────────────────────────────────┐
   │ a) Assess urgency                           │
   │ b) Update conversation:                     │
   │    PUT /api/conversations/{id}              │
   │    { intent: "book_appointment",            │
   │      summary: "Fever 102F, headache 3 days",│
   │      current_agent: "appointment" }         │
   │                                             │
   │ c) Transfer to Appointment Agent            │
   └─────────────────────────────────────────────┘

7. Appointment Agent takes over (same conversation_id)
         ↓
8. Books appointment via:
   POST /api/appointments/agent
         ↓
9. All messages saved in same conversation!
```

### Flow 2: Patient Requests Human (WhatsApp to LiveKit Call)

```
1. During conversation, patient says: "I want to speak to a person"
         ↓
2. Python Agent detects intent: "speak_to_human"

3. Python Agent calls Go API:
   POST /api/handoff/request
   {
     "conversation_id": "conv-uuid",
     "guest_phone": "+1234567890",
     "reason": "requested_human",
     "context": "Patient has chest pain, wants human assessment",
     "priority": 10,
     "channel": "whatsapp"
   }
         ↓
4. Go Backend:
   - Creates entry in human_agent_queue
   - Returns queue position
         ↓
5. Python Agent sends WhatsApp:
   "Connecting you to a human agent. Please wait..."
         ↓
6. Human agent (receptionist) sees queue in dashboard:
   GET /api/handoff/queue
   [
     {
       "queue_id": "queue-uuid",
       "guest_name": "John Doe",
       "guest_phone": "+1234567890",
       "reason": "requested_human",
       "context": "Patient has chest pain...",
       "priority": 10,
       "waiting_since": "2025-10-07T14:30:00Z"
     }
   ]
         ↓
7. Human agent clicks "Accept"
   POST /api/handoff/{queue_id}/accept
         ↓
8. Go Backend creates LiveKit room:
   - POST /api/livekit/room/create (internal)
   - Returns room_id, tokens
         ↓
9. Go Backend:
   a) Calls Twilio to initiate call to patient's phone:
      POST https://api.twilio.com/2010-04-01/Accounts/{sid}/Calls
      {
        "To": "+1234567890",
        "From": "{your-twilio-number}",
        "Twiml": "<Response><Dial><Sip>{livekit_sip_uri}</Sip></Dial></Response>"
      }

   b) Sends room URL to human agent (WebSocket or polling)
         ↓
10. Patient's phone rings
         ↓
11. Patient answers → Connected to LiveKit room
         ↓
12. Human agent joins web interface → Connected to same LiveKit room
         ↓
13. They're now on a call! 📞
         ↓
14. All conversation saved:
    POST /api/conversations/{id}/messages
    { sender_type: "human_agent", ... }
```

### Flow 3: Voice Call → Triage → Human if Needed

```
1. Patient calls clinic number
         ↓
2. Twilio Voice webhook → Go Backend
         ↓
3. Go creates conversation:
   POST /api/conversations (internal)
   { channel: "voice", guest_phone: "+1234..." }
         ↓
4. Go creates LiveKit room and connects call
         ↓
5. Go notifies Python Voice Agent:
   POST http://python-agents:5000/agents/voice/call-started
   {
     "conversation_id": "conv-uuid",
     "room_id": "voice-call-123",
     "caller": "+1234567890"
   }
         ↓
6. Python Voice Agent joins room, starts triage
         ↓
7. Agent saves every exchange:
   POST /api/conversations/{id}/messages
   (for each user utterance and agent response)
         ↓
8. If patient says "I need to speak to someone":
   - Agent calls: POST /api/handoff/request
   - Agent says: "Transferring you now..."
   - Agent leaves room
         ↓
9. Human agent accepts handoff
         ↓
10. Human agent joins same LiveKit room
         ↓
11. Patient already in room, now talking to human!
```

---

## Go Backend Implementation

### Services Needed

```go
// 1. Conversation Service
type ConversationService interface {
    CreateConversation(ctx, channel, phone, name, agentType, tenantID) (*Conversation, error)
    SaveMessage(ctx, conversationID, senderType, senderID, text) error
    UpdateConversation(ctx, conversationID, status, intent, summary) error
    GetConversation(ctx, conversationID) (*Conversation, error)
    GetMessages(ctx, conversationID) ([]*Message, error)
    EndConversation(ctx, conversationID) error
}

// 2. Handoff Service
type HandoffService interface {
    RequestHuman(ctx, conversationID, reason, context, priority) (*QueueEntry, error)
    GetQueue(ctx, tenantID) ([]*QueueEntry, error)
    AcceptHandoff(ctx, queueID, humanAgentID) (*LiveKitRoom, error)
    CompleteHandoff(ctx, queueID, notes) error
}

// 3. LiveKit Service (for human calls)
type LiveKitService interface {
    CreateRoom(roomName string) (*Room, error)
    GenerateToken(roomName, identity string, metadata map[string]string) (string, error)
    InitiateCallToPhone(phoneNumber, roomName string) (callSid string, error)
    GetRoomParticipants(roomName string) ([]*Participant, error)
}
```

### Handlers

```go
// Conversation Handler
type ConversationHandler struct {
    conversationService ConversationService
}

func (h *ConversationHandler) CreateConversation(w http.ResponseWriter, r *http.Request) {
    // Validate API key (agents only)
    // Parse request
    // Create conversation
    // Return conversation_id
}

func (h *ConversationHandler) SaveMessage(w http.ResponseWriter, r *http.Request) {
    // Validate API key
    // Save message to database
    // Return success
}

// Handoff Handler
type HandoffHandler struct {
    handoffService HandoffService
    liveKitService LiveKitService
}

func (h *HandoffHandler) RequestHuman(w http.ResponseWriter, r *http.Request) {
    // Create queue entry
    // Notify available human agents (WebSocket/SSE)
    // Return queue position
}

func (h *HandoffHandler) AcceptHandoff(w http.ResponseWriter, r *http.Request) {
    // Human agent accepts
    // Create LiveKit room
    // Call patient's phone (Twilio)
    // Send room URL to human agent
    // Update conversation: transferred_to_human_at, human_agent_id
    // Return room details
}
```

---

## Complete Example: Python Triage Agent Using Go API

```python
# agents/triage_agent.py
import requests
from typing import Dict

class TriageAgent:
    def __init__(self, huduma_api_url: str, api_key: str):
        self.api_url = huduma_api_url
        self.headers = {
            "Authorization": f"Bearer {api_key}",
            "X-Agent-ID": "triage-agent"
        }

    async def handle_whatsapp_message(self, from_phone: str, message_text: str, tenant_id: str):
        # 1. Get or create conversation
        conversation = self.get_or_create_conversation(from_phone, tenant_id)
        conv_id = conversation["id"]

        # 2. Save user's message
        self.save_message(conv_id, "user", from_phone, message_text)

        # 3. Determine response based on conversation state
        state = self.get_conversation_state(conv_id)

        if state["step"] == "initial":
            response = "Hi! I'm the clinic's AI assistant. I'll help assess your symptoms. What's your name?"
            self.update_state(conv_id, {"step": "collect_name"})

        elif state["step"] == "collect_name":
            state["name"] = message_text
            response = f"Thank you {message_text}. What symptoms are you experiencing?"
            self.update_state(conv_id, {"step": "collect_symptoms", "name": message_text})

        elif state["step"] == "collect_symptoms":
            state["symptoms"] = message_text

            # Check if patient wants human
            if "speak to person" in message_text.lower() or "human" in message_text.lower():
                # Transfer to human!
                return await self.transfer_to_human(conv_id, state)

            # Continue triage
            response = "How long have you had these symptoms?"
            self.update_state(conv_id, {"step": "collect_duration"})

        elif state["step"] == "collect_duration":
            # Assess urgency
            urgency = self.assess_urgency(state["symptoms"], message_text)

            if urgency == "emergency":
                response = "⚠️ This sounds urgent. I'm connecting you to a nurse right away."
                return await self.transfer_to_human(conv_id, state, priority=10)

            # Transfer to appointment agent
            response = "Based on your symptoms, I recommend seeing a doctor. Let me check availability..."
            self.transfer_to_appointment_agent(conv_id, state)

        # 4. Save AI response
        self.save_message(conv_id, "ai_agent", "triage_agent", response)

        # 5. Send WhatsApp message
        self.send_whatsapp(from_phone, response)

    def get_or_create_conversation(self, phone: str, tenant_id: str):
        # Check if conversation exists
        resp = requests.get(
            f"{self.api_url}/api/conversations/phone/{phone}",
            headers=self.headers,
            params={"status": "active"}
        )

        if resp.status_code == 200 and resp.json()["data"]:
            return resp.json()["data"][0]

        # Create new conversation
        resp = requests.post(
            f"{self.api_url}/api/conversations",
            json={
                "channel": "whatsapp",
                "guest_phone": phone,
                "current_agent": "triage",
                "tenant_id": tenant_id
            },
            headers=self.headers
        )
        return resp.json()["data"]

    def save_message(self, conv_id: str, sender_type: str, sender_id: str, text: str):
        requests.post(
            f"{self.api_url}/api/conversations/{conv_id}/messages",
            json={
                "sender_type": sender_type,
                "sender_id": sender_id,
                "message_text": text
            },
            headers=self.headers
        )

    async def transfer_to_human(self, conv_id: str, state: Dict, priority: int = 5):
        # Request human handoff
        resp = requests.post(
            f"{self.api_url}/api/handoff/request",
            json={
                "conversation_id": conv_id,
                "guest_phone": state["phone"],
                "guest_name": state.get("name", "Unknown"),
                "reason": "requested_human",
                "context": f"Symptoms: {state.get('symptoms')}",
                "priority": priority,
                "channel": "whatsapp"
            },
            headers=self.headers
        )

        queue_data = resp.json()["data"]

        # Notify patient
        message = f"I'm connecting you with a human agent. "
        message += f"Position in queue: {queue_data['position_in_queue']}. "
        message += f"Estimated wait: {queue_data['estimated_wait_time']} seconds."

        self.save_message(conv_id, "ai_agent", "triage_agent", message)
        self.send_whatsapp(state["phone"], message)

        # Update conversation status
        requests.put(
            f"{self.api_url}/api/conversations/{conv_id}",
            json={"status": "transferred_to_human"},
            headers=self.headers
        )

    def transfer_to_appointment_agent(self, conv_id: str, state: Dict):
        # Update conversation to transfer to appointment agent
        requests.put(
            f"{self.api_url}/api/conversations/{conv_id}",
            json={
                "current_agent": "appointment",
                "intent": "book_appointment",
                "summary": f"Symptoms: {state.get('symptoms')}"
            },
            headers=self.headers
        )

        # Appointment agent will pick up from here
```

### Flow 2: Human Agent Dashboard (Web Interface)

**Frontend calls Go API:**

```typescript
// Get waiting handoffs
async function getWaitingHandoffs() {
  const response = await fetch("/api/handoff/queue", {
    headers: {
      Authorization: `Bearer ${accessToken}`, // Human agent token
    },
  });

  return response.json(); // List of waiting conversations
}

// Accept handoff
async function acceptHandoff(queueId: string) {
  const response = await fetch(`/api/handoff/${queueId}/accept`, {
    method: "POST",
    headers: {
      Authorization: `Bearer ${accessToken}`,
    },
  });

  const result = await response.json();

  // result.data contains:
  // - room_url (LiveKit room for human to join)
  // - conversation_id (to see message history)
  // - guest_info (name, phone, symptoms)

  return result.data;
}

// View conversation history
async function getConversationHistory(conversationId: string) {
  const response = await fetch(
    `/api/conversations/${conversationId}/messages`,
    {
      headers: {
        Authorization: `Bearer ${accessToken}`,
      },
    }
  );

  const result = await response.json();
  return result.data; // Array of all messages
}
```

**Human Agent UI:**

```
┌─────────────────────────────────────────────┐
│  Waiting Handoffs (2)                       │
├─────────────────────────────────────────────┤
│  👤 John Doe (+1234567890)                  │
│  Reason: Requested human                     │
│  Context: Fever 102F, headache 3 days       │
│  Priority: High                              │
│  Waiting: 2 min                              │
│  [Accept Call]  [View Chat History]         │
├─────────────────────────────────────────────┤
│  👤 Jane Smith (+0987654321)                │
│  Reason: Complex question                    │
│  Priority: Medium                            │
│  [Accept Call]                               │
└─────────────────────────────────────────────┘
```

**When human clicks "Accept Call":**

1. Go creates LiveKit room
2. Go calls patient's phone (Twilio → LiveKit SIP)
3. Go gives human agent the room URL
4. Human joins via browser
5. Patient and human connected via LiveKit!

---

## Go Backend Code Structure

### New Packages Needed:

```
internal/
├── handler/
│   ├── conversation_handler.go       # NEW
│   ├── handoff_handler.go           # NEW
│   └── livekit_handler.go           # NEW
├── service/
│   ├── conversation_service.go      # NEW
│   ├── handoff_service.go          # NEW
│   └── livekit_service.go          # NEW
├── repository/
│   ├── conversation_repository.go   # NEW
│   ├── conversation_repository_impl.go
│   ├── handoff_repository.go       # NEW
│   └── handoff_repository_impl.go
└── domain/
    ├── conversation.go              # NEW
    ├── handoff.go                  # NEW
    └── livekit.go                  # NEW
```

### Configuration (add to config.yaml):

```yaml
# Existing config
database:
  url: "..."
jwt:
  secret: "..."

# NEW: Python agents
python_agents:
  base_url: "http://localhost:5000"
  api_key: "agent-api-key-here"

# NEW: LiveKit
livekit:
  url: "wss://livekit.example.com"
  api_key: "your-api-key"
  api_secret: "your-api-secret"

# NEW: Twilio
twilio:
  account_sid: "AC..."
  auth_token: "..."
  phone_number: "+1234567890" # Your clinic number
  whatsapp_number: "whatsapp:+14155238886"
```

---

## Summary: What Go Backend Provides

### For Python Agents (API Key Auth):

1. **Conversation Storage**

   - POST /api/conversations (create)
   - POST /api/conversations/{id}/messages (save each message)
   - PUT /api/conversations/{id} (update status/summary)

2. **Appointment Booking**

   - POST /api/appointments/agent (book appointment)
   - GET /api/appointments/phone/{number} (check existing)

3. **Human Handoff**

   - POST /api/handoff/request (request human)
   - Returns queue position

4. **LiveKit Rooms** (if agent needs to create rooms)
   - POST /api/livekit/room/create

### For Human Agents (JWT Auth):

1. **Queue Dashboard**

   - GET /api/handoff/queue (see waiting patients)
   - POST /api/handoff/{id}/accept (accept handoff)

2. **Conversation History**

   - GET /api/conversations/{id}/messages (see chat history)

3. **Join Call**
   - Receive LiveKit room URL
   - Join via web interface

### Webhooks (No Auth, Validated by Signature):

1. **Twilio**

   - POST /webhooks/twilio/whatsapp → Forward to Python
   - POST /webhooks/twilio/voice → Create LiveKit room

2. **LiveKit**
   - POST /webhooks/livekit → Save recording metadata

---

## Next Steps

Want me to implement this in your Go backend? I'll create:

1. ✅ Database migrations (4 new tables)
2. ✅ Domain models
3. ✅ Repositories
4. ✅ Services
5. ✅ Handlers
6. ✅ Routes
7. ✅ Update main.go

This gives your Python agents everything they need to:

- Record conversations
- Book appointments
- Transfer to humans
- Use LiveKit for calls

**Ready to start?** 🚀

