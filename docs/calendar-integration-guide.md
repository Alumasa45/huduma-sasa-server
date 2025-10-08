# Calendar Integration Guide

## Overview

Integrate appointments with external calendar services (Google Calendar, Microsoft Outlook, Apple Calendar) for automatic synchronization.

## Supported Providers

| Provider              | Protocol              | Difficulty  | Status               |
| --------------------- | --------------------- | ----------- | -------------------- |
| Google Calendar       | OAuth 2.0 + REST API  | ⭐⭐ Medium | Recommended to start |
| Microsoft 365/Outlook | OAuth 2.0 + Graph API | ⭐⭐ Medium | Easy to add          |
| Apple iCloud Calendar | CalDAV                | ⭐⭐⭐ Hard | Complex auth         |
| Generic CalDAV        | CalDAV                | ⭐⭐⭐ Hard | For other providers  |

## How It Works

### Architecture Flow

```
Huduma Appointment Created
         ↓
Check if user has calendar connected
         ↓
    YES → Create event in Google Calendar
         ↓
Event appears in user's calendar
         ↓
User gets Google Calendar reminders
```

### Two-Way Sync (Optional)

```
User creates event in Google Calendar
         ↓
Google sends webhook to your backend
         ↓
Create appointment in Huduma system
         ↓
Both systems stay in sync
```

## Database Schema

```sql
-- User calendar connections
CREATE TABLE calendar_integrations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,

    -- Provider info
    provider VARCHAR(50) NOT NULL, -- 'google', 'microsoft', 'apple', 'caldav'
    provider_user_id VARCHAR(255), -- User's ID on that provider
    email VARCHAR(255), -- Email used for that calendar

    -- OAuth credentials (ENCRYPT THESE!)
    access_token TEXT NOT NULL,
    refresh_token TEXT,
    token_expires_at TIMESTAMPTZ,
    token_type VARCHAR(50) DEFAULT 'Bearer',

    -- Calendar selection
    calendar_id VARCHAR(255), -- Which calendar to sync (user may have multiple)
    calendar_name VARCHAR(255),
    is_primary BOOLEAN DEFAULT false,

    -- Sync settings
    sync_enabled BOOLEAN DEFAULT true,
    sync_direction VARCHAR(50) DEFAULT 'to_calendar',
    -- 'to_calendar' (only push to calendar)
    -- 'from_calendar' (only pull from calendar)
    -- 'both' (two-way sync)

    auto_sync BOOLEAN DEFAULT true,

    -- Sync status
    last_synced_at TIMESTAMPTZ,
    sync_status VARCHAR(50) DEFAULT 'active', -- 'active', 'error', 'disabled'
    last_sync_error TEXT,

    -- Metadata
    scopes TEXT[], -- OAuth scopes granted

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE(user_id, provider, email)
);

CREATE INDEX idx_calendar_integrations_user_id ON calendar_integrations(user_id);
CREATE INDEX idx_calendar_integrations_sync_enabled ON calendar_integrations(sync_enabled);

-- Map appointments to external calendar events
CREATE TABLE calendar_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    appointment_id UUID NOT NULL REFERENCES appointments(id) ON DELETE CASCADE,
    calendar_integration_id UUID NOT NULL REFERENCES calendar_integrations(id) ON DELETE CASCADE,

    -- External event details
    external_event_id VARCHAR(255) NOT NULL, -- Event ID in Google/Outlook
    external_calendar_id VARCHAR(255), -- Which calendar it's in

    -- Sync tracking
    synced_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_synced_at TIMESTAMPTZ,
    sync_hash VARCHAR(64), -- Hash of appointment details to detect changes

    -- Status
    sync_status VARCHAR(50) DEFAULT 'synced', -- 'synced', 'pending', 'error'
    sync_error TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE(appointment_id, calendar_integration_id),
    UNIQUE(external_event_id, calendar_integration_id)
);

CREATE INDEX idx_calendar_events_appointment_id ON calendar_events(appointment_id);
CREATE INDEX idx_calendar_events_external_id ON calendar_events(external_event_id);
```

## Implementation

### 1. Google Calendar Integration

#### Dependencies:

```bash
go get golang.org/x/oauth2
go get golang.org/x/oauth2/google
go get google.golang.org/api/calendar/v3
```

#### Service Interface:

