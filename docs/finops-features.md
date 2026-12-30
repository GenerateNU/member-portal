# Generate FinOps: Feature Inventory

What the existing FinOps dashboard (`../finops`, commit `a6aa8ba`) does today, based on reading its source. The live app, spreadsheets and Slack workspace were not inspected. File paths are relative to the finops repo.

## Overview

FinOps is an internal Next.js app where Generate members request product orders and expense reimbursements against team budgets. Finance staff process those requests.

| Area | Who | Route |
| --- | --- | --- |
| Dashboard | All members | `/` |
| My orders | All members | `/orders` |
| Team orders | All members, scoped by roster | `/orders/team` |
| New order | All members | `/orders/new` |
| My reimbursements | All members | `/reimbursements` |
| New reimbursement | All members | `/reimbursements/new` |
| Manage reimbursements | Admin | `/manage/reimbursements` (`/manage` redirects here) |

### Where data lives

| Data | Store |
| --- | --- |
| Order requests | Google Sheet, `Order Requests` tab |
| Reimbursement requests | Google Sheet, `Reimbursements` tab |
| Current members, access, onboarding and space status | Google Sheet, `Official Roster` tab |
| Expense vouchers | Google Sheets files in a Drive folder, copied from a template |
| Receipts | One Drive folder per reimbursement |
| Member history | Postgres (Neon) |
| Budgets, vendors, purposes | Hardcoded in `lib/globals.ts` |

## 1. Sign-in and access

- Sign-in with Northeastern credentials through Microsoft Entra ID.
- The user's email must match a row in the Official Roster (case-insensitive). Sign-in is denied when there is no match or when `FinOps Access` is `FALSE`.
- `FinOps Access` holds the role: `member`, `pl` or `admin`. Multiple roles are separated with `|`. An unrecognized value still permits sign-in.
- NUID comes from Microsoft Graph (`employeeId`). Role, branch, team and position come from the roster.
- These are captured at login, so roster changes apply only after signing out and back in.
- Sessions without a position get a blocking "Please log out and back in" dialog.
- The error page has messages for configuration, access denied and expired requests, plus a link to the Slack help channel.

### Permissions

| Capability | Member | PL | Director | Admin |
| --- | --- | --- | --- | --- |
| Submit and view own orders and reimbursements | Yes | Yes | Yes | Yes |
| Use own branch and Shared budgets | Yes | Yes | Yes | Yes |
| Use Management budgets | No | No | Yes | Yes |
| Use all budgets | No | No | No | Yes |
| View team orders | Own team | Own team | Whole branch | By position, same as others |
| Budget Balances link | No | Yes | No | No |
| Manage reimbursements, member history | No | No | No | Yes |

Director comes from the roster `Position` field, not the role, so it combines with any role. Members whose branch is Management also get Management budgets. Admins see the Budget Balances link only if they also hold `pl`.

## 2. Dashboard

- Banner with the order placement schedule (set by environment variable).
- Time-of-day greeting using the member's preferred greeting name.
- **Quick actions:** new order, new reimbursement, get help in Slack, view orders, view reimbursements.

## 3. Orders

### Submit an order

