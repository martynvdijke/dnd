# Telegram bot

Villum can link to a Telegram bot that delivers recaps, handles campaign
queries in group chats and accepts media uploads. This guide covers linking,
the command set, campaign chat binding, delivery modes, media handling,
throttling and troubleshooting.

## Linking an account

A Telegram user is linked to a Villum user in one of two ways:

1. **Email sign-in (`/login`)** — send `/login` and then reply with the email
   address for your Villum account. The bot emails a one-time link that signs
   you in and binds this Telegram chat. This requires `BASE_URL` and the
   outgoing mail configuration to be set by the operator.
2. **Link code (`/start <code>`)** — open Villum → **Settings → Telegram**,
   generate a code, then send `/start <code>` to the bot.

`/unlink` removes the link and releases any claimed character. Per-user recap
DM copies can be toggled with `/subscribe` and `/unsubscribe` (or the inline
toggle), and `/status` shows the current link, claim, transport and build.

## Commands

`telegram/commands.go` is the single source of truth for dispatch, `/help` and
the native bot command menu registered with Telegram.

### Characters
`/characters`, `/sheet [name|id]`, `/stats [name|id]`, `/claim [name|id]`,
`/unclaim`, `/hp [+N|-N|N]`, `/rest short|long`, `/cast <spell> [dice]`,
`/roll [dice]`, `/whisper [dice]`, `/create`, `/levelup`, `/inventory`
(aliases `/inv`, `/bag`), `/additem`, `/spells` (alias `/spellbook`),
`/prepare`, `/unprepare`, `/conditions`, `/condition`, `/features`, `/money`.

### Campaign
- `/overview [campaign]` — campaign overviews.
- `/recap [campaign]`, `/lastrecap` — session recaps.
- `/items` — party shared inventory.
- `/quests` — the party's open character quests with checkbox actions.
- `/quest [filter|id]` — shared campaign quests with status, due date,
  objective progress and rewards; filter to one quest or pass its id to see the
  objective checklist and linked NPC/location ids.
- `/npcs [filter]` — campaign NPCs with race/class, role and notes.
- `/location [filter]` (alias `/places`) — campaign locations with their
  relationship, marking the current location.
- `/map` — the active campaign map (or first map), dimensions/grid, visible
  pins and fog-of-war state.
- `/visits` — recent party location visits.
- `/initiative add|next|clear`, `/schedule <opt1> | <opt2>`,
  `/events [campaign]` (aliases `/calendar`, `/upcoming`),
  `/topic <name>`, `/topics`, `/announce <text>`.
- `/save [number]` — save pending media to a campaign (see Media below).

### Compendium
`/search <query>`, `/spell`, `/item`, `/monster`, `/race`, `/class`, `/feat`,
`/background`, `/ask <question>`.

### Notifications and bot
`/subscribe`, `/unsubscribe`, `/digest [off|status] [campaign]`, `/status`,
`/help`, `/start <code>`, `/login` (aliases `/auth`, `/signin`), `/unlink`,
`/cancel`.

Campaign read commands resolve the campaign from the chat binding first, then
the linked sender's campaigns in private chats. In a private chat with several
campaigns, pass a campaign id/name (for list commands, as the first argument
before the optional filter) or use the picker guidance.

## Binding a campaign chat

A group or supergroup is connected to a campaign in Villum under
**Campaign → Telegram** (or the campaign Telegram settings API). Once bound and
enabled, campaign commands such as `/items`, `/quests`, `/quest`, `/npcs`,
`/location`, `/map`, `/visits` and `/stats` target that campaign without
requiring each sender to be linked. An unbound group receives setup guidance.

Recaps can be posted automatically to the bound chat (`auto_post_enabled`,
optional cadence and quiet hours) and inbound media can be auto-saved with
`auto_save_media`. Announcements via `/announce` go to the bound chat.

## Modes and environment

Runtime settings (token, mode, webhook secret, grace minutes) are stored in the
database and can be overridden by environment variables:

- `TELEGRAM_BOT_TOKEN` — bot token (overrides stored token).
- `TELEGRAM_API_BASE` — alternative Bot API base URL (used in tests).
- `TELEGRAM_BOT_USERNAME` — override the resolved bot username.
- `BASE_URL` and `TELEGRAM_WEBHOOK_SECRET` — required for webhook mode; without
  both the supervisor logs a warning and falls back to long polling.
- Transport modes: `polling`, `webhook`, `off`. Changes apply when the
  supervisor reconciles (on save or within its periodic interval). Polling
  clears any previously registered webhook before starting so Telegram does not
  reject `getUpdates` with `409 Conflict`.
- `GOTIFY_*` / release notifications are unrelated to Telegram delivery.

## Media and `/save`

- **Bound chat:** sending a photo/video/document with `/save` as the caption
  (or a caption starting with `/save <name>`) saves it to the bound campaign.
  With `auto_save_media` enabled, media saves without `/save`.
- **Direct message / unbound chat:** media is stored as a pending capture. With
  multiple campaigns the bot replies with a numbered picker; reply
  `/save <number>` to store it. With a single campaign it saves directly.
- **Outbound media:** the web UI can post uploads to a bound campaign chat or
  as a DM. Media DMs and the admin **Send test message** action target the
  stored `telegram_chat_id` bound to the linked user, never the numeric
  `telegram_user_id`. If the chat id is missing or zero, the send fails with a
  clear error (`not linked` / `no chat bound`).

## Throttling

Normal commands are limited per Telegram user to 20 commands per 60-second
sliding window. When the allowance is exceeded the bot replies:

`⏳ Slow down — too many commands, try again in a moment.`

and does not execute the command. `/login`, `/start`, `/unlink`, `/cancel`
(and their aliases) are exempt so linking, recovery and cancellation always
work, as are inline keyboard callbacks and non-command flow replies. `/login`
email requests have a separate stricter limit of 3 per 15 minutes.

## Troubleshooting

- **Bot does not reply at all** — check `/status` or the admin Telegram
  settings for the configured token and mode. In webhook mode confirm
  `BASE_URL` is public HTTPS and `TELEGRAM_WEBHOOK_SECRET` matches; otherwise
  switch to polling. Inspect logs for `failed to start bot client`,
  `failed to register webhook` or `webhook mode is not fully configured`.
- **`409 Conflict` / stalled polling** — a stale webhook is registered. The
  supervisor clears it before polling; restart the bot or save settings to
  trigger reconciliation.
- **Group commands ask to connect the chat** — bind and enable the campaign
  chat in Campaign → Telegram.
- **No command menu in Telegram** — the menu is registered when the client
  starts; restart after changing the token and confirm `/help` lists commands.
- **`/save` says no pending media** — pending captures expire after 24 hours;
  send the file again.
- **Media DM fails with `no chat bound`** — the linked Telegram identity has no
  valid `telegram_chat_id`; unlink and re-link from a private chat with the
  bot.
- **"Slow down" message** — wait for the 60-second window to pass; auth and
  cancel commands remain available.
