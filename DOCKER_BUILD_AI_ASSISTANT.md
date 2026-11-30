# Building & Testing the AI Assistant

## Quick Start

### 1. Set the API Keys

Easiest: open **Settings > AI Assistant**, paste a Claude or DeepSeek key, and click Save Key. Keys saved there take priority over `.env` and can be changed without a restart.

Or set them in the `.env` file in the phishclub root:

```bash
# Claude API (recommended for better Phishing Club context)
CLAUDE_API_KEY=sk-ant-...

# Or Deepseek (cheaper alternative)
DEEPSEEK_API_KEY=sk-...
```

### 2. Rebuild Docker Containers

```bash
cd /path/to/phishclub

# Stop existing containers
docker-compose down

# Rebuild frontend and backend
docker-compose build frontend backend

# Start the stack
docker-compose up -d
```

### 3. Access Phishing Club

```
https://localhost:8003
```

Admin dashboard will show the purple chat button in the bottom-right corner.

### 4. Test the AI Assistant

1. **Login** to Phishing Club admin
2. **Click the purple chat button** (bottom-right)
3. **Switch models** using the dropdown (Claude ↔ Deepseek)
4. **Ask questions** like:
   - "How do I set up a reverse proxy phishing campaign?"
   - "What's the difference between proxy and landing page capture?"
   - "How do I schedule a campaign to run only during business hours?"

## Troubleshooting

### "AI API key not configured"
- Add the key in **Settings > AI Assistant**, or set `CLAUDE_API_KEY` or `DEEPSEEK_API_KEY` in the `.env` file

### Chat widget not appearing
- Make sure you're logged in (the widget only shows for authenticated users)
- Check browser console for errors (F12 → Console tab)
- Verify frontend rebuild succeeded: `docker-compose logs frontend`

### AI returns empty responses
- Check backend logs: `docker-compose logs backend`
- Verify API key is valid and has credits remaining
- Confirm internet connection (APIs are called from container)

## Docker Make Commands

```bash
# Full rebuild
make up

# Backend only rebuild
make backend-build

# Frontend only rebuild  
make frontend-build

# View logs
make logs

# Stop everything
make down
```

## Notes

- The AI Assistant is **context-aware** — it knows which page you're on
- System prompt emphasizes **authorized testing only** and legal/ethical use
- Conversation history is stored client-side (cleared when you close the chat)
- API requests are made directly from the backend to Claude/Deepseek