| Field | Behavior |
| --- | --- |
| Name, email | Filled from the session, read-only |
| Purpose | Client Project Materials, Morale, Promotional Materials or Other |
| Budget | Searchable picker, see [Budgets](#5-budgets) |
| Product link | Required URL; triggers a link preview |
| Product description | Required, at least 3 characters; filled from the link |
| Vendor | 30 listed vendors plus Other; filled from the link |
| Unit cost | Non-negative number |
| Quantity | Defaults to 1 |

One request covers one product.

**Link preview:** fetches the product page and shows its title, site, description, image and favicon. It fills in the description (removing vendor names from the title) and selects the vendor by hostname. DigiKey and McMaster-Carr have special handling.

**On submit:**

1. The server validates the form and checks budget access.
2. A row is appended to the orders sheet with status `Pending Review`. Team and branch come from the chosen budget, not the requester.
3. The internal finance Slack channel is notified.
4. The requester gets a Slack DM with the request number, order schedule, help channel and a link to their orders.
5. A confirmation screen shows the request number, formatted `<budget code>-<sheet row>`, for example `SW-SW-01-42`.

Slack failures are logged and do not block submission.

### View orders

- **My orders:** requests matching the user's email.
- **Team orders:** requests for the user's branch and team, or the whole branch for directors. Also shows the requester. The roster team `X-Ray` is matched to the budget team `Automated X-Ray`.
- Columns: ID, budget (branch, team, purpose), item with product link, quantity and vendor, status, submitted date, cost. Cost shows the total if recorded, otherwise the expected unit cost.
- Read-only, with no search, filters, sorting or pagination.
- Empty states link to the new order form and the wiki.

## 4. Reimbursements

### Submit a reimbursement

| Field | Behavior |
| --- | --- |
| Name, email, NUID | Filled from the session, read-only; NUID must be 9 digits |
| Mailing address | Required, where the check is sent |
| Transaction date | Date picker, no future dates |
| Total | Amount requested; the form says to exclude sales tax except on prepared meals |
| Purpose, budget | Same as orders |
| Description | Required, at least 3 characters |
| Pre-approved | Checkbox shown when the total is over $75 and purpose is not Morale; informational, not required |
| Receipt acknowledgement | Must be checked in the form |

**On submit:**

1. The server validates the form and checks budget access.
2. A new expense voucher sheet is created from the template, shared with the finance owner account and moved to the vouchers folder.
3. The voucher is filled with purchaser details, expense details, supervisor, account code `73325` and an index code: `390255` for Client Project Materials, `368429` for everything else.
4. A receipts folder is created in Drive. Anyone with the link can edit it.
5. A row is appended to the reimbursements sheet with status `Missing Receipt`.
6. The internal finance Slack channel is notified.
7. The purchaser gets a Slack DM asking for the receipt, with upload and view-requests buttons.
8. A confirmation screen shows the request number, an upload button and the expected 3-4 week processing time.

The request number is the first letter of the branch, the first two of the team, then the sheet row, for example `SBO42`.

### Track reimbursements

- **My reimbursements** lists requests matching the user's email: ID, branch and team, purpose, status, purchase date, submitted date, amount and receipt link.
- Requests missing a receipt show a prompt linking to the upload folder.
- When a list loads, each `Missing Receipt` request it includes is checked in Drive. If its folder contains a file, the status changes to `In Review` in the sheet. There is no background job, so the status does not change until someone opens a list.

### Status lifecycle.

| Type | Set by the app | Set by hand in the sheet |
| --- | --- | --- |
| Orders | `Pending Review` | Everything after |
| Reimbursements | `Missing Receipt`, then `In Review` | Everything after |

The app displays whatever status text is in the sheet. The later status names are not defined in the code.

## 5. Budgets

- 38 hardcoded budget lines, each with a branch, sub-team, line item, code and allowed purposes.
- Branches: Shared, Management, Organizational Strategy, Hardware, Software, Data, Games.
- Line items include Project Materials, Morale, General Events, Merchandise, Showcase, Discretionary and Pre-Approved.
- The picker is disabled until a purpose is chosen, then shows only budgets that allow that purpose and that the user can access, grouped by branch.
- Changing the purpose clears the selected budget.
- The app does not track amounts, balances or spending. Balances are in an external sheet linked from the sidebar.
- Changing budgets, teams or vendors requires a code change and deploy.

## 6. Finance management (admin)

`/manage/reimbursements` has three sections:

- **All reimbursements:** every request, with requester, budget, purpose, status, dates, amount, and links to the voucher and receipts.
- **Expense vouchers:** files in the vouchers folder, with Drive IDs and open links.
- **Delete file:** permanently deletes a Drive file owned by the service account, given its 44-character ID. There is no confirmation step.

There is no admin view for all orders, and no way to approve, reject, edit or change the status of a request in the app.

## 7. Member history (admin)

### Member table

- One row per member per term, read from Postgres.
- Columns: first name, greeting, last name, pronouns, NUID, Northeastern and other emails, major, home college, graduation term, LinkedIn, term, branch, team, role, T-shirt size.
- Search across names, greeting, NUID, emails and major.
- Multi-select filters with their own search on major, college, graduation term, term, branch, team, role and T-shirt size. Active filters show as removable chips with Clear All.
- Sort, show or hide, pin and resize columns. First and last name are pinned by default.
- Virtualized rows and a row count.
- Row actions: copy member ID, view member.
- Table state debug toggle.

### Member detail

Shows name, greeting, Northeastern email and a table of memberships by term, branch, team and role.

Member history is read-only and separate from the Official Roster. Nothing in the repo syncs the two.

## 8. Slack

| Feature | Trigger | Recipient |
| --- | --- | --- |
| Order confirmation | Order submitted | Requester DM |
| Receipt request | Reimbursement submitted | Purchaser DM |
| New order | Order submitted | Internal finance channel |
| New reimbursement | Reimbursement submitted | Internal finance channel |
| Space access lookup | Slash command with an email | Command response |

The space access lookup returns the member's name, NUID and their Sherman lobby, Studio One and makerspace status, with a button to request access or report an issue.

No Slack message is sent when a request's status changes, and the receipt request is sent only once.

## 9. Navigation and shared UI

- Collapsible sidebar with Orders (Personal, Team), Reimbursements, Member History and Manage, plus shortcuts for new requests.
- Quicklinks: Wiki, Budget Balances (PL only), Ask a Question (Slack).
- User menu: Debug, Slack help, log out.
- Breadcrumbs, loading skeletons, toasts and responsive tables.

## 10. Unfinished or disabled

| Feature | State |
| --- | --- |
| Merged voucher and receipt PDF | Button is visible to admins but does nothing; implementation commented out |
| Upload members | Sidebar shortcut points to `/members/upload`, which has no page |
| Connect Slack profile | API route exists; banner disabled |
| Propose Expense quicklink | Commented out |
| Order failure DM | Written but never called |

## 11. Issues to avoid carrying over

### Security

These come from reading the code and were not tested against the running app.

- **File deletion has no permission check in its server action** (`manage/reimbursements/form-submit.tsx`). Only the page that shows the form checks for admin.
- **API routes do not check the caller.** `/api/permissions` returns the role, branch, team and position for any email, and `/api/slack/connect` can message any member.
- **The Slack slash command does not verify Slack's request signature**, so space access and NUIDs can be looked up by anyone who can reach the endpoint. It also posts to a `response_url` supplied in the request.
- **`/api/unfurl` fetches any URL it is given**, with no sign-in check or block on internal addresses.
- **Receipt folders are editable by anyone with the link.**
- **Submitted name, email and NUID are trusted from the form.** They are read-only in the browser but not compared with the session on the server.

### Behavior

- The Management Discretionary budget (`MG-DR-50`) cannot be selected, because its only allowed purpose is not in the purpose list.
- Request numbers in confirmations and Slack differ from the IDs in the tables, which are bare sheet row numbers. Inserting, deleting or sorting rows changes those IDs.
- Failures writing the request row are logged but the user still sees success.
- The receipt acknowledgement is enforced only in the browser.
- The order unit cost column can contain a total cost.
- Dates and greetings use the server's time zone in most places. The configured Eastern default only applies to `dayjs.tz()`, which the app does not call.
- `.env.example` omits `ORDER_REQUESTS_DB_FILE_ID`, `RECEIPTS_FOLDER_ID`, `SLACK_BOT_TOKEN`, `SLACK_SIGNING_SECRET`, `MY_ORDER_REQUESTS_LINK` and `MY_REIMBURSEMENT_REQUESTS_LINK`.

## 12. External dependencies

| Service | Used for |
| --- | --- |
| Microsoft Entra ID and Graph | Sign-in, NUID |
| Google Sheets and Drive (service account) | Requests, roster, vouchers, receipts |
| Neon Postgres | Member history |
| Slack | Notifications, slash command, support |
| Notion | Procurement and reimbursement guidance |
| Vercel | Hosting |
