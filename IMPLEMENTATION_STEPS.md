# Phishing Club AI Assistant - Implementation Roadmap

## Status: Scaffold Complete ✅

The AI Assistant framework is **fully working**:
- ✅ Chat UI with floating widget (bottom-right, purple button)
- ✅ AI understands natural language commands
- ✅ Actions are extracted and executed
- ✅ Execute buttons appear in chat
- ✅ All 11 actions have handler placeholders

**Current State:** Actions return mock responses with `"status": "pending_implementation"`

---

## Phase 1: Core Service Integration (PRIORITY)

### 1.1 Create Campaign
**File:** `backend/controller/aiassistant_actions.go` → `handleCreateCampaign()`
**What it does:** User says "Create a campaign called test" → AI creates it in database

**Implementation Steps:**
- [ ] Understand Campaign.Create() method signature (Campaign service)
- [ ] Add context parameter from gin.Context
- [ ] Call a.CampaignSvc.Create() with campaign name
- [ ] Return campaign ID from response
- [ ] Remove "pending_implementation" status

**Service:** `a.CampaignSvc` (type: `*service.Campaign`)
**Location:** `backend/service/campaign.go`
**Test Command:** "Create a campaign called demo"

---

### 1.2 Add Recipients
**File:** `backend/controller/aiassistant_actions.go` → `handleAddRecipients()`
**What it does:** User says "Add recipients to campaign X" → adds emails to campaign

**Implementation Steps:**
- [ ] Get campaign_id from params
- [ ] Get recipients array from params
- [ ] Parse email addresses
- [ ] Call a.RecipientSvc to add to campaign
- [ ] Return count of added recipients
- [ ] Remove "pending_implementation" status

**Service:** `a.RecipientSvc` (type: `*service.Recipient`)
**Location:** `backend/service/recipient.go`
**Test Command:** "Add email1@test.com and email2@test.com to campaign X"

---

### 1.3 Create Domain
**File:** `backend/controller/aiassistant_actions.go` → `handleCreateDomain()`
**What it does:** User says "Create domain test.com" → adds domain for phishing

**Implementation Steps:**
- [ ] Get domain parameter
- [ ] Validate domain format
- [ ] Call a.DomainSvc.Create()
- [ ] Return domain ID
- [ ] Remove "pending_implementation" status

**Service:** `a.DomainSvc` (type: `*service.Domain`)
**Location:** `backend/service/domain.go`
**Test Command:** "Create domain test.com"

---

### 1.4 Launch Campaign
**File:** `backend/controller/aiassistant_actions.go` → `handleLaunchCampaign()`
**What it does:** User says "Launch campaign X" → starts the campaign/sends emails

**Implementation Steps:**
- [ ] Get campaign_id from params
- [ ] Validate campaign exists
- [ ] Call a.CampaignSvc.Start() or similar
- [ ] Return launch confirmation
- [ ] Remove "pending_implementation" status

**Service:** `a.CampaignSvc` (type: `*service.Campaign`)
**Location:** `backend/service/campaign.go`
**Test Command:** "Launch campaign X"

---

## Phase 2: Supporting Actions (SECONDARY)

### 2.1 Get Campaign Link
**File:** `backend/controller/aiassistant_actions.go` → `handleGetCampaignLink()`
**What it does:** Generate shareable phishing link for campaign

**Implementation Steps:**
- [ ] Get campaign_id
- [ ] Query campaign from repository
- [ ] Generate unique lure code/link
- [ ] Return full URL
- [ ] Remove "pending_implementation" status

**Repository:** Use `repositories.Campaign` to fetch campaign
**Test Command:** "Generate link for campaign X"

---

### 2.2 Get Campaign Results
**File:** `backend/controller/aiassistant_actions.go` → `handleGetCampaignResults()`
**What it does:** Show campaign metrics (sent, opened, clicked, submitted, reported)

**Implementation Steps:**
- [ ] Get campaign_id
- [ ] Query campaign recipient events
- [ ] Calculate stats (sent, opened, clicked, submitted, reported)
- [ ] Return metrics
- [ ] Remove "pending_implementation" status

**Repository:** Use `repositories.CampaignRecipient` for events
**Test Command:** "Show results for campaign X"

---

### 2.3 Create Landing Page
**File:** `backend/controller/aiassistant_actions.go` → `handleCreatePage()`
**What it does:** Create a credential capture landing page

