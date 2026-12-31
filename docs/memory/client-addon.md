# Client add-on (in-game panel)

Status: prototype. Reading the logged-in character works (checked in game);
the "Tự Động" panel runs newbie and main quests, including hunting and collecting, and has a pet-catching tab.

## Use

- Build: `go build -o bin/swfpatch.exe ./cmd/swfpatch`, then run `bin/swfpatch.exe` from the repo root.
- Play: open `http://localhost:8888/s/sv/AutoLoader.swf?isExpand=true` in the projector.
- Original client is unchanged: `.../s/sv/GameLoaders.swf?isExpand=true`.
- nginx caches open files for 60 s, so a rebuild takes up to a minute to be served.
- Panel only: `bin/swfpatch.exe -module`; a logged-in game reloads it without restarting.
- `trace` output: set `TraceOutputFileEnable=1` in `~/mm.cfg`; read `%APPDATA%/Macromedia/Flash Player/Logs/flashlog.txt`.

## Layout

- `client-addon/src/AutoBoot.as`: stable loader, `extends GameLoader`; reloads the panel named in `auto/version.txt`.
- `client-addon/src/panel/Panel.as`: reloadable module (UI), `start(core, gameDomain)` and `dispose()`.
- `client-addon/src/panel/QuestRunner.as`: quest automation loop.
- `QuestPage.as`, `CatchPage.as`: the two side tabs; `Widgets.as`: shared controls.
- `PetCatcher.as`: catching loop; `PetPicker.as`: searchable list.
- `client-addon/stub/GameLoader.as`: compile-time stub only.
- `cmd/swfpatch`: compiles the add-on and writes `frontend/s/sv/AutoLoader.swf` (generated).

## Why a patched copy

- `GameLoader/init` reads `stage`, so loading `GameLoaders.swf` from a wrapper with `Loader` fails.
- Subclassing keeps the game as the root SWF, so its display tree is unchanged.
- The decompiled `.as` files under `docs/client` cannot rebuild the client and are not edited.

## Access to game state

- `com.qeedoo.game.system.Core` is taken from the `applicationDomain` of a `com.qeedoo.*` object on stage, then `getInstance()`.
- Player: `Core.getInstance().player` (`name`, `level`, `currentHp`, `hpMax`).
- `super()` is wrapped in `try`: something constructs the root class a second time without a stage.

## Toolchain (outside the repo)

- Java 8: `scoop install temurin8-jdk`.
- Apache Flex SDK 4.16.1 in `~/tools/flex`.
- `playerglobal.swc` 30.0 from the third-party mirror `nexussays/playerglobal`, at `frameworks/libs/player/30.0/`.

## Quest automation

- State: `initQuestManager` gives active quests (`st` 103 taken, 104 can finish). Next quest: templates of type 1/2 passing `core.player.canTakeQuest`.
- Call RPCs as the client does: `remote.takeQuest(id, npc)`; `remote.call("finishQuest", responder, {i, s, n})` with the reply passed to `PANEL_QUEST.onFinishQuest`, or the tracker keeps the finished quest.
- Same map: `player.closeTo(x, y)`. Other map, option off: `LinkEventUtil.linkHandler` with `L_N|npcId|name`; the game asks to buy a Tiêu Diêu Phù, the add-on asks once and stops.
- Other map, option "Tự dùng Tiêu Diêu Phù" on (default off): `remote.useTransport(mapId, true)`. The server uses a charm from the bag, else charges 3 gold, and lands on the map safe point. Checked: two teleports, then the walk to the NPC.
- Live HP is `player.currentHp` / `player.hpMax`.
- Server calls log `onIcl`, `onUpdateAchieve`, `onUpdateSafeBattleMid` argument errors in the debug player.

## Hunting and combat

