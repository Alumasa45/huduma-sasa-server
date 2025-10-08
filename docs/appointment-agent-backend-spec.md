# Go Backend for Appointment Agent - Simple Implementation

## Scope

**ONE agent only:** Appointment Agent (books appointments via WhatsApp/Voice)

**What we're building:**
1. ✅ Store conversations with appointment agent
2. ✅ Book appointments (guest users via phone number)
3. ✅ List available doctors
4. ✅ Check available time slots

**NOT building yet:**
- ❌ Triage agent
- ❌ Support agent  
- ❌ Human handoff
- ❌ Calendar integration
- ❌ Video consultations
- ❌ AI transcription

---

## Database Schema (3 Tables Only!)

### 1. Conversations Table

```sql
CREATE TABLE conversations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    
    -- Guest user (no registration required)
    guest_phone VARCHAR(50) NOT NULL,
    guest_name VARCHAR(255),
    guest_email VARCHAR(255),
    
    -- Channel
    channel VARCHAR(50) NOT NULL, -- 'whatsapp', 'voice'
    
    -- Status
    status VARCHAR(50) NOT NULL DEFAULT 'active', -- 'active', 'completed'
    
    -- Outcome
    appointment_booked BOOLEAN DEFAULT false,
    appointment_id UUID, -- Will reference appointments table
    
    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ended_at TIMESTAMPTZ,
    
    UNIQUE(guest_phone, tenant_id, status) -- One active conversation per phone per tenant
);

CREATE INDEX idx_conversations_phone ON conversations(guest_phone);
CREATE INDEX idx_conversations_status ON conversations(status);
```

### 2. Conversation Messages Table

```sql
CREATE TABLE conversation_messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id UUID NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    
    -- Who sent it
    sender_type VARCHAR(50) NOT NULL, -- 'guest', 'agent'
    message_text TEXT NOT NULL,
    
    -- When
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_messages_conversation ON conversation_messages(conversation_id);
```

### 3. Appointments Table (Simplified)

```sql
CREATE TABLE appointments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    conversation_id UUID REFERENCES conversations(id),
    
    -- Doctor (must be registered user)
    doctor_id UUID NOT NULL REFERENCES users(id),
    
    -- Patient (guest - just phone number)
    guest_phone VARCHAR(50) NOT NULL,
    guest_name VARCHAR(255),
    guest_email VARCHAR(255),
    
    -- Schedule
    scheduled_at TIMESTAMPTZ NOT NULL,
    duration INT NOT NULL DEFAULT 30,
    
    -- Details
    reason TEXT,
    
    -- Status
    status VARCHAR(50) NOT NULL DEFAULT 'scheduled',
    
    -- Metadata
    created_by VARCHAR(50) DEFAULT 'appointment_agent',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_appointments_doctor ON appointments(doctor_id);
CREATE INDEX idx_appointments_guest_phone ON appointments(guest_phone);
CREATE INDEX idx_appointments_scheduled ON appointments(scheduled_at);
```

---

## API Endpoints (For Appointment Agent)

### 1. Conversations

```
POST   /api/agent/conversations           - Start conversation
POST   /api/agent/conversations/{id}/messages - Save message
GET    /api/agent/conversations/phone/{number} - Get active conversation by phone
PUT    /api/agent/conversations/{id}/complete - End conversation
```

### 2. Doctors

```
GET    /api/agent/doctors                 - List available doctors
GET    /api/agent/doctors/{id}            - Get doctor details
```

### 3. Appointments

```
POST   /api/agent/appointments            - Book appointment (guest)
GET    /api/agent/appointments/phone/{number} - Get appointments by phone
```

---

## Request/Response Examples

### Start Conversation

```http
POST /api/agent/conversations
Authorization: Bearer {API_KEY}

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
    "conversation_id": "conv-uuid",
    "status": "active"
  }
}
```

### Save Message

```http
POST /api/agent/conversations/{conv_id}/messages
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
    "message_id": "msg-uuid"
  }
}
```

### List Doctors

```http
GET /api/agent/doctors?tenant_id={tenant_id}
Authorization: Bearer {API_KEY}
```

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "id": "doctor-uuid",
      "first_name": "Jane",
      "last_name": "Smith",
      "email": "jane@clinic.com"
    }
  ]
}
```

### Book Appointment

```http
POST /api/agent/appointments
Authorization: Bearer {API_KEY}

