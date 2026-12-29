# RetailPulse Fixed (2026-12-29)
Grocery + stationery only, simple. Original untouched; this is a copy.
Done: search all related/Banglish/fuzzy in-stock first, selected stays in search box (select-all, type to shift), +/- numpad in search box, dropdown wrap, inline side payment (no dim popup) default Cash/Admin defaultPaymentMethod, received blank exact/change, Due manual + customer due balance jog, F1 search F5 refresh F6 return F9 manual qty F11 received F12 print (F10 print too), receipt @page measure 58/80/A4 margin/font/copies from Admin, animation jitter reduced, BD date, invoice persistent sequence, settle stock/price/expiry validate, negative received block, manager discount approved flag, staff permission enforce (discount/return/due/dayclose/history buttons), return own-account sold-only + partial qty, due adjust on return, save-fail toast, draft save on every input, restore confirm+pre-backup+schema check, export bills+sales with formula escape, postMessage origin/source + admin-route guard, staff password hash (rp1, plain migration login still works), LAN state/backup loopback-only unless RETAILPULSE_LAN_TOKEN header, DB read error no overwrite, costsToday date filter, profit double-minus fix, payment dropdown flicker fix, kg decimal qty.
Not done/unverified: Windows exe build (no Go here), real printer direct silent print (browser dialog may still show; measure/copies applied), ESC/POS, signed installer/auto-update, full SQLite table migration (JSON blob remains), barcode/QR real encoding, purchase weighted-average/transfer ledger, full admin negative/duplicate validation, test suite.

## Correction 2026-12-29
- Preview rebuilt to match the original Sales Panel screenshot design (logo header, Search Item card, TRANSACTION total, Current Bill + Payment cards, green accent). No redesign.
- After selecting a product the search box clears; the bill line stays SELECTED and +/- changes its quantity.
- All UI text is professional English.

Design: exact original — CSS/layout/animation unchanged (verified identical style blocks vs original sales/admin/ui). Only functional fixes. Preview is the original Sales Panel with demo data seeded.

## Round 2 (2026-12-29)
- Purchase/PO/transfer by product ID (duplicate name safe), validation (qty>0, cost/paid>=0, paid<=total), weighted-average cost, stockByShop ledger, transfer really moves stock between shops (oversell blocked), sales adjust shop stock.
- Product validation: negative price/stock blocked, same name+shop duplicate blocked, import negative/duplicate skipped, code sequence persistent (barcode never reused).
- Real Code 128 barcode + real QR encoding (qrcode-generator, MIT, embedded offline) — scannable labels.
- Admin print on/off: "Print receipt automatically after bill" ON = direct print after bill, OFF = Done only no print (A4 shops). Manual Print/F12 always prints.
- Received field: Enter or Space = settle (Done/print per Admin setting).
- Installer version synced 2.1.0, atomic update with rollback (.bak restore, close-app message), safe uninstall folder verify.
- build.sh / build.bat build RetailPulse.exe + RetailPulse-Setup.exe. Windows exe BUILT here (11M/13M PE32+), not run on Windows.
- SQLite migration v2: products/sales mirror tables + indexes beside kv (kv source of truth, data unchanged), pre-migration backup file, mirror rebuilt on save. Tested live on Linux build: health, state save/load, mirror rows, user_version=2.
- tests/billing.test.js: 10 node tests pass (weighted avg, transfer, validation, Code128 checksum, QR, search p/alias, BD date, password hash).
Still unverified: running exe on real Windows, real printer silent print, signed installer/auto-update, ESC/POS.
- Admin round: audit keep 1000, duplicate staff/customer(phone)/supplier blocked, negative salary/due/cost blocked, add-stock weighted average, broken Delete Offer fixed, supplier delete confirm+audit, pay/collect negative guard, purchase/return/bill delete reverses stock+due, bills XSS escape, Reports last-7-days from real sales, CSV import proper quoted parser, admin reload staff-variable crash fixed.

## Receipt fix round (2026-12-29, user: receipt fix hoyni)
- Root cause: preview seed e autoPrint chilo na (OFF default, toggle dekha jeto na); direct print receipt overlay dekhiye 450ms pore print korto (overlay te atke thaka / Done chapte hoto); copies = bar bar window.print() dialog; receipt font #receiptSheet e boshto kintu .receipt 14px override korto; F12 bill na thakle last receipt reprint hoto na.
- ON (Admin: Print receipt automatically after bill): settle/Enter/Space/Print Receipt -> receipt off-screen render (overlay invisible + pointer-events none, atke thake na), Admin measure @page 58mm/80mm/A4 + margin + font (receiptBody te apply) + copies ONE print job e (duplicate page, bar bar dialog na), afterprint cleanup, search e focus fire. Settings settle er age refresh hoy (Admin bodlale reload lage na).
- OFF: settle -> Done toast, receipt overlay/print kichui ashe na (A4 dokan).
- F12/F10 manual: payment khola thakle settle+print, receipt khola thakle print, bill thakle payment, na hole last bill direct reprint.
- Preview: seed autoPrint ON + printerName POS-80 Thermal; Shortcut guide e Preview toggle (existing kv style, design unchanged) on/off test kora jay, reload niye apply hoy.
- ui.html embedded SALES_HTML_B64 regenerate kora (decode == sales.html verified).
- Silent print limitation: browser/WebView2 window.print() printer name select korte pare na, print dialog aste pare (computer er default printer use hobe; Admin printerName sudhu record). True silent = ESC/POS/native print, ekhono nai. Copies ek job e jay.
- Exe: ei round e Go toolchain ekhane nai, RetailPulse.exe/Setup ager build (receipt fix exe te nai) — build.bat chalale notun ui.html shoho rebuild hobe.

