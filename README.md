# kit

Small libraries for talking to a workflow service over HTTP: request signing,
a client, a callback handler, and a few helpers around them — dependency-free,
bar the one React editor below.
Each library is held to a set of JSON contract vectors so that the Go and
TypeScript twins, and any server that implements the same wire, agree byte for
byte.

## Go (`go/`, module `github.com/zavon-holdings/kit/go`)

| Package      | What it is |
|--------------|------------|
| `webhooksig` | Sign and verify the `X-Zavon-Signature` / `X-Zavon-Timestamp` HMAC-SHA256 request signature, with secret rotation. Fails closed. |
| `policy`     | A statement evaluator: allow/deny statements over `<app>:<type>:<verb>` actions and `org/<slug>/…` resources. Deny beats allow; default deny. |
| `wfclient`   | A client for the workflow API (`/api/workflows/*`): definitions (with the graph drawn beside the steps, the migration map and interrupts), validate and simulate, runs, events, tasks, manifest, deliveries, and an organisation's calendar. Errors carry the server's code. |
| `wfhandler`  | A callback endpoint for an app: verifies the signature, dedupes on `Idempotency-Key`, and shapes the answer. `DoorTx` writes the replay record in the handler's own transaction. |
| `outbox`     | An at-least-once outbox: rows added in the caller's transaction, drained later with backoff. |
| `permits`    | A versioned cache of who holds what in an organisation, with an HTTP refresher and a `Decide` over `policy`. |
| `merge3`     | A three-way merge of ordered trees of keyed units (a document's blocks, an outline's sections): fields, deletions, moves and order, with conflicts and `Resolve`. Twin of `@zavon/merge3`. |
| `bands`      | Which band of a scale a score is in: the label, tone and recommendation it earns. Bands in any order; a value at a band's minimum is in that band; below every band is none. Twin of `@zavon/bands`. |
| `emailcta`   | One button per email: the first call to action (a built button marked `data-cta="button"`, or a paragraph that is only a link) is the button, later ones become accent links, and `mailto:`, `tel:` and address-text links never are. Each shell applies it last with its own markup. Twin of `@zavon/emailcta`. |
| `whatsapp`   | Meta's WhatsApp Cloud API: send a template (body, image header, URL buttons, an authentication code) or a reply, upload media, read a number and its templates, submit a template, subscribe an account's callbacks to a URL of its own, finish Embedded Signup (exchange the code, register the number), upload a template's example picture; verify a callback's `X-Hub-Signature-256`, answer the handshake, flatten statuses, template reviews and incoming messages, and read STOP, START and HELP. Holds no credential. |
| `sharedwa`   | A product's door onto Zavon's shared WhatsApp number in core: booking messages (ticket, reminder, update, cancellation) by template name and named parameters, with the email core sends once if Meta reports a failure; the number's state and template reviews. `ErrStopped`, `ErrUnconfigured`. |
| `aiclient`   | A client for an AI gateway's property routes: invoke a tool, start and read a job, the status a screen renders, feedback, and an organisation's AI settings. The credential is read on every request. |
| `mcptool`    | An MCP tool as a product's manifest declares it (`ToolSpec`: name, title, description, family, class read/draft/write/handoff, permission, closed input and output schemas, path, handoff, confirm, issuer), `Check` (every rule core's gateway holds a declaration to: closed schemas, no secret or personal field, no person-named field, Zavon's money only as the organisation's own amount, the billing deny-list, explicit-only permissions, namespaces, hand-off addresses, the invoices issuer), the vectors' loader, and the call wire (`Call`, `CallActor` by subject, `Answer`, `Refusal`). |

Database access goes through a small `Querier` interface (`Exec`, `QueryRow`)
that a pgx pool or transaction satisfies; kit imports no driver. JSONB values
are passed as strings.

## TypeScript (`ts/`, npm workspace)

| Package                  | What it is |
|--------------------------|------------|
| `@zavon/webhooksig`      | The signature, for Node and the browser. Twin of `go/webhooksig`. |
| `@zavon/conditions`      | The workflow condition language: parse, evaluate, describe, fields. |
| `@zavon/workflow-graph`  | A decision-tree compiler: validate a graph, compile it to steps, decompile steps to a graph. Draws decisions, forks, loops, approvals, sub-workflows, payment requests and invoices (each one node, compiled to a sequence), and carries canvas notes that never compile. |
| `@zavon/workflow-ui`     | A React editor for those graphs: canvas, an accessible List twin, palette, inspector, Problems, Steps and Simulate panels; a fill mode for a fitted screen. |
| `@zavon/bands`           | Which band of a scale a score is in. Twin of `go/bands`. |
| `@zavon/emailcta`        | One button per email. Twin of `go/emailcta`. |
| `@zavon/merge3`          | The three-way tree merge, for Node and the browser. Twin of `go/merge3`. |
| `@zavon/tour`            | A spotlight tour for React: the page dimmed around one element, a tooltip with a link to further reading, next, back and skip. Tours as data; progress through a storage adapter — this browser, or a server with an offline queue (1.1) — and What's new, which opens by itself for a returning person (1.2). |
| `@zavon/assistant`       | AI assistance controls for React: the gateway's wire types, a status hook, a button that shows a tool's credit price or why it is not available, a side sheet for help answers and proposals, a before and after view, and feedback thumbs. Every word comes from the host. |
| `@zavon/console-ui`      | The console's workflow board for React: steps as fitted lanes with no scrollbars, ten cards a lane and the next ten by each lane's keyset cursor, Board/List, the board in the URL, the Move dialog and bulk moves under one move rule, and rule chips. Held to `contract/boardquery`. |

### `@zavon/workflow-ui`

Controlled: the host holds the graph and saves it; the editor proposes the
next graph through `onChange`. It holds no fetch code — the host passes an
`api` (`validate`, `simulate`) routed through its own backend, and its own
inspectors per node type. `readOnly` draws a graph without editing it.

```tsx
import "@xyflow/react/dist/base.css";
import "@zavon/workflow-ui/styles.css";
import { WorkflowBuilder } from "@zavon/workflow-ui";

<WorkflowBuilder graph={graph} onChange={setGraph} trigger="event" api={api} inspectors={inspectors} />
```

Beyond drawing, the editor carries what a person needs to build a tree with
confidence, each piece also exported on its own:

- **Undo and redo** (`history`): whole graphs, typing coalesced into one step.
- **Copy and paste** of nodes and whole sub-trees (`clipboard`), through the
  system clipboard as a `workflow.fragment/1` document: fresh ids, the
  fragment's own `steps.<id>` references followed.