```go
type GoogleCalendarService struct {
    config *oauth2.Config
    repo   CalendarIntegrationRepository
}

func NewGoogleCalendarService(clientID, clientSecret, redirectURL string) *GoogleCalendarService {
    return &GoogleCalendarService{
        config: &oauth2.Config{
            ClientID:     clientID,
            ClientSecret: clientSecret,
            RedirectURL:  redirectURL,
            Scopes: []string{
                calendar.CalendarEventsScope,
                calendar.CalendarReadonlyScope,
            },
            Endpoint: google.Endpoint,
        },
    }
}

// Step 1: Generate OAuth URL
func (s *GoogleCalendarService) GetAuthURL(userID string) string {
    state := generateSecureState(userID) // Store in Redis with 5min expiry
    return s.config.AuthCodeURL(state, oauth2.AccessTypeOffline)
}

// Step 2: Handle OAuth callback
func (s *GoogleCalendarService) HandleCallback(code string, userID string) (*CalendarIntegration, error) {
    ctx := context.Background()

    // Exchange code for token
    token, err := s.config.Exchange(ctx, code)
    if err != nil {
        return nil, err
    }

    // Get user info from Google
    client := s.config.Client(ctx, token)
    srv, _ := calendar.NewService(ctx, option.WithHTTPClient(client))

    calendarList, _ := srv.CalendarList.List().Do()
    primaryCalendar := calendarList.Items[0] // Get primary calendar

    // Save integration
    integration := &CalendarIntegration{
        UserID:        userID,
        Provider:      "google",
        Email:         primaryCalendar.Summary,
        AccessToken:   encrypt(token.AccessToken), // MUST ENCRYPT!
        RefreshToken:  encrypt(token.RefreshToken),
        TokenExpiresAt: token.Expiry,
        CalendarID:    primaryCalendar.Id,
        CalendarName:  primaryCalendar.Summary,
        SyncEnabled:   true,
    }

    s.repo.Create(ctx, integration)
    return integration, nil
}

// Step 3: Create calendar event for appointment
func (s *GoogleCalendarService) CreateEvent(appointment *Appointment, integration *CalendarIntegration) error {
    ctx := context.Background()

    // Check if token expired, refresh if needed
    token := s.getValidToken(integration)

    client := s.config.Client(ctx, token)
    srv, _ := calendar.NewService(ctx, option.WithHTTPClient(client))

    // Build event
    event := &calendar.Event{
        Summary:     fmt.Sprintf("Appointment: %s", appointment.Reason),
        Description: buildEventDescription(appointment),
        Start: &calendar.EventDateTime{
            DateTime: appointment.ScheduledAt.Format(time.RFC3339),
        },
        End: &calendar.EventDateTime{
            DateTime: appointment.EndTime.Format(time.RFC3339),
        },
        Location: appointment.MeetingURL, // Video call link
        Attendees: []*calendar.EventAttendee{
            {Email: appointment.DoctorEmail},
        },
        Reminders: &calendar.EventReminders{
            UseDefault: false,
            Overrides: []*calendar.EventReminder{
                {Method: "email", Minutes: 60},
                {Method: "popup", Minutes: 10},
            },
        },
    }

    // Create in calendar
    createdEvent, err := srv.Events.Insert(integration.CalendarID, event).Do()
    if err != nil {
        return err
    }

    // Save mapping
    s.saveCalendarEvent(appointment.ID, integration.ID, createdEvent.Id)

    return nil
}

// Refresh token helper
func (s *GoogleCalendarService) getValidToken(integration *CalendarIntegration) *oauth2.Token {
    token := &oauth2.Token{
        AccessToken:  decrypt(integration.AccessToken),
        RefreshToken: decrypt(integration.RefreshToken),
        Expiry:       integration.TokenExpiresAt,
    }

    // If expired, refresh
    if token.Expiry.Before(time.Now()) {
        newToken, _ := s.config.TokenSource(context.Background(), token).Token()
        // Update in database
        s.repo.UpdateToken(integration.ID, newToken)
        return newToken
    }

    return token
}
```

### 2. Microsoft Calendar Integration

```go
// Similar to Google, but use Microsoft Graph API
import "github.com/microsoft/microsoft-graph-go"

func (s *MicrosoftCalendarService) CreateEvent(appointment *Appointment) error {
    // Use Graph API endpoint
    // POST https://graph.microsoft.com/v1.0/me/events

    event := &graphmodels.Event{
        Subject: appointment.Reason,
        Start: &graphmodels.DateTimeTimeZone{
            DateTime: appointment.ScheduledAt.Format(time.RFC3339),
            TimeZone: "UTC",
        },
        End: &graphmodels.DateTimeTimeZone{
            DateTime: appointment.EndTime.Format(time.RFC3339),
            TimeZone: "UTC",
        },
        Location: &graphmodels.Location{
            DisplayName: "Video Call",
            LocationUri: appointment.MeetingURL,
        },
    }

    // Create via Graph API
    // ...
}
```