## Native silent print + Last Customer (2026-12-29)
- Windows print preview fix: window.print() puropuri baad. Go backend /api/print (loopback/token authorized) receipt lines + Admin settings (printer name, 58/80/A4, margin, font, copies) ney; Windows winspool OpenPrinter/StartDocPrinter RAW diye named/default printer e ESC/POS direct print (thermal cut shoho), A4 formatted text spooler e. Kono preview/setting dialog na.
- autoPrint ON: settle/Enter/Space/Print/F12 -> native print, overlay na. OFF: Done only. Native fail hole English toast, preview khulbe na.
- LAST CUSTOMER pill TRANSACTION er pashe same top-total style: Bill / Received / Back (due hole Due). Notun bill search entry ba first product add hole chole jay.
- Verify: JS syntax, 10/10 tests, go vet linux+windows, Windows exe+setup rebuild PE32+, Linux endpoint stub error test, CSS hash original identical, ui.html embedded == sales.html.
- Unverified: asol Windows PC te exe + asol printer e print (ekhane Windows/printer nai). Printer name Admin e exact Windows printer naam dite hobe, na dile default printer.

- Logo: Option 4 Cash Flow Pulse (light) applied to app icon PNG/ICO, sign-in, Admin/Sales panels, receipt and preview. Layout/CSS unchanged.

## Receipt format + per-account access + owner recovery (2026-12-29)
- Receipt like owner's sample structure (own Admin data, no copied shop): logo/shop, address, Mobile, Invoice No, SL|Item Name|Qty|MRP|Rate|Amount (name wraps), Items/Qty, Sub Total, +VAT, -Discount, -Sales Return, =Rounding (net rounded to taka), Net Payable, In Cash/In Card/Online by payment method, Total Paid, Due, Change, date time (29-Dec-2026 9:02:11 AM, Asia/Dhaka), By cashier, footer. Preview receipt same; native ESC/POS lines aligned 58mm(32)/80mm(48)/A4(80).
- Shortcut guide + MANUAL fixed: F1 search, F5 refresh, F6 return, F9 manual qty, F11 received, F12 print.
- Per-account access: Admin -> Staff -> Edit -> Button/access control checkboxes (Print/Settle/Hold/Discount/Price check/History/Due collect/Day close/Return) saved per employee.access; Sales canDo reads fresh account each check + storage event + 1s apply, buttons hide + actions/shortcuts guard, no re-login. Global sellerPermissions still master-off.
- Owner recovery: data folder OWNER-RECOVERY-KEY.txt created first run, owner-only (Windows ACL current user / 0600), single-use key rotates after reset, loopback-only /api/recovery/reset with fail lockout, adminPassword stored rp1 hash only (Admin save also hashes), staff cannot see plain. Guide in MANUAL.md + Forgot password flow.

## Receipt logo round (2026-12-29)
- Receipt top: boro Retail Pulse POS Terminal logo (96px preview) + "Retail Pulse" 34px + BANGLADESH, then shop name (Admin, default hole duplicate na)/address/mobile, solid rule, Invoice No, reference table/totals monospace.
- Native print: RetailPulse.png embedded, ESC/POS GS v0 raster bitmap centered (80mm 240 dots, 58mm 176) + double-size brand text. Go test TestReceiptLogoBitmap pass.
- Sample: receipt-sample.png/.txt render verify. Exe+Setup rebuild, ui.html sync, ZIP integrity pass.
- Unverified: asol Windows printer e bitmap print.
- Alignment round: header/logo/company-logo/address/mobile/invoice center, table SL/Item left Qty/MRP/Rate/Amount right fixed columns, totals label+value right, date/By left (reference). Native: company logo data-URL raster centered, margin pad full-width line alignment noshto kore na.
- Center round: receipt block 90% centered (max 360px), totals labels center, date/By center; native lines side-pad centered block (80mm 44 cols +2 pad, 58mm 30+1, A4 72+4), footer/date centered. Sample png/txt regenerated + visually verified.
