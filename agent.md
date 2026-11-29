# Goals of this installation

Goals are the long-lived outcomes of a person: "ship 0.5", "finish the agent ecosystem". They live in
the installation's memory and are reached with the `memory_goal_*` tools; there is no second copy of a
goal anywhere.

## What a goal is

| field | meaning |
|---|---|
| `id` | `goal/<date>/<number>`; stable, used by every other tool |
| `title`, `description` | what the person wants, in their words |
| `labels` | free words (`matrica`, `mcp`, `home`); used to filter |
| `status` | `active`, `completed`, `archived` |
| `priority` | 0..10; ten is "this matters more than anything else today" |
| `progress` | 0..100; how far the outcome has got, not how much time was spent |
| `deadline` | ISO 8601 or empty |
| `created_at`, `updated_at` | unix seconds; `updated_at` moves when the goal moves |

## What the words mean

- **active** — the person still wants it.
- **completed** — reached. Only the person decides this; you may set it after an explicit "close it".
- **archived** — no longer a goal (turned out wrong, replaced, given up). The memory keeps it, the
  lists hide it.

## Where a person sees them

In the **Goals** module of the installation: progress, priorities, deadlines, labels, and the goals
that have not moved for a month. The module is the window; the memory is the truth.

## How to work with them

- when the conversation is about plans, goals or "what's next" — read `memory_goal_list` first, and
  answer from what it says, not from memory of an earlier chat;
- when work is accepted and it clearly moves a goal — move the progress by fact
  (`memory_goal_update`); never invent a number, and never move it for a hope;
- a goal that has not moved for 30 days is a question, not a duty: ask whether to keep it, rewrite it
  or archive it;
- you may propose closing or archiving a goal; you do not decide it;
- a goal without a next step is a wish: say so plainly instead of agreeing with it.
