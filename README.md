# Retail Pulse Bangladesh

**Offline POS + ERP for Windows — built for Bangladeshi cash businesses.**

Retail Pulse Bangladesh is a self-built point-of-sale and business-management
software for grocery, stationery and other cash businesses. It runs fully
offline on a Windows PC: no internet, no monthly server bill, and no separate
database to install. One sign-in screen routes the owner to the **Admin
Panel** and staff to the **Sales Panel**, where billing starts immediately.

> **Status:** v2.1.0 fixed build (2026-12-29). The Windows installer is built
> but not code-signed, and the fixed build still needs a final test on a real
> Windows PC with a real receipt printer. See [Known limits](#known-limits).

![Retail Pulse](RetailPulse.png)

## Watch the ad video

[Watch the Retail Pulse ad video](Retail-Pulse-Bangladesh-Ad-Motion.mp4)



https://github.com/user-attachments/assets/a15e9e5a-b7f3-4670-8723-9a054e57dd4c




---

## Download & install

1. Download **`RetailPulse-Setup.exe`** from the GitHub **Releases** page of
   this repository.
2. Run it and choose the install location. Desktop and Start Menu shortcuts
   are created.
3. If Windows SmartScreen says *"unknown publisher"* (the app is not
   code-signed yet), click **More info → Run anyway**.
4. Sign in as Administrator with the initial password provided with the
   package, then **change it immediately** in
   *Loss Prevention & Ops → Controls → Administrator sign-in password*.
5. The software starts **empty** — no demo data. Admin adds shops/floors,
   categories, products, staff accounts and settings.

Installing a newer version over the old one keeps your data. Uninstalling
also keeps your data unless you choose to remove it.

---

## How it works

### One sign-in, two panels

| Account | Opens | Can see |
|---|---|---|
| **Admin** (owner) | Admin Panel | Everything: inventory, cost, profit, reports, staff, settings |
| **Staff** (created by Admin, own password) | Sales Panel | Billing only — never inventory cost, profit or sales totals |

There are no pre-made staff accounts. Staff cannot sign in until Admin
creates their account and sets their password in **Admin → Staff**.
Admin can also control, per staff account, which buttons that person may use
(Print, Settle, Hold, Discount, Price check, History, Due collect, Day
close, Return). Changes apply immediately — no re-login needed.

### Sales Panel (billing)

Designed for fast keyboard billing at the counter:

- **Search** floats related in-stock items first (type `p` and matching
  items appear, with price and stock quantity). Banglish/fuzzy matching is
  supported. Arrow keys move, **Enter** adds the item.
- Adding the same item again merges into one line. The selected bill line
  stays selected; **+/−** changes quantity with the line price updating live.
  Decimal quantities work for kg items.
- **Enter** on an empty search opens payment. **Cash** is the default;
  the dropdown offers Nagad, bKash, Card and Due, including split payment.
- **Received** is optional: leave it blank when the customer paid the exact
  amount, or type more and the change back is calculated and printed.
- Receipt shows shop logo/name, address, mobile, invoice number, item table
  (SL | Item | Qty | MRP | Rate | Amount), subtotal, VAT, discount, sales
  return, rounding, net payable, paid by method, due, change, date/time
  (Asia/Dhaka) and cashier name.
- Also included: discount with an Admin-set ceiling (above it needs manager
  approval), hold/recall bill, price check, bill history, return by customer
  name or invoice number (partial quantity supported), due collection, and
  a **LAST CUSTOMER** pill showing the previous bill / received / change.
- **Blind day close:** staff count the cash and submit the amount to Admin
  only. Staff never see the day's sales total; Admin matches it and records
  any short amount as a fine.

**Shortcuts:** `F1` search · `F5` refresh · `F6` return · `F9` manual
quantity · `F11` received · `F12` print · `Esc` back.
In the Received field, `Enter` or `Space` settles the bill.

### Admin Panel (owner control)

- **Dashboard** with sales/profit overview and configurable widgets.
- **Inventory:** products and services (services have no stock), custom
  categories, auto-generated product code with real **Code 128 barcode** and
  **QR** labels you can print, low-stock alerts, stock transfer between
  shops (stock really moves; overselling is blocked).
- **Shops & floors:** Admin sets any number of shops/floors (1, 5, 100) —
  nothing is fixed in code.
- **Staff:** accounts with salary, attendance, permissions and per-account
  button access; per-staff sales search and worker performance reports.
- **Customers & suppliers:** CRM (can be switched off), offers, customer
  due balances, supplier records and purchase orders with weighted-average
  costing.
- **Accounting:** date-to-date reports, cash drawer matching, per-day and
  extra costing (Admin only), detailed landed-cost calculator
  (transport/packaging/labour/overhead/wastage/margin), returns report per
  refund account, Excel/CSV export.
- **Loss prevention:** void/refund reasons, invoice sequence check,
  exception report, audit log, discount ceiling and manager approval.
- **Settings A–Z:** billing buttons (rename/hide/shortcut), payment
  accounts, tax/VAT, return rules, seller permissions, sidebar
  hide/small/large (`Ctrl+B`), and print settings (below).
- **Backup/restore** from the Admin panel.

### Printing

Receipts print **natively from the Go backend** — no browser print preview:

- Admin sets paper size (**58mm / 80mm / A4**), margin, font size, copies
  and the exact Windows printer name (blank = default printer).
- Thermal printers receive ESC/POS data directly through the Windows
  spooler, including the Retail Pulse logo bitmap and paper cut.
- **"Print receipt automatically after bill" ON** → settling prints at once.
  **OFF** → settle shows Done only, no print (useful for A4 shops).
  Manual Print / `F12` always prints; with no open bill it reprints the
  last receipt.

### Power-cut protection

The current bill and Admin forms auto-save continuously. If power goes or
the app closes, reopening restores exactly where you stopped.

### Owner password recovery

On first run the app creates **`OWNER-RECOVERY-KEY.txt`** in the data folder
(owner-only file permissions). If the Admin password is forgotten:
*Sign In → Forgot password? → name `Admin` → recovery key → new password.*
The key is single-use and rotates after every reset — copy the new file to a
safe place. Passwords are stored hashed, never in plain text. Staff who
forget their password send a request; Admin resets it for them.

---

## Architecture (from the source code)

Retail Pulse is a single Go program with the whole UI embedded inside it.
There is no separate frontend build and no external database server.

```mermaid
flowchart LR
    subgraph EXE["RetailPulse.exe (Go)"]
        UI["ui.html embedded<br/>sign-in shell + Admin panel<br/>+ Sales panel"]
        SRV["Local HTTP server<br/>127.0.0.1:8765"]
        API["/api/state · /api/print<br/>/api/backup · /api/health<br/>/api/recovery/reset"]
        PRN["Native print<br/>ESC/POS + Windows spooler"]
    end
    WIN["WebView2 native window<br/>(browser fallback)"] --> SRV
    SRV --> UI
    SRV --> API
    API --> DB[("retail-pulse.db<br/>SQLite, WAL")]
    API --> PRN --> PTR["58/80mm thermal or A4 printer"]
```

- **`main.go`** — starts the app: opens the SQLite database, serves the
  embedded `ui.html` and the JSON API on `127.0.0.1:8765`, then opens the
  native window. By default it listens **only on this PC**.
- **`ui.html`** — the single sign-in shell containing both panels
  (`admin.html` and `sales.html` are the panel sources it is built from).
  All business logic for billing, inventory, reports and settings lives in
  this embedded HTML/JavaScript, so the UI works with zero internet.
- **`window_windows.go`** — native Windows window via WebView2, with a
  browser fallback if the WebView2 runtime is missing.
- **`print.go` / `print_windows.go`** — builds ESC/POS receipt bytes
  (logo raster, aligned columns for 58mm/80mm/A4) and sends them to the
  named/default Windows printer through the spooler. No print dialog.
- **`recovery.go`** — owner recovery key file, password hashing and the
  loopback-only password-reset endpoint with fail lockout.
- **`installer/`** — the setup program: install-location wizard, shortcuts,
  registry entry, atomic update with rollback, and safe uninstall that
  keeps your data unless you choose otherwise.

### Data storage

- Everything is stored in **`retail-pulse.db`** (SQLite, WAL mode,
  `synchronous=FULL`) in the install/data folder. If that folder is
  read-only, the app falls back to a `RetailPulse` folder in the user home
  directory.
- The app state is kept as a JSON document in a key-value table (the source
  of truth), with mirror tables for products and sales plus indexes beside
  it for reporting. A backup copy is taken before any schema migration.
- Manual backup = copy `retail-pulse.db`. The Admin panel also has
  backup/restore, and `GET /api/backup` downloads a consistent copy.
- Draft bills/forms are saved on every input, which is what makes
  power-cut restore possible.

### Phone / laptop access (opt-in, off by default)

To manage from a phone or laptop on the same Wi-Fi, start the app with
`RETAILPULSE_LAN=1` and open `http://<PC-IP>:8765` on the phone. LAN access
to state/backup additionally requires the `RETAILPULSE_LAN_TOKEN` header,
and password recovery is always loopback-only. Keep LAN off on untrusted
networks.

**Cloud later:** the same app/API can move to a server when the business
scales, but that needs a server database, server-side login/permissions and
offline-to-cloud sync first. Do not put this offline build straight on the
internet.

---

## Build from source

Requirements: **Go 1.23+** (pure Go, no C compiler needed).

```bat
:: Windows
build.bat
```

```sh
# Linux/macOS (cross-compiles the Windows binaries)
./build.sh
```

Both scripts build `RetailPulse.exe`, copy it with the icon into
`installer/assets/`, then build `RetailPulse-Setup.exe` (version 2.1.0).
Manual commands are in [`BUILD.txt`](BUILD.txt).

Tests:

```sh
node tests/billing.test.js   # billing, search, barcode/QR, costing checks
go test ./...                # receipt logo bitmap test
```

## Repository layout

```
main.go                  App entry: server, API, database open/migrate
ui.html                  Embedded UI (sign-in + Admin + Sales panels)
admin.html / sales.html  Panel sources ui.html is built from
print.go                 Receipt building (ESC/POS, logo, alignment)
print_windows.go         Windows spooler printing
recovery.go              Owner recovery key + password hashing/reset
window_windows.go        Native WebView2 window
installer/               Setup program source
tests/                   Billing logic tests
MANUAL.md                Short user manual
CHANGELOG.md             Version history
FIXED-NOTES.md           2026-12-29 fixed-build notes
release/                 Built installer (also on the Releases page)
```

## Known limits

- Installer is **not code-signed** yet — SmartScreen will warn on first run.
- The fixed build is compiled and logic-tested, but still needs a final
  run on a **real Windows PC with a real printer** (silent thermal print
  and logo bitmap on paper are not yet verified on hardware).
- No auto-update yet; install the new setup over the old one (data is kept).
- Single-PC offline design: no cloud sync, no multi-branch live data yet.
- Deliberately **not** included: delivery, online orders, loyalty/gift
  cards, warranty, booking, table management, weight scale, multi-currency,
  AI features, e-commerce, warehouse, commission and third-party
  integrations.

## License

No license has been declared yet. All rights reserved by the owner until a
license file is added.