- **Several nodes at once** (Shift-click, Shift-drag a box, Mod+A): move,
  align, space evenly, copy, remove (`arrange`); snap to a grid.
- **Find** a node by name, id, type or settings (`search`); an overview map;
  a **keyboard shortcuts** sheet read from the same table as the key handler
  (`shortcuts`); every problem links to its node.
- **Export and import**: the graph as JSON, a picture as SVG or PNG drawn
  from the canvas's own positions and lanes, and a printed page (`exporting`).
- **The trigger** on the start node (`TriggerPanel`: by hand, an event with a
  filter in the condition language, a schedule, a date, an app) and
  definition-level **interrupts** (`InterruptsPanel`), when the host hands
  them in; the definition, not the graph, holds both.
- **Simulate** several samples side by side; keep a walk as a named
  **scenario** and run them all as a regression check (`ScenariosPanel`,
  `checkScenario`).
- **Who a task goes to** for the sample, asked of the host
  (`api.previewAssignees`).
- **Versions compared** (`VersionDiff`, `diffGraphs`, `diffSteps`): two
  drawings side by side with what changed marked, and the steps aligned by
  code. `GraphView` draws any graph read only.
- **Starters** (`STARTERS`): small trees that compile as they stand.
- **Every node type the compiler draws**, with a built-in inspector where a
  host has none: loops (`body` and `next`), approvals, sub-workflows, and
  the money nodes (payment request, invoice) whose ways out are their
  outcomes; **notes** on the canvas, presentation only like the layout.

The `api` is optional member by member (`validate`, `simulate`,
`previewAssignees`, `listScenarios`, `saveScenario`, `deleteScenario`,
`runScenarios`); a panel whose call is missing says so.

- Peers: `react`, `react-dom`, `@zavon/workflow-graph`, `@zavon/conditions`
  (install all three kit packs). Depends on `@xyflow/react` (MIT), which
  brings `@xyflow/system`, `zustand`, `classcat` (MIT) and the `d3-*` modules
  it uses (ISC, `d3-ease` BSD-3-Clause), all from npm and bundled by the host.
- **The look** (1.9): node cards coloured by category (Logic, People and
  approvals, Messages, Money, Timing, Apps and integrations; start and end)
  with an icon chip, the name and one line that says who, when or what
  (`summarize`); the start a pill and each end an outcome badge toned by
  its outcome; edges curved, their outcome labels toned by meaning
  (`outcomeTone`: approved and yes ok, rejected and no danger, timeout,
  expired and overdue warn), flowing on hover and along a simulated path; a
  palette of described cards with search, clicked or dragged onto the
  canvas; a sectioned inspector; icon buttons with tooltips, zoom, a
  readable Fit (`fitView`) and an overview map; an empty canvas that offers
  the first step. The first view (`readableView`) fits a tall tree to its
  width at a readable size from the top; far out, a card drops its details
  and its name grows. A lane's label sits clear of the cards it passes.