### 3. Webhook Sync (Two-Way Calendar Sync)

**For real-time updates when calendar changes:**

#### Google Calendar Webhooks:

```go
// Register webhook with Google
func (s *GoogleCalendarService) SetupWebhook(integration *CalendarIntegration) error {
    ctx := context.Background()
    token := s.getValidToken(integration)
    client := s.config.Client(ctx, token)
    srv, _ := calendar.NewService(ctx, option.WithHTTPClient(client))

    // Create watch request
    channel := &calendar.Channel{
        Id:      uuid.New().String(),
        Type:    "web_hook",
        Address: "https://your-domain.com/webhooks/google-calendar",
        Token:   generateWebhookToken(),
        Expiration: time.Now().Add(7 * 24 * time.Hour).Unix() * 1000,
    }

    watchResponse, err := srv.Events.Watch(integration.CalendarID, channel).Do()
    // Save channel ID to renew later
    return err
}

// Handle Google Calendar webhook
POST /webhooks/google-calendar
func (h *WebhookHandler) HandleGoogleCalendarWebhook(w http.ResponseWriter, r *http.Request) {
    // Google sends notification when calendar changes
    channelID := r.Header.Get("X-Goog-Channel-ID")
    resourceState := r.Header.Get("X-Goog-Resource-State") // 'exists', 'sync', 'not_exists'

    if resourceState == "exists" {
        // Calendar was updated, sync changes
        go h.syncCalendarChanges(channelID)
    }

    w.WriteHeader(200)
}
```

## API Endpoints

### Connect Calendar

```http
GET /api/calendar/connect/google
```

**Flow:**

1. Frontend calls this endpoint
2. Backend generates OAuth URL with state
3. Redirect user to Google consent screen
4. User approves
5. Google redirects to `/api/calendar/callback/google?code=XXX&state=YYY`
6. Backend exchanges code for tokens
7. Saves to database
8. Redirects user back to app with success message

### Disconnect Calendar

```http
POST /api/calendar/disconnect/{integration_id}
Authorization: Bearer {access_token}
```

**Response:**

```json
{
  "success": true,
  "data": {
    "message": "Calendar disconnected successfully"
  }
}
```

### List Connected Calendars

```http
GET /api/calendar/list
Authorization: Bearer {access_token}
```

**Response:**

```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "provider": "google",
      "email": "doctor@gmail.com",
      "calendar_name": "Primary",
      "sync_enabled": true,
      "last_synced_at": "2025-10-07T14:30:00Z",
      "sync_status": "active"
    }
  ]
}
```

### Manual Sync

```http
POST /api/calendar/sync
Authorization: Bearer {access_token}
```

Triggers immediate sync of all appointments to calendar.

## Frontend Integration Example

```typescript
// Connect calendar
async function connectGoogleCalendar() {
  const response = await fetch("/api/calendar/connect/google");
  const data = await response.json();

  // Redirect to Google OAuth
  window.location.href = data.data.auth_url;
}

// After OAuth callback, user is redirected back
// Your app shows success message

// List connected calendars
async function getConnectedCalendars() {
  const response = await fetch("/api/calendar/list", {
    headers: {
      Authorization: `Bearer ${accessToken}`,
    },
  });

  const result = await response.json();
  return result.data; // Array of calendar integrations
}

// Disconnect
async function disconnectCalendar(integrationId: string) {
  await fetch(`/api/calendar/disconnect/${integrationId}`, {
    method: "POST",
    headers: {
      Authorization: `Bearer ${accessToken}`,
    },
  });
}
```

## Automatic Sync Triggers

### When to Sync to Calendar:

1. **Appointment Created** → Create calendar event
2. **Appointment Rescheduled** → Update calendar event
3. **Appointment Cancelled** → Delete calendar event
4. **Appointment Confirmed** → Update event status

### Implementation:

```go
// In appointment service
func (s *appointmentService) CreateAppointment(ctx context.Context, req *CreateAppointmentRequest) (*Appointment, error) {
    // Create appointment in database
    appointment, err := s.repo.Create(ctx, appointment)
    if err != nil {
        return nil, err
    }

    // Sync to calendar (async)
    go s.syncToCalendar(appointment)

    return appointment, nil
}

func (s *appointmentService) syncToCalendar(appointment *Appointment) {
    // Get all calendar integrations for doctor and patient
    integrations, _ := s.calendarRepo.GetByUserID(appointment.DoctorID)

    for _, integration := range integrations {
        if integration.SyncEnabled {
            // Create event in their calendar
            s.calendarService.CreateEvent(appointment, integration)
        }
    }

    // Do same for patient if they have calendar connected
    patientIntegrations, _ := s.calendarRepo.GetByUserID(appointment.PatientID)
    for _, integration := range patientIntegrations {
        if integration.SyncEnabled {
            s.calendarService.CreateEvent(appointment, integration)
        }
    }
}
```

## Calendar Event Format

### Google Calendar Event Example:

```json
{
  "summary": "Appointment: Annual Checkup",
  "description": "Doctor: Dr. Jane Smith\nReason: Annual checkup\nDuration: 30 minutes\n\nJoin video call: https://huduma.com/room/abc123",
  "start": {
    "dateTime": "2025-10-08T14:00:00Z",
    "timeZone": "America/New_York"
  },
  "end": {
    "dateTime": "2025-10-08T14:30:00Z",
    "timeZone": "America/New_York"
  },
  "attendees": [
    { "email": "doctor@clinic.com" },
    { "email": "patient@gmail.com" }
  ],
  "location": "Video Call",
  "conferenceData": {
    "entryPoints": [
      {
        "entryPointType": "video",
        "uri": "https://huduma.com/room/abc123"
      }
    ]
  },
  "reminders": {
    "useDefault": false,
    "overrides": [
      { "method": "email", "minutes": 60 },
      { "method": "popup", "minutes": 10 }
    ]
  },
  "colorId": "2" // Color code for appointment type
}
```

## Setup Instructions

### Google Calendar API Setup

1. **Go to Google Cloud Console**

   - https://console.cloud.google.com/

2. **Create New Project**

   - Name: "Huduma Calendar Integration"

3. **Enable Google Calendar API**

   - APIs & Services → Library
   - Search "Google Calendar API"
   - Click Enable

4. **Create OAuth Credentials**

   - APIs & Services → Credentials
   - Create Credentials → OAuth 2.0 Client ID
   - Application type: Web application
   - Authorized redirect URIs:
     - `http://localhost:8080/api/calendar/callback/google` (dev)
     - `https://your-domain.com/api/calendar/callback/google` (prod)

5. **Copy Client ID and Secret**
   - Add to your `config.yaml`:
   ```yaml
   calendar:
     google:
       client_id: "123456789.apps.googleusercontent.com"
       client_secret: "your-secret"
       redirect_url: "http://localhost:8080/api/calendar/callback/google"
   ```

### Microsoft Calendar API Setup

1. **Go to Azure Portal**

   - https://portal.azure.com/

2. **Register Application**

   - Azure Active Directory → App registrations → New registration
   - Name: "Huduma Calendar"
   - Supported account types: Multitenant

3. **Configure API Permissions**

   - Add permissions:
     - `Calendars.ReadWrite`
     - `User.Read`

4. **Create Client Secret**

   - Certificates & secrets → New client secret
   - Copy value immediately!

5. **Add Redirect URI**

   - Authentication → Add platform → Web
   - Redirect URI: `http://localhost:8080/api/calendar/callback/microsoft`

6. **Add to config:**
   ```yaml
   calendar:
     microsoft:
       client_id: "your-app-id"
       client_secret: "your-client-secret"
       tenant_id: "common"
       redirect_url: "http://localhost:8080/api/calendar/callback/microsoft"
   ```

## Security Considerations

### ⚠️ Critical: Encrypt Tokens!

OAuth tokens must be encrypted before storing in database:

```go
import "crypto/aes"

func encryptToken(token string) string {
    // Use AES-256-GCM encryption
    // Store encryption key in environment variable
    // Never commit encryption key to git!
    cipher := createCipher(os.Getenv("ENCRYPTION_KEY"))
    encrypted := cipher.Encrypt(token)
    return base64.StdEncoding.EncodeToString(encrypted)
}

func decryptToken(encrypted string) string {
    cipher := createCipher(os.Getenv("ENCRYPTION_KEY"))
    data, _ := base64.StdEncoding.DecodeString(encrypted)
    return cipher.Decrypt(data)
}
```

### OAuth State Validation