- Files: `client-addon/src/panel/Hunter.as` (travel, then walk back and forth) and `AutoBattle.as` (turns on the game's auto battle).
- For an unfinished quest the add-on calls `autoHuntSpot(questId)`, which returns `{flag, mapId, mapName, monster, level}`.
- Server: `internal/application/quest/hunt.go` picks a monster that satisfies an open kill or drop objective (no safe maps, no bosses, at most 5 levels above the player; current map first, then lowest level).
- `{flag:false}` means no monster helps (talk, delivery, pet tasks); the add-on stops for manual play.
- Encounters happen only while walking. The hunt gives up after 60 ticks without a battle.
- Checked in game: quest 30 (collect 3 items) hunted, collected and turned in.

## Quest bosses and order

- A kill target with no random encounter can be a battle NPC (type 10, 19 or 20 with the quest id in `sub_type`). `autoHuntSpot` then returns `{flag, npcId, monster}` (`internal/application/quest/hunt_boss.go`); the add-on walks to it and calls `clickNpc`. Checked: quest 170.
- Order: turn in, then finish accepted quests that have a monster or boss, then take new ones.
- Quests 175 and 177 require letters (items 523, 525) that no loot, award or `start_grant_item` provides.

- Quests whose NPC hands over a letter on accept need an entry in `questStartItemGrants` (`handlers/quest/lifecycle.go`) or `start_grant_item`. Added 19 (item 430) and 180 (item 531). Many other type 1/2 quests may lack one.

## Stop conditions

- Dead, HP below the threshold (default 40%), or fewer free bag slots than the threshold (default 2, `player.getEmptyBagSlotNum()`). HP and bag stops checked in game.
- The bag check matters: the server completes a quest with a full bag and drops the reward item (`Failed to add reward item ... inventory full`).
- The same take or turn-in is tried 3 times, then the add-on stops.
- A turned-in quest is not picked again in the same run: the client can still report it as takeable.

## Pet catching

- `autoPetList` returns `{pets, needs, blocked}`: catchable roaming pets with one map each, pets that active quests ask for, and asked pets that no map offers (`internal/application/quest/pets.go`).
- Tab "Bắt pet": pick from "Từ nhiệm vụ" or "Danh sách", or type a name (accent-insensitive search; with a Vietnamese IME the list updates once the text is committed). A picked pet matches its name exactly; typed text matches as a substring and accepts several names separated by commas.
- In battle: catch the target for at most the set tries, then attack; the player's pet defends while catching.
- Stops on: count reached, pet slots full, HP threshold, death. Starting it stops the quest tab, and the reverse.
- Server rules: `catchable == 1`, pet level at most player + 5, rate about 20% at full HP rising to 85% as HP drops.
- Checked in game: list, search, selection, quest message, stop on full pet slots. Not checked: a real catch in battle, the pet defending, teleport to the pet's map.
- Quest 2570 asks for pet "Nấm" (creature 81, not catchable). Its text says to fuse 5 white ones, but `FusePets` keeps the main pet's template, so fusing does not produce creature 81.

## Click to fill a slot

- `SlotPicker.as`: clicking an empty "Pet" or "Yếu quyết" slot on the pet skill tab lists matching pets or skill books; picking sets `slotData`, `type`, `giid`, `stackNum` on the slot, as a drop would. Bag contents come from `core.data.sList`.
- Checked in game: both lists and both picks. Learning itself was not pressed.
- Class books ("Yếu Quyết Hệ ...") have `skill_id = 0`; the server picks a random learnable skill from the names in the description, always succeeding (`internal/application/pet/skill_book_lists.go`). BOSS books list no skills and still fail.
- Four tests in `internal/application/pet` (stat recalculation) fail with or without this change.

## Screen layout

- The stage is 1050x685 with `showAll`, but the game's Flex application stays 900x570, so the HUD bunches up top-left in the projector.
- Under `showAll`, `stageWidth` reports the window size while the picture is also scaled, so a maximized window clipped popups that the client centres on `stageWidth` (pet rename).
- `ScreenFit.as` switches the stage to `noScale`/top-left and resizes the application, `StageContainer` and `UIContainer` to the stage (12 px bottom margin) whenever the window size changes. Checked: pet rename popup visible when maximized.
- A window larger than the map shows black beside it.
- `GameLoader` calls the game's `setExpand(isExpand)`; the game SWF is encrypted (`BUS` header), so its code was not read.
- The fix applies after login, not on the login screen.
- `MenuButton.as` adds "Tự Động" under "Bay" in `MiniMapCanvas` (same button class and style as `flyBtn`); `dispose()` removes it.
- Reloading the panel module stops a running automation.
- A module whose `start` throws stays on stage, because `AutoBoot` records it only afterwards; the panel removes such leftovers.

## Open gaps

- Monster choice uses only the level limit; a weak character can still lose HP faster than it heals.
- Of the reference panel's tabs, only quests and pet catching exist.
