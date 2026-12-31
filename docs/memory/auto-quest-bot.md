# Auto quest bot (`cmd/autoquest`)

Added 2026-12-31. Windows only. An external tool: it reads pixels of the Flash projector and clicks; no server or client change.

- Build `go build -o bin/autoquest.exe ./cmd/autoquest`, run with the game logged in; `-image shot.png` prints the decision for a saved screenshot.
- Loop: follow the tracker link (the client auto-walks) -> talk -> finish / accept -> repeat.
- Stops when the mouse moves, when an action repeats without effect, or when there is nothing to do. Clicks only while the game window is focused.
- Verified live once: walked to the NPC and finished a delivery quest.
- Reference crops in `cmd/autoquest/templates/` match a 1575x1027 client area; resizing or DPI changes need new crops.
- Not handled yet: monster-kill quests (battle screen never observed), reward-choice dialogs, taking a new quest when nothing is tracked and no bubble is on screen.