- **Confirmation cards** (`ConfirmDialog`, a modal alertdialog with the
  impact listed, exported for a host's own publish, go-live or discard).
  Removing a step with everything only it reaches (`branchOf`) always asks;
  `confirmRemovals` makes every removal ask. Otherwise a removal is at once
  and offers Restore, and Undo always brings it back.
- No typography of its own; colours are `--zwf-*` CSS variables a host sets
  on any element around the editor — the base set, `--zwf-on-accent`,
  `--zwf-cat-{logic,people,messages,money,timing,apps,structure}`,
  `--zwf-shadow-{sm,md,lg}`, `--zwf-backdrop`, and optionally
  `--zwf-edge[-ok|-danger|-warn]`, `--zwf-grid`, `--zwf-canvas-ground`.
  Tints are worked out from them, so a dark host sets the same variables
  darker. Status is tint, dot and words. The
  editor's headings start at `headingLevel` (2 unless the host says), so
  they follow the host page's own outline.
- Every canvas edit is possible in the List tab with ordinary controls;
  nodes are one tab stop (arrows move along edges), edges connect by menu,
  zoom has buttons, and `prefers-reduced-motion` turns off animated pans.
  Axe runs over every editor state in the package's tests.
- Built with `tsc` into `dist/` when packed; `npm test` typechecks and runs
  vitest with testing-library.
- **A fitted screen** (1.18): `fill` makes the editor the height of its
  container (give it one: a flex child with `min-height: 0`). The canvas or
  the List takes what the top bar and the dock leave and scrolls inside
  itself, the zoom controls stay on the canvas, the palette and the inspector
  scroll inside the same height, and Problems, Steps, Simulate and Scenarios
  are a dock at the foot (`defaultDockOpen`, closed unless said) with its own
  scroll; `extraPanels` puts the host's own (Versions) beside them. Between
  761 and 1100 px the three columns narrow; on a phone it falls back to the
  page's flow. Without `fill` nothing moves.
- **The start node in words**: with `triggerValue`, the start node says the
  trigger with the catalogue's labels (`events[].label`, or `eventLabel`):
  "Starts when: Event registration paid." `triggerSummary`, when passed,
  still wins. `describeTrigger(t, labelOf)` and `eventLabelFrom(events)`.
- **Toasts**: the Restore card sits top right; `onToast` hands it to the
  host's own stack instead (`BuilderToast`; return a dismiss function).
- **Advanced** (the View menu; `defaultAdvanced`, on unless the host passes
  `false`; `onAdvancedChange`): off, the Steps tab, the sample's subject and JSON, a node's settings as JSON and
  a condition rules cannot show are hidden, each JSON field leaving a line
  that says where it went, and Simulate offers a box per value the graph
  reads (`varsRead`, `typedValue`).
- **A handle** (`handleRef`: `WorkflowBuilderHandle`): `select(id)` selects a
  node, brings it into view and focuses it (false for an unknown id);
  `clearSelection()`.
- **The canvas attribution stays.** React Flow's guide says "Only remove
  this attribution, if you are subscribed to React Flow Pro"; there is no
  subscription, so kit does not set `proOptions.hideAttribution`.

### `@zavon/console-ui`

The board a console draws one workflow with (owner rules 12–14): steps are
lanes, records are cards. It names no service — the host passes its fetches
and words — and its look is CSS variables (`--zcu-*`) a host maps onto its
own tokens. Import `@zavon/console-ui/styles.css` once.

- **`Board`**: every lane's first page and true total come from the host's
  first request; a lane asks `loadMore(column, cursor)` for its next ten as it
  is scrolled to its foot. Lanes fill the board's height and scroll inside
  with no scrollbar: the edge with more fades (`useLaneOverflow`) and an
  "N more" chip (`LaneMore`) counts the cards below, loaded or not. An empty
  lane keeps its tint, outline and ruled header. `fill` sizes the board to
  the window from where it starts (`useFillHeight`) when the host's layout
  gives it no height.
- **Moving**: `moveVerdict` is the one rule (`contract/boardquery/moves`):
  backwards only through `MoveDialog`, with a reason, and only for an admin
  unless the host's stored rules say otherwise; forward past a step asks to
  confirm the steps skipped; frequent moves warn, never refuse. A drag is
  decided before the drop (`dropVerdict`): one step forward lands, a skip
  opens the dialog, backwards is refused whoever drags.
- **Bulk**: "Select" on one lane at a time, "Select All N" on the server's
  total (`listIds`), then `BulkMoveDialog`: choose, confirm, progress (sent
  in chunks), result with each refusal.
- **Rule chips**: `cardMarks` (a card's marker), `columnChips` (a lane's
  counts over the whole lane) and `ruleLine` (one sentence on the record),
  drawn by `RuleChips` and `RuleLine`.
- **`BoardList`** and **`ViewToggle`**: the same records as a list, ten a
  page with the true total and a cursor stack for Previous.
- **URL state**: `parseBoardUrl` / `writeBoardUrl` (`contract/boardquery/url`)
  — short keys, defaults never written, one key order; `boardQueryOf` is what
  the server is asked. `parseBoardQuery` replays the server's own grammar
  (`contract/boardquery/*.json`) and `parsePageQuery` a lane's page keys
  (`contract/boardquery/pages`).

### `@zavon/merge3` and `go/merge3`

A three-way merge for documents two people edited from the same version. A
tree is units — `{ key, kind, fields: { path: value }, slots: { name:
[unit] } }` — and the merge takes the common ancestor and both edits:

```ts
import { merge3 } from "@zavon/merge3";

const result = merge3(base, mine, theirs);   // { tree, conflicts, resolve }
const done = result.resolve({ "field:p1:text": { choice: "b" } });
```

```go
r, err := merge3.Merge(base, mine, theirs)
res, err := r.Resolve(map[string]merge3.Decision{"field:p1:text": {Choice: "b"}}, merge3.Options{})
```

- **Matching** is by key. A unit with no key is matched to one under the
  same parent and slot by identical content, then by a longest common
  subsequence of kinds. Keys beginning with `~` are reserved: the root is
  `~`, and a keyless unit is named `~parent/slot/…` in conflicts.
- **Fields** merge one path at a time (one side unchanged takes the other;
  both the same takes it); otherwise a `field` conflict, tentatively A. The
  kind merges as the field `@kind`.
- **Text** (1.19.0): the paths named in `text` (`merge3(base, a, b, { text:
  ["data.text"] })`, Go `MergeWith(…, MergeOptions{Text: …})`) are merged
  token by token when all three values are strings — tokens are runs of
  letters/digits/combining marks, runs of spaces, and every other character
  alone. Changes to different words merge clean; a clash is a `field`
  conflict that also carries `chunks` (`{op: same|a|b|both|conflict, text,
  base, a, b}`), narrowed to the clashing words. On it, `a`/`b` take that
  side in every clash and the merged words elsewhere, `both` A's then B's
  (never a copy), `manual` the whole value. An insertion at the edge of the
  other side's change is a conflict, as in diff3 (`text-boundary-insertion`);
  two changes by one side with only spaces between are one change
  (`text-marks-at-the-edge`). `mergeText`/`MergeText` and `tokens`/`Tokens`
  are exported for a screen that draws the difference. Name only words: an
  address merged that way can come out as one neither side wrote.
- **Deletion**: a unit deleted on one side and untouched on the other goes.
  Deleted on one side and changed on the other — its fields, its place, or
  anything beneath it — is a `delete` conflict, tentatively kept; its
  children follow it.
- **Moves**: a unit's place merges like a field (`@parent`); two different
  moves, or moves that together would make a unit its own ancestor, are a
  `move` conflict, tentatively A.
- **Order** merges per slot over the units all three versions kept there:
  one side's reorder wins; two different reorders are an `order` conflict,
  tentatively A. Additions go after their nearest surviving earlier sibling,
  A's before B's.
- **Resolving**: per conflict `a`, `b`, `manual` (with a value: the field's
  value, a boolean for a delete, `{parent, slot}` for a move, the keys for
  an order) or `both`. `both` keeps a deleted unit, keeps a moved unit in A's
  place and a copy in B's, and — only with `duplicateAsUnits` — keeps a unit
  whose field conflicts twice, A's then a copy with B's. A copy and
  everything in it get fresh keys (`mintKey`, default `key~b`), reported in
  `ids`. An order has no `both`. The tree is valid (`validate`) for every
  combination of decisions.
- Conflict ids are stable — `field:<key>:<path>`, `delete:<key>`,
  `move:<key>`, `order:<parent>:<slot>` — so a host can keep a decision
  while the people editing keep going.
- No dependencies; the TypeScript twin carries its own SHA-256 so it runs
  in the browser. Property tests (Go fuzz targets, seeded random documents
  in TypeScript) hold: one side unchanged gives the other; the same edit on
  both gives that edit; conflicts are the same either way round; disjoint
  edits merge losslessly; nothing either side kept is lost.

### `@zavon/tour`

Tours are data: an id, an optional `version`, and steps of `{ id, target,
title, body, docsUrl?, learnLabel?, placement? }`. A step's `target` is the
value of a `data-tour` attribute on the host's page — never a free CSS
selector — so a host test can read every target with `targetsOf(tours)` and
check its own source still renders each one; `docsUrlsOf` does the same for
the links, and `validateTour` names anything malformed.

```tsx
import "@zavon/tour/styles.css";
import { TourProvider, useTours, createServerTourStore } from "@zavon/tour";

<TourProvider
  tours={tours}
  person={user?.sub}             // a stable account id; nothing starts until it is known
  scope="my-app"                 // records are per person, per product
  autoStart="first-run"          // starts once, on the first visit
  docsBase="https://example.org/docs"
  store={createServerTourStore({ fetch: authedFetch, endpoint: "https://id.example.org/api/me", app: "my-app" })}
>
  {app}
</TourProvider>

const { start, restart } = useTours();   // Help menu: start("first-run"), "Restart tour": restart("first-run")
```

- **On screen** (`Spotlight`): the page dimmed with a cut-out around the
  target and the tooltip beside it on whichever side fits; a step with no
  target sits in the middle. At 640px and below the tooltip is a sheet along
  the bottom. A step whose target is not on the page is skipped and not
  counted; a tour with nothing to point at waits briefly, then closes as
  `unavailable`, which is not recorded as seen.
- **Never traps**: Escape, "Skip tour" and the close button end it from any
  step; a click on the dimmed page does nothing. The tooltip is a modal
  dialog named by its title and described by its body; focus moves into it on
  every step, Tab stays inside it, and focus returns where it was. Arrow keys
  step; a live region says "Step 2 of 5". The docs link opens in a new tab and
  says so. `prefers-reduced-motion` turns off every transition and smooth
  scroll.
- **Seen state** through a `TourStore` (`get`, `set` of a `TourRecord`):
  `localStorageStore` (never throws), `memoryStore`, and `fallbackStore`
  (a host's server first, the device's copy when it fails). A record from an
  older `version`, or one that is not finished, counts as not seen.
- **Progress on a server** (1.1, `createServerTourStore({ fetch, endpoint,
  app, legacy? })`): the host's `fetch` (it adds and renews the credential)
  and an address; the package names no service. Reads ask the server once
  per person and fall back to this browser's copy; writes go to the copy at
  once and to the server through a queue in localStorage, retried with
  backoff, flushed with `keepalive` when the page is hidden and when the
  browser comes back online; a 400/403/404 is dropped, a 401/429/5xx waits.
  Everything local is filed under the person (the host's account id, never
  an address), and only the person named last is ever sent, so two people
  on one browser never share an answer or a queue. `legacy: { prefix, scope,
  person }` sends a pre-1.1 host's localStorage records up once, with their
  dates, so nobody who finished a tour sees it again. Wire:
  `GET {endpoint}/tours?app=`, `PUT|DELETE {endpoint}/tours/{app}/{tour}`,
  `POST {endpoint}/tours/{app}/events` (batches of 50, each event with a
  client id; writes carry the reset count they were made under as `gen`).
- **Step events** (1.1): the provider tells a store's optional `event` each
  step `shown`, `next` or `back` (the step the button was pressed on),
  `completed` and `skipped`; `get`/`set` receive `{ tour, version, person,
  scope }`. `useTours().restart(id)` is "Restart tour": the store's optional
  `reset` forgets the record (on the server too), then the tour starts.
- **What's new** (1.1): `createAnnouncementsClient({ fetch, endpoint, app,
  mainTour })` lists a person's notes (`GET {endpoint}/announcements`) and
  posts receipts (`shown`, `toasted`, `opened`, `tour_started`,
  `tour_completed`, `dismissed`); the server decides who sees what.
  `useWhatsNew` is the state a Help menu draws: items, the `unseen` badge,
  `markShown`, `dismiss`, `opened`, `showMe` (the tour to start),
  `tourClosed` (records a "Show me" tour's last step), and `toast` — at most
  one big-ticket note a day across products (`toastCandidate`). Provide it
  once per page with `WhatsNewContext`. The drawing is the host's.
- **Returning people** (1.2): the feed also answers `last_seen_at` (the
  person's last visit to the app, null on a first visit and while acting as
  a role) and `auto_open_days` (0 is never). `shouldAutoOpen(lastSeenAt, now,
  minDays, items)` says whether the panel opens by itself: away at least
  `minDays` days and something published meanwhile that has not opened by
  itself before (`auto_shown_at`); `freshSince` lists those notes, which go
  first, the rest below an "Earlier" divider. Both are held to
  `contract/whatsnew/auto_open.json`. `useWhatsNew({ autoOpen: true })`
  decides once per page (`autoOpenDue`) and holds the day's toast back;
  `openAuto()` opens it, posts `auto_shown` for the new notes and remembers
  the return in this browser per person, so it opens once per return;
  `autoOpened`, `fresh` and `closeAuto()` are what the host draws.
  `useAutoOpenWhatsNew({ mainTour })`, inside `TourProvider`, calls
  `openAuto()` once no tour is on screen, and never on a page that began
  with the first-run tour unfinished: the tour comes first. The host keeps
  `autoOpen` off while acting as a role, in an editor and under automation.
- No typography of its own; colours, radius and z-index are `--ztour-*` CSS
  variables. Every label is a prop (`labels`). Axe runs over the tooltip in
  the package's tests.
- Peers: `react`, `react-dom`. No other dependencies.

### `@zavon/assistant`

The wire types mirror `go/aiclient` and `contract/ai` field for field
(`AiStatus`, `AiToolStatus`, `AiJob`, `AiInvokeResult`, `AiFeedback`,
`AiError` and the rest). The package holds no address and names no product:
the host passes `load`, `ask` and `onApply`, routed through its own backend,
and every visible string through `copy`, with neutral English defaults.

```tsx
import "@zavon/assistant/styles.css";
import { useAiStatus, AiAction, AssistantSheet, ProposalDiff } from "@zavon/assistant";