```go
// Prevent CSRF attacks
func generateState(userID string) string {
    data := fmt.Sprintf("%s:%d:%s", userID, time.Now().Unix(), randomString())
    return base64.StdEncoding.EncodeToString([]byte(data))
}

func validateState(state string, expectedUserID string) bool {
    decoded, _ := base64.StdEncoding.DecodeString(state)
    parts := strings.Split(string(decoded), ":")

    // Verify user ID matches
    if parts[0] != expectedUserID {
        return false
    }

    // Verify not expired (5 minutes)
    timestamp, _ := strconv.ParseInt(parts[1], 10, 64)
    if time.Now().Unix() - timestamp > 300 {
        return false
    }

    return true
}
```

## Benefits of Calendar Integration

### For Doctors:

✅ See all appointments in their existing calendar app  
✅ Mobile notifications from Google/Apple/Microsoft  
✅ Easy to check availability  
✅ Can block time in personal calendar  
✅ Share schedule with assistants

### For Patients:

✅ Add appointment to personal calendar with one click  
✅ Get reminders they already use  
✅ See video call link in calendar  
✅ Less likely to miss appointments

### For Your Platform:

✅ Reduces no-shows (more reminders)  
✅ Professional integration  
✅ Better user experience  
✅ Competitive with Cal.com

## Implementation Phases

### Phase 1: Google Calendar (Week 1)

- OAuth flow
- One-way sync (to Google)
- Basic event creation
- Test with doctors

### Phase 2: Event Management (Week 2)

- Update events on reschedule
- Delete events on cancellation
- Handle token refresh
- Error handling

### Phase 3: Microsoft Support (Week 3)

- Add Microsoft OAuth
- Microsoft Graph API
- Support both providers

### Phase 4: Two-Way Sync (Week 4)

- Google webhooks
- Sync calendar changes back
- Conflict resolution
- Full bidirectional sync

## Testing

### Test Calendar Integration:

1. **Connect Calendar**

   ```http
   GET /api/calendar/connect/google
   ```

   → Redirects to Google
   → Approve access
   → Redirects back

2. **Verify Connection**

   ```http
   GET /api/calendar/list
   ```

   Should show connected calendar

3. **Create Appointment**

   ```http
   POST /api/appointments
   {
     "doctor_id": "...",
     "scheduled_at": "2025-10-08T14:00:00Z",
     ...
   }
   ```

4. **Check Google Calendar**

   - Open Google Calendar
   - Event should appear automatically!

5. **Cancel Appointment**

   ```http
   DELETE /api/appointments/{id}
   ```

6. **Check Google Calendar Again**
   - Event should be deleted!

## Troubleshooting

### Token Expired

**Symptom:** Calendar sync fails  
**Solution:** Use refresh token to get new access token automatically

### Permission Denied

**Symptom:** Can't create events  
**Solution:** Check OAuth scopes include `calendar.events` scope

### Webhook Not Received

**Symptom:** Calendar changes don't sync back  
**Solution:**

- Verify webhook URL is publicly accessible (use ngrok for local dev)
- Check Google Cloud Console → Push Notifications

## Alternative: .ics File Export

If OAuth is too complex initially, you can provide **downloadable .ics files:**

```go
func GenerateICSFile(appointment *Appointment) string {
    ics := fmt.Sprintf(`BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//Huduma//Appointment//EN
BEGIN:VEVENT
UID:%s
DTSTAMP:%s
DTSTART:%s
DTEND:%s
SUMMARY:%s
DESCRIPTION:%s
LOCATION:%s
END:VEVENT
END:VCALENDAR`,
        appointment.ID,
        time.Now().Format("20060102T150405Z"),
        appointment.ScheduledAt.Format("20060102T150405Z"),
        appointment.EndTime.Format("20060102T150405Z"),
        "Appointment: " + appointment.Reason,
        fmt.Sprintf("Dr. %s\n%s", appointment.DoctorName, appointment.MeetingURL),
        "Video Call",
    )

    return ics
}
```

**Endpoint:**

```
GET /api/appointments/{id}/calendar.ics
```

Users can download and import into any calendar app!

## Summary

**Calendar integration is definitely possible and recommended!**

**Start Simple:**

1. Begin with Google Calendar (most users)
2. One-way sync (push to calendar)
3. Add two-way sync later if needed

**Full Integration:**

- Supports Google, Microsoft, Apple
- Automatic sync
- Webhook-based updates
- Professional user experience

Ready to add this to the implementation plan? 🗓️