{
  "conversation_id": "conv-uuid",
  "guest_phone": "+1234567890",
  "guest_name": "John Doe",
  "guest_email": "john@example.com",
  "doctor_id": "doctor-uuid",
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
    "scheduled_at": "2025-10-08T14:00:00Z",
    "doctor_name": "Dr. Jane Smith",
    "confirmation_message": "Your appointment is confirmed for Oct 8 at 2:00 PM with Dr. Jane Smith"
  }
}
```

---

## Python Appointment Agent Example

```python
# Simple appointment agent
class AppointmentAgent:
    def __init__(self, api_url: str, api_key: str):
        self.api = HudumaAPI(api_url, api_key)
        self.states = {}  # conversation_id → state
    
    async def handle_message(self, phone: str, message: str, tenant_id: str):
        # 1. Get or create conversation
        conv = self.api.get_or_create_conversation(phone, "whatsapp", tenant_id)
        conv_id = conv["conversation_id"]
        
        # 2. Save user message
        self.api.save_message(conv_id, "guest", message)
        
        # 3. Get conversation state
        state = self.states.get(conv_id, {"step": "greeting"})
        
        # 4. Generate response based on state
        if state["step"] == "greeting":
            response = "Hi! I can help you book an appointment. What's your name?"
            state["step"] = "get_name"
        
        elif state["step"] == "get_name":
            state["name"] = message
            response = f"Thanks {message}! Which doctor would you like to see?"
            doctors = self.api.get_doctors(tenant_id)
            for i, doc in enumerate(doctors, 1):
                response += f"\n{i}. Dr. {doc['first_name']} {doc['last_name']}"
            state["step"] = "select_doctor"
            state["doctors"] = doctors
        
        elif state["step"] == "select_doctor":
            idx = int(message) - 1
            doctor = state["doctors"][idx]
            state["doctor_id"] = doctor["id"]
            response = f"Great! When would you like to see Dr. {doctor['last_name']}? (e.g., 'tomorrow at 2pm')"
            state["step"] = "select_time"
        
        elif state["step"] == "select_time":
            # Parse time (use dateparser library)
            scheduled_at = parse_datetime(message)
            state["scheduled_at"] = scheduled_at.isoformat()
            response = "What's the reason for your visit?"
            state["step"] = "get_reason"
        
        elif state["step"] == "get_reason":
            # Book appointment!
            appointment = self.api.book_appointment(
                conversation_id=conv_id,
                guest_phone=phone,
                guest_name=state["name"],
                doctor_id=state["doctor_id"],
                scheduled_at=state["scheduled_at"],
                reason=message,
                tenant_id=tenant_id
            )
            
            response = f"✅ Appointment confirmed!\n"
            response += f"Dr. {appointment['doctor_name']}\n"
            response += f"{format_datetime(appointment['scheduled_at'])}\n"
            response += "You'll receive a reminder before your appointment."
            
            state["step"] = "completed"
            
            # Mark conversation as completed
            self.api.complete_conversation(conv_id, appointment["appointment_id"])
        
        # 5. Save agent response
        self.api.save_message(conv_id, "agent", response)
        
        # 6. Update state
        self.states[conv_id] = state
        
        # 7. Send WhatsApp
        self.send_whatsapp(phone, response)
```

---

## Implementation Tasks

### Phase 1: Database (Day 1)

1. Create migrations for 3 tables
2. Run migrations
3. Generate sqlc code

### Phase 2: Domain & Repository (Day 1)

1. Create domain models:
   - `Conversation`
   - `ConversationMessage`
   - `Appointment` (updated)

2. Create repositories:
   - `ConversationRepository`
   - `AppointmentRepository` (update existing)

### Phase 3: Services (Day 2)

1. `ConversationService` - Manage conversations
2. `AppointmentService` (update) - Support guest booking

### Phase 4: Handlers (Day 2)

1. `AgentHandler` - All agent endpoints
2. Update existing handlers if needed

### Phase 5: Testing (Day 3)

1. Create Postman collection for agent endpoints
2. Test with mock Python requests
3. Integrate with real Python agent

---

## Makefile Commands

Add to your Makefile:

```makefile
# Create API key for agents
create-agent-key:
	@echo "Creating API key for appointment agent..."
	# SQL to insert API key or call API
```

---

## Next Steps

Want me to start implementing? I'll create:

1. ✅ 3 migration files
2. ✅ 3 domain models
3. ✅ 2 repositories
4. ✅ 2 services
5. ✅ 1 handler (agent_handler.go)
6. ✅ Routes
7. ✅ Update main.go
8. ✅ Postman collection for testing

**This is focused and simple - just what your appointment agent needs!**

Ready to start? 🚀