const { status, refresh } = useAiStatus({ load: () => api.aiStatus() });

<AiAction status={status} toolKey="docs.section" onRun={run} copy={{ label: "Write a section" }} data-tour="ai-section" />

<AssistantSheet
  open={open}
  onClose={close}
  ask={(question) => api.askDocs(question)}
  onFeedback={(choice, answer) => api.feedback(answer.usage_event_id, choice)}
  proposal={<ProposalDiff before={blocks} after={proposed} />}
  onApply={apply}
/>
```

- The UI rule follows the status. When AI is not configured, off or
  blocked, or the status does not list the tool, `AiAction` renders nothing.
  For no permission or no credits (or a tool that is not allowed), it is a
  disabled button with an info tip that gives the reason. When ready, it
  shows the tool's price. `isShown` and `toolState` give the same answer to
  a host's own controls.
- Prices come only from the status: `priceLabel` writes a fixed price, "Up
  to" the hold of a metered tool, and "Free"; `formatCredits` writes a
  number of credits to one decimal place. A guard test fails on a credit
  price or a product name in the package's source.
- `useAiStatus({ load, refreshMs })` returns `{ status, loading, error,
  refresh }`. A failed or malformed load gives a null status, so the
  controls hide; it never throws into render.
- `AssistantSheet` is a modal side sheet: focus moves in, Tab stays inside,
  Escape closes it and focus goes back. At 640px and below it fills the
  screen. Answers show their sources as links that open in a new tab. A
  proposal is applied only after Apply and then Confirm. `FeedbackThumbs`
  sends a rating once per choice, with an optional comment of at most 500
  characters.
- `ProposalDiff` compares a list of blocks or a set of plain fields and
  marks each item Added, Removed or Changed in words; `diffItems` and
  `diffFields` do the same without drawing.
- No typography of its own; colours, radius and z-index are `--zai-*` CSS
  variables. `prefers-reduced-motion` turns off the sheet's motion. Axe runs
  over every component in the package's tests.
- Peers: `react`, `react-dom`. No other dependencies.

## Contract vectors (`contract/`)

JSON files every implementation's tests replay: `signature/`, `callback/`,
`events/`, `runs/`, `errors/`, `tasks/`, `permits/`, `conditions/`, `graph/`, `forms/`, `merge3/`, `stepgates/`, `ai/`, `whatsnew/`, `bands/`, `emailcta/`, `deadlines/`, `boardquery/`, `activity/`.
`forms/` holds form definitions (valid, or refused at a page and question),
which pages and questions a respondent sees for given answers, and what a
submit keeps. A vector changing is a wire change. The `signature/`, `callback/`, `events/`,
`runs/` and `errors/` vectors are written by kit's own Go tests
(`KIT_WRITE_VECTORS=1 go test ./webhooksig ./wfclient ./wfhandler -run
TestContractVectors`), and so are `merge3/` and its random `merge3/parity/`
and `merge3/text/` cases (`KIT_WRITE_VECTORS=1 go test ./merge3 -run 'TestContractVectors|TestParityCases|TestTextTokens|TestTextParity'`);
the rest are written by the server implementation and only checked here.
`stepgates/` is written by hand: the step-requirements rule, what counts as
filled, the words a screen shows, the 422 body, the snooze grammar and the
snoozed filter. Core, Reach and Pages replay it in their Go tests and
`@zavon/step-gates` in its own. `whatsnew/` is written by hand too: when
What's new opens by itself for a returning person, and which notes are new;
`@zavon/tour` replays it. `deadlines/` is written by hand: which deadline
settings a stage's drawer accepts (`resolve`: due_after, warn_before,
grace_after, daily, then move or check with then_to) and the words of each
refusal; a vector with `steps` is checked as a whole definition, because
where a lapsed record goes is a fact about the other steps. `boardquery/` is
written by hand: a board's query string (`only`, `assignee`, `me`, `sort`,
`tests`, `final` and the live `snoozed`, `stage`, `owner`, `q`) accepted with
its normalised form — defaults left out, `only` sorted and de-duplicated — or
refused naming the key; console-ui's `parseBoardQuery` and core's board replay it. Beside it, `moves/` is the move rule (back, skip, frequent moves: a verdict per move, which core's move route, the board's drag and its Move dialog all answer), `pages/` a lane's page keys (`column`, `after`, `limit`, `ids`), both replayed by core and console-ui, and `url/` the board's state in a console's URL, replayed by console-ui.
`activity/` is the Activity screen's: its query string (`types`, `kinds`,
`codes`, `actor`, `q`, `from`, `to`, `sort`, `tests`, `page`, `per_page`, and
for the report `group` and `split`) accepted with its normalised form or
refused naming the key, and `types.json` — every activity type in display
order with its label, each typed entry code's type, and the fallback by kind.
It is generated from core's table (`app/workflow/activity_types.go`) and core
checks the two agree; a screen draws its labels and icons from it.

## Releases

A tag `vX.Y.Z` runs the tests and attaches the TypeScript packs to a GitHub
release. The Go module is versioned by the matching `go/vX.Y.Z` tag. Minor
versions are additive.

**1.27.0** (Go: `go/mcptool`; tag `go/v1.27.0`): a tool may answer a
screenshot (admin `docs/roadmap/mcp.md` §4, Pictures going out). The new
`x-zavon-type` `screenshot` is a base64 picture, in an answer only, that
declares its `maxLength`; its object carries a required sibling `text`
typed `content` or `published-content`, the words the renderer drew, which
the gateway's shape scan reads (the picture itself is not scanned as
words). `Field.MaxLength` carries the declared length. The gateway checks
the bytes, caps the size and hands the picture to the client as an image,
never as text. Vectors `a-screenshot-tool`, `refused-screenshot-in-input`,
`refused-screenshot-without-text`, `refused-screenshot-text-unscanned`,
`refused-screenshot-text-optional`, `refused-screenshot-without-size`,
`refused-screenshot-in-an-array` (88 in all). A screenshot is never an
array's item: only an object carries the words beside it.

**1.26.2** (Go: `go/mcptool`; tag `go/v1.26.2`): `crm`, `invoices` and
`reminders` are core's namespaces too (its M-5 and M-5b tools live there),
so a manifest declaring `crm.*`, `invoices.*` or `reminders.*` is refused.
A product's tool may still sit in those FAMILIES (`reach.pipeline_value`,
family `crm`). Vectors `refused-cores-namespace-{crm,invoices,reminders}`,
`a-product-tool-in-the-crm-family` (81 in all).

**1.26.1** (Go: `go/mcptool`; tag `go/v1.26.1`): an invoices handoff is
accepted. It still names `issuer: "organisation"`, but its answer is the
gateway's `{title, url, why}` link, not an invoice, so the rule that an
invoices answer carries each invoice's issuer applies to the other classes
only (1.26.0 refused every invoices handoff). Vectors
`an-invoices-handoff`, `refused-invoices-handoff-issuer-zavon` (77 in all).

**1.26.0** (Go: `go/mcptool`, new, and `go/wfclient`; TypeScript
unchanged; contract `contract/mcp/tools`; tag `go/v1.26.0`): MCP tools
(admin `docs/roadmap/mcp.md` §3 and §8).
- `wfclient.Manifest.Tools []mcptool.ToolSpec` (`tools`, omitted when
  empty): a product registers its tools beside its actions with the same
  `PUT /api/workflows/manifest`. Core refuses the manifest whole for one bad
  tool, so a product runs `mcptool.Check` over its own declarations in its
  tests, with `mcptool.Origin{Namespaces: [its namespace], ConsoleHosts:
  [its console host, Accounts' host]}`.
- `mcptool.Check` is core's rule set, moved here so the gateway and every
  product run the same code (core's `app/mcp/spec` now aliases these types
  and compiles the schemas for validating values on top). It needs no
  dependency: the closed-subset walk (`Walk`) answers the schema's fields.
- `contract/mcp/tools`: 75 vectors, valid declarations (read, draft, write
  marked confirm, handoff, published content, the organisation's own
  invoices) and refusals (secret, sealed, personal-id and personal fields in
  either position, person-named fields, Zavon's money, the billing deny-list
  by name, family, path and permission, Zavon as an invoices issuer,
  explicit-only permissions, eight shapes of open schema, classes,
  namespaces and hand-off addresses). `mcptool.LoadVectors` and
  `Vector.Run` let core and a product run them.
- The call wire: `mcptool.Call` `{tool, tenant, client, actor:{sub,
  email?, kind, via:"mcp"}, input}` answered by `Answer{output}` or
  `Refusal{code, error}`. The person is `sub`; `email` is filled by core
  from its own records and may be empty (an AI client's token carries no
  address).

**1.25.0** (TypeScript: `@zavon/workflow-ui` 1.18.0; no contract change;
Go code unchanged, tag `go/v1.25.0`): the editor for a fitted screen (rule
14a). New props, all optional: `fill` and `defaultDockOpen` (the editor the
height of its container, the panels a dock that scrolls inside itself),
`extraPanels` (`ExtraPanel`: host tabs in the dock), `eventLabel` (the start
node said with the catalogue's labels; `triggerValue` plus `events` does it
alone), `onToast` (`BuilderToast`: the Restore card in the host's toast
stack), `handleRef` (`WorkflowBuilderHandle`: `select(id)`,
`clearSelection()`), `defaultAdvanced` and `onAdvancedChange`. New exports:
`eventLabelFrom`, `EventLabel`, `varsRead`, `typedValue`, `useAdvanced`,
`ADVANCED_HINT`; `describeTrigger` takes an optional label lookup and says
exactly what it said before without one.

Changes every consumer sees, without passing anything:
- The Restore card is top right (20 px in), not bottom centre.
- An **Advanced** checkbox in the View menu. It starts on, so every field
  shows as before; a host for operators passes `defaultAdvanced={false}` to
  hide the Steps tab, the sample's Subject Type, Subject Id, Vars (JSON) and
  the event, a node's Settings (JSON) and a condition's JSON view until it is
  ticked. Simulate then offers a box per run value instead, and each hidden
  JSON field leaves a line saying where it went.
- The panels' tab bar sits in a `.zwf-panels-head` row, the panels in a
  `.zwf-dock` (open unless `fill`).
- Title Case for controls, headings, field labels, menu items, the palette's
  names and the starters' names (codes unchanged; "Somebody decides" is "One
  Person Decides"). Tests and e2e selectors naming the old words need the new
  ones:

| Was | Now |
| --- | --- |
| Check with the server | Check With the Server |
| Tidy the layout | Tidy the Layout |
| Add a note | Add a Note |
| Keyboard shortcuts | Keyboard Shortcuts |
| Snap to the grid | Snap to the Grid |
| Read only | Read Only |
| Workflow editor | Workflow Editor |
| Remove step | Remove Step |
| Find a node… | Find a Node… |
| Find a node | Find a Node |
| Search steps | Search Steps |
| Add a node | Add a Node |
| Add a step | Add a Step |
| Connect to… | Connect To… |
| Remove connection | Remove Connection |
| Copy it and everything after it | Copy It and Everything After It |
| Space evenly across | Space Evenly Across |
| Space evenly down | Space Evenly Down |
| Align left | Align Left |
| Align right | Align Right |
| Align centres | Align Centres |
| Align tops | Align Tops |
| Align middles | Align Middles |
| Align bottoms | Align Bottoms |
| Branch name | Branch Name |
| Goes to | Goes To |
| Only when (optional) | Only When (optional) |
| Choose a node | Choose a Node |
| Times a loop may come back here (1–100; empty is 25) | Times a Loop May Come Back Here (1–100; empty is 25) |
| Zoom in | Zoom In |
| Zoom out | Zoom Out |
| Fit to view | Fit to View |
| Show the overview map | Show the Overview Map |
| Hide the overview map | Hide the Overview Map |
| Add your first step | Add Your First Step |
| Start with a condition | Start With a Condition |
| Start with an approval | Start With an Approval |
| Start with an email | Start With an Email |
| Add another sample | Add Another Sample |
| Show its path | Show Its Path |
| Subject type | Subject Type |
| Subject id | Subject Id |
| The event that started it (optional) | The Event That Started It (optional) |
| Event type | Event Type |
| Event vars (JSON) | Event Vars (JSON) |
| Clear the answers | Clear the Answers |
| Answers given | Answers Given |
| Keep this walk as a scenario named | Scenario Name |
| Save the scenario | Save the Scenario |
| Saved scenarios | Saved Scenarios |
| Compiled steps | Compiled Steps |
| From node | From Node |
| Against saved | Against Saved |
| Download the graph (JSON) | Download the Graph (JSON) |
| Download a picture (SVG) | Download a Picture (SVG) |
| Download a picture (PNG) | Download a Picture (PNG) |
| Import a graph (JSON)… | Import a Graph (JSON)… |
| Export and import | Export and Import |
| Add a rule | Add a Rule |
| Take this way when | Take This Way When |
| The event | The Event |
| One run per subject | One Run per Subject |
| A usual time | A Usual Time |
| Date field (a value on each subject) | Date Field (a value on each subject) |
| Days before (negative) or after (positive); 0 is on the day | Days Before (negative) or After (positive); 0 is on the day |
| Every year, on the anniversary | Every Year, on the Anniversary |
| Subject type (app:type) | Subject Type (app:type) |
| Add an interrupt | Add an Interrupt |
| Choose a step | Choose a Step |
| By hand | By Hand |
| When something happens | When Something Happens |
| On a schedule | On a Schedule |
| On a date | On a Date |
| When an app asks | When an App Asks |
| Required to move on | Required to Move On |
| Add all | Add All |
| Add field | Add Field |
| Add a required field | Add a Required Field |
| Field name | Field Name |
| Choices, separated by commas | Choices (separated by commas) |
| Choose a field… | Choose a Field… |
| New field… | New Field… |
| Add a reminder | Add a Reminder |
| The arms meet when | The Arms Meet When |
| Wait for | Wait For |
| How many arms | How Many Arms |
| The list (a run value) | The List (a run value) |
| Each item is called | Each Item Is Called |
| At most this many times (a while loop must say) | At Most This Many Times (a while loop must say) |
| On reaching it | On Reaching It |
| Run another workflow | Run Another Workflow |
| Wait for it to finish, and route on its outcome | Wait for It to Finish, and Route on Its Outcome |
| App action | App Action |
| Amount, in cents (or a run value, vars.…) | Amount, in Cents (or a run value, vars.…) |
| Due in | Due In |
| Expires after | Expires After |
| Keep going while | Keep Going While |
| Lapses after | Lapses After |
| Remind Signers on the platform's schedule | Remind Signers on the Platform's Schedule |
| Waits for a reply for | Waits for a Reply For |
| The to-do | The To-Do |
| Reminders while it is not done | Reminders While It Is Not Done |
| Reminders while it is unpaid | Reminders While It Is Unpaid |
| The invoice | The Invoice |
| The payment | The Payment |
| Score bands | Score Bands |
| Add a band | Add a Band |
| Try a score | Try a Score |
| Bands, highest first | Bands, Highest First |
| Show as lists | Show as Lists |
| Only the steps that differ | Only the Steps That Differ |
| Discard changes | Discard Changes |
| Payment request | Payment Request |
| Wait for event | Wait for Event |
| Call an app | Call an App |
| Set a value | Set a Value |
| People and approvals | People and Approvals |
| Apps and integrations | Apps and Integrations |
| Somebody decides | One Person Decides |
| Route by a value | Route by a Value |
| Wait, then chase | Wait, Then Chase |
| Two things at once | Two Things at Once |
| Run all N against this drawing | Run All N Against This Drawing |
| Simulate all N samples | Simulate All N Samples |
| Remove sample N | Remove Sample N |
| Remove it and everything after it (N steps) | Remove It and Everything After It (N steps) |
| Remove N steps | Remove N Steps |
| Arm name (optional; a step-code word) | Arm Name (optional; a step-code word) |
| Add a step (the List's last button) | Add a Step |
| Overview map | Overview Map |

The React Flow attribution is left showing: its guide asks that it be
removed only under a React Flow Pro subscription.

**1.24.0** (TypeScript: `@zavon/workflow-graph` 1.11.0, `@zavon/workflow-ui`
1.17.0; contract vectors and `contract/esign`; Go code unchanged, tag
`go/v1.24.0`): two composites with core's own action and core's own events.
A `signature` node (Signature Request) sends a copy of a request in core's
Signatures and waits: `<id>--send` calls `core.signature.request`, the wait
hears `core.signature.signed | declined | lapsed` on the request's reference,
lapsed is the default. An `email_reply` node (Email and Await Reply) sends an
email whose Reply-To is the run's own address and waits: `<id>--email` calls
`core.email.await_reply`, the wait hears `core.email.replied` and times out at
`wait` exactly; `no_reply` has no event and is always the default way. Neither
names an action or events. `@zavon/workflow-ui` offers them under People and
Messages with `SignatureInspector` / `signatureProblems` and
`EmailReplyInspector` / `emailReplyProblems`; `ACTION_SIGNATURE` and
`ACTION_EMAIL_REPLY` from `@zavon/workflow-graph`. `contract/esign/
signature-step.json` is the step's wire (its input, what core refuses at the
save, its events and their vars). Vectors `contract/graph/a-signature-*`,
`refused-a-signature-*`, `an-email-that-waits-for-a-reply`,
`refused-an-email-reply-*`.

**1.23.0** (TypeScript: `@zavon/workflow-graph` 1.10.0, `@zavon/workflow-ui`
1.16.0; contract vectors; Go code unchanged, tag `go/v1.23.0`): SMS by
SMSPortal — a notification core sends through the property's own SMSPortal
account, drawn as its own `sms` node and compiled to `notification
{channel: "sms" (or the node's "whatsapp"), via: "core", provider:
"smsportal", …}`. The same node sends a WhatsApp on that account's own
number with a template the account holds. `@zavon/workflow-ui` offers it
under Messages with `SmsInspector` (SMS or WhatsApp, the message with its
characters and parts, or the template and its parameters, the email it
falls back to) beside `Recipients`; `smsParts`, `smsProblems`,
`SMS_MAX_CHARS`. Vectors `contract/graph/an-sms-*.json` and
`a-whatsapp-under-the-propertys-smsportal-account.json`.

**1.22.0** (TypeScript: `@zavon/workflow-graph` 1.9.0, `@zavon/workflow-ui`
1.15.0; contract vectors; Go code unchanged, tag `go/v1.22.0`): Send a
WhatsApp on Zavon's shared number — a notification core sends itself, drawn
as its own `whatsapp` node and compiled to `notification {channel:
"whatsapp", via: "core", …}` (with a provider, or without `via`, it draws as
the notification it is). `@zavon/workflow-ui` offers it under Messages with
`WhatsAppInspector` (a shared template, a line per parameter after the
organisation's name, the email subject, the Open link) and `Recipients`
(the record's person, people in a var, numbers typed in; other sources
kept). New `contract/whatsapp/shared-templates.json`: the shared number's
templates a workflow may send, held to core's catalogue and to
`SHARED_WHATSAPP_TEMPLATES`. Vectors `contract/graph/a-whatsapp-*.json`.

**1.21.0** (Go unchanged; tag `go/v1.21.0` for the matching pair):
`@zavon/console-ui` 1.0.0 — the workflow board (lanes with keyset pages,
fade edges and the "N more" chip, Board/List, the board in the URL, the Move
dialog, bulk moves on one column, rule chips). New vectors under
`contract/boardquery`: `moves/` (the move rule), `pages/` (a lane's page
keys) and `url/` (the board in the URL). Unchanged packs keep their
versions.

**1.20.0** (TypeScript: `@zavon/workflow-graph` 1.8.0, `@zavon/workflow-ui`
1.14.0; contract vectors; Go code unchanged, tag `go/v1.20.0`): the Decide
node — core's `core.ai.decide` on a call step, drawn as its own `decide`
node and compiled to `call {action: "core.ai.decide", input: <the node's
config>}` (a call with any other part, a capture, draws as the call it is),
in sequence, in a fork's arm and in a loop's body; `ACTION_DECIDE`.
`@zavon/workflow-ui` offers it under Logic as "Decide With AI" with a
built-in inspector (`DecideInspector`, `decideProblems`): the record's fields
to read, one to eight questions — a choice, a score of 2 to 10 described
levels, or yes or no — each with its threshold, who confirms an answer the
AI is not sure of, and whether a form's sensitive answers are sent; a
condition after it is offered `steps.<id>.output.<key>.answer`. Vectors
`contract/graph/a-decide-*.json`, `contract/ai/tools/workflow.decide.json`
(the gateway tool, with Jev's own answer shapes under `_jev`), and
`ai_decision` (a review) in `contract/activity/types.json`.

**1.19.0** (Go and TypeScript: `merge3` text merging, additive; tag
`go/v1.19.0`; `@zavon/merge3` 1.1.0): `MergeOptions.Text` / `merge3(…, {
text })` merges named string fields token by token (diff3 over tokens), so
two people editing different words of one paragraph no longer conflict, and
a clash is narrowed to its words as the conflict's `chunks`. `MergeText`,
`Tokens`, `MaxTextCells` (Go); `mergeText`, `joinText`, `tokens`,
`MAX_TEXT_CELLS` (TypeScript). New vectors `contract/merge3/text-*.json`,
`text/tokens.json` and `text/random.json`. Without the option every merge is
byte for byte as before.

**1.18.0** (Go: `go/whatsapp`, additive; TypeScript unchanged; tag
`go/v1.18.0`): Embedded Signup's server half — `ExchangeCode` (the
30-second code for the organisation's business token, app id and secret,
no bearer) and `Register` (the number, with its six-digit PIN) — beside the
existing `Subscribe`; and `UploadHandle`, the Resumable Upload API's handle a
template's picture header names as its example (`UploadMedia`'s media id is
refused there). New `go/sharedwa`: a product's client for core's
`POST /api/whatsapp/messages` and `GET /api/whatsapp/shared` — booking
messages on the shared Zavon number for an organisation without its own.

**1.17.0** (Go: `go/whatsapp`, new; TypeScript unchanged; tag
`go/v1.17.0`): the WhatsApp Cloud API client core's shared Zavon number
sends with (`Send`, `SendText`, `UploadMedia`, `Templates`, `Submit`,
`Subscribe` with a per-account callback, `Number`), Meta's errors as
`*Error` with Meta's code, and the callback side (`VerifySignature`,
`Challenge`, `Parse` with incoming messages and button replies, `Keyword`
for STOP/START/HELP). `Param` makes text fit to be a template parameter;
`Digits` is a number as Meta names a person. Started from Reach's
`app/channels/meta_whatsapp`, which keeps its copy until next touched.

**1.16.0** (Go unchanged; tag `go/v1.16.0` for the matching pair):
`@zavon/workflow-ui` 1.13.0 — `ScoreBandsEditor`, the band editor: a score
scale's name, key and unit, its bands highest first (a starting score, a
label, a tone, a recommendation that flags the record), each range said in
words, the rules core applies said beside the field they are about, and
"Try a score" previewing the band it lands in through `@zavon/bands` (now a
peer dependency); the pure helpers `scaleProblems`, `sortedBands`,
`bandRanges`, `previewBand` and `nextBand`.