**Implementation Steps:**
- [ ] Get page name from params
- [ ] Get page content/template if provided
- [ ] Call a.PageSvc.Create()
- [ ] Return page ID
- [ ] Remove "pending_implementation" status

**Service:** `a.PageSvc` (type: `*service.Page`)
**Location:** `backend/service/page.go`
**Test Command:** "Create landing page called login-clone"

---

### 2.4 Configure Proxy
**File:** `backend/controller/aiassistant_actions.go` → `handleConfigureProxy()`
**What it does:** Set up reverse proxy for campaign (AiTM/session hijacking)

**Implementation Steps:**
- [ ] Get campaign_id and target_domain
- [ ] Validate target domain
- [ ] Call a.ProxySvc.Configure() 
- [ ] Return proxy config
- [ ] Remove "pending_implementation" status

**Service:** `a.ProxySvc` (type: `*service.Proxy`)
**Location:** `backend/service/proxy.go`
**Test Command:** "Configure proxy to mirror techgod.space for campaign X"

---

## Phase 3: List/Query Actions (TERTIARY)

### 3.1 List Domains
**File:** `backend/controller/aiassistant_actions.go` → `handleListDomains()`
**What it does:** Show all configured domains

**Implementation Steps:**
- [ ] Call a.DomainSvc to list domains
- [ ] Return domain list
- [ ] Remove "pending_implementation" status

**Test Command:** "Show all domains"

---

### 3.2 List Campaigns
**File:** `backend/controller/aiassistant_actions.go` → `handleListCampaigns()`
**What it does:** Show all campaigns

**Implementation Steps:**
- [ ] Call a.CampaignSvc to list campaigns
- [ ] Return campaign list
- [ ] Remove "pending_implementation" status

**Test Command:** "List all campaigns"

---

### 3.3 List Pages
**File:** `backend/controller/aiassistant_actions.go` → `handleListPages()`
**What it does:** Show all landing pages

**Implementation Steps:**
- [ ] Call a.PageSvc to list pages
- [ ] Return page list
- [ ] Remove "pending_implementation" status

**Test Command:** "Show all landing pages"

---

## Implementation Order (Recommended)

**Week 1 (Core):**
1. Create Campaign (dependency for others)
2. Add Recipients (uses campaign from #1)
3. Create Domain (useful for setup)
4. Launch Campaign (uses campaign from #1)

**Week 2 (Supporting):**
5. Get Campaign Link
6. Get Campaign Results
7. Create Landing Page
8. Configure Proxy

**Week 3 (Lists):**
9. List Domains
10. List Campaigns
11. List Pages

---

## Testing Strategy

After implementing each action:

1. **Rebuild Docker:**
   ```bash
   sh /mnt/c/Users/presh/Downloads/phishclub/lab-config/rebuild-stack.sh
   ```

2. **Wait 60 seconds** for backend compile

3. **Test in AI Chat:**
   - Ask AI to execute the action
   - Click "Execute" button
   - Check response for success/error
   - Verify data appears in Phishing Club admin

4. **Report:**
   - ✅ Success → move to next action
   - ❌ Error → paste error message and I'll fix

---

## Files to Modify

**Primary:**
- `backend/controller/aiassistant_actions.go` (all handlers)

**Updated but stable:**
- `backend/controller/aiassistant.go` (service fields added ✅)
- `backend/app/controllers.go` (services injected ✅)
- `frontend/src/lib/components/AIAssistant.svelte` (action execution ✅)

---

## Context/Resources

**AI Assistant Structure:**
- Routes: `/api/ai-assistant` (chat) + `/api/ai-assistant/action` (execute)
- Middleware: `SessionHandler` (requires login)
- Effort: Low → Medium (depends on service complexity)

**Service Access Pattern:**
```go
// Example: how to call a service
result, err := a.CampaignSvc.Create(c, campaignName)
```

---

## Notes

- All 11 actions are **scaffolded and callable**
- Current responses have `"status": "pending_implementation"` as placeholder
- Backend is **stable and compiling** ✅
- Frontend is **fully functional** ✅
- Ready to implement services incrementally without breaking existing features

---

## Next Steps

1. Choose implementation order (see "Implementation Order" above)
2. Start with Phase 1 (4 core actions)
3. Test after each implementation
4. Report any service method errors → I'll debug and fix
5. Move to Phase 2, then Phase 3

---

**Last Updated:** 2026-11-29
**Status:** Scaffold Complete, Services Pending
**Maintainer:** Claude + User