**1.15.0** (Go: `go/bands` and `go/emailcta`, new, and `go/wfclient`; tag
`go/v1.15.0`): `go/wfclient` gains `StartRun.Assignees`, `RunAssignees`,
`SetRunAssignees` and `InstallTemplate` (the CRM's follow-up tasks and data
requests); `band_of` in Go and `@zavon/bands` 1.0.0, held to
`contract/bands`; one button per email in Go and `@zavon/emailcta` 1.0.0,
held to `contract/emailcta`; `@zavon/workflow-ui` 1.12.0 — the step editor
as a path (the List tab numbers each step with its kind's icon and a line on
what it does; a step moves earlier or later on a straight run, and a "+"
between two steps or "Add a step" at the end opens one menu of the kinds;
the inspector's name is its heading and the code sits under Advanced; the
panels are an underline tab bar). New contract vectors: `deadlines`,
`waits`, `boardquery`, `activity`, the runs actor kind `participant`, and AI
tool vectors for the CRM tools, `shop.catalogue.enrich` v2 and
`reach.fields.suggest`. Unchanged packs keep their versions.

**1.14.0** (no Go change): `@zavon/tour` 1.2.0 — What's new opens by
itself for a returning person: `shouldAutoOpen` and `freshSince` (held to
`contract/whatsnew/`), `useWhatsNew({ autoOpen })` with `autoOpenDue`,
`openAuto`, `autoOpened`, `fresh` and `closeAuto`, the `auto_shown` receipt,
and `useAutoOpenWhatsNew` (no tour on screen, the first-run tour first).
Unchanged packs keep their versions.

**1.13.0** (Go: `go/aiclient`, new; tag `go/v1.13.0`): AI assistance.
`contract/ai/` wire vectors (invoke, status, jobs, feedback, errors and one
vector per tool, including `workflow.requirements.suggest`); `go/aiclient`,
a strict client for core's AI routes; `@zavon/assistant` 1.0.0 (AI controls
for React, which render nothing while AI is not configured or off); and
`@zavon/workflow-ui` 1.11.0 — `suggestRequirements` on the editor: "Suggest
requirements" on each review step, shown only when the host passes it, with
draft chips a person adds one by one or all at once. These were built as
1.11.0 before 1.12.0 shipped, so they release as 1.13.0.

**1.12.0** (no Go change; 1.11.0 is reserved; the packs are built from this release's commit):
`@zavon/step-gates` 1.0.0 — step requirements (a forward move out of a step
waits until its required fields are filled; backward and closing moves never
wait; an unknown key fails closed) and snooze (the grammar, the snoozed
filter with counts, the remembered toggle), held to `contract/stepgates`;
`@zavon/workflow-ui` 1.10.0 — "Required to move on" on every review step,
with chips from the host's catalogue (`requirementFields`), a field made in
place and a one-sentence preview. Unchanged packs keep their versions.

**1.10.0** (Go `go/v1.10.0`): `go/merge3` and `@zavon/merge3` 1.0.0 — the
three-way merge of ordered trees of keyed units, held to `contract/merge3`;
`@zavon/tour` 1.1.0 — a server store with an offline queue, step events,
`restart`, and What's new (`createAnnouncementsClient`, `useWhatsNew`).
Unchanged packs keep their versions.

## Development

```bash
cd go && gofmt -l . && go vet ./... && go test ./... -race
cd ts && npm ci && npm test
```

## Licence

Copyright © Zavon Holdings (Pty) Ltd. All rights reserved. No licence is granted to use,
copy, modify or distribute this code.
