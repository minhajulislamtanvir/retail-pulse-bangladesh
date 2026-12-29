# Retail Pulse Bangladesh — User Manual (short)

1. Open the software. Sign in with your name and password.
   Admin → Admin Panel. Staff → Sales Panel (billing starts at once).
2. Billing: type in Search (e.g. `p`), ↑↓ to move, Enter to add.
   Click a bill line, +/− changes quantity, price updates live.
   F9 = manual quantity. Enter (empty search) = payment. Cash is default; use the
   dropdown for Nagad/bKash/Card/Due. Received: leave blank if the
   customer paid exact; type more and change back shows on receipt.
   Print Receipt or Settle.
3. Shortcuts: F1 search, F5 refresh, F6 return, F9 manual quantity,
   F11 received, F12 print. Enter/Space after Received = settle.
   Arrow Up/Down + Enter = select product, +/− = quantity, Esc = back.
4. Day close: count cash, write the amount, submit to Admin only.
   You will not see sales totals — Admin matches and records any
   short/fine.
5. Admin: add products (QR code auto-created), categories, floors,
   shops, staff (set each staff sign-in password), check Reports →
   Worker Performance, export Excel, match cash drawer, set per-day
   costing. Everything custom can be added/deleted by Admin.
6. Power cut: reopen — your last bill/form is restored.
7. v2.0 Admin control: software starts empty — Admin adds everything.
   Settings → Billing control: rename/hide/shortcut billing buttons,
   print preview before print / after settle / never, payment
   accounts, tax, CRM on/off. Analytics & rules: dashboard widgets,
   costing rates, return rules, seller permissions.
   Add product or service (Sell as: product/service). Reports shows
   Returns report per refund account. Costing has a detailed
   landed-cost calculator.
8. Sidebar: topbar button or Ctrl+B = hide/show. Sidebar bottom or
   Settings → Sidebar: Small / Normal / Large. Drag the sidebar
   right edge to resize; double-click edge = normal.


## Receipt format
Shop logo/name, address and mobile come from Admin settings. Receipt shows
Invoice No, SL | Item Name | Qty | MRP | Rate | Amount, Items/Qty, Sub Total,
+ VAT, - Discount, - Sales Return, = Rounding, Net Payable,
In Cash / In Card / Online, Total Paid, Due, Change, date time and By cashier.
Admin print setting: paper 58mm/80mm/A4, margin, font, copies, printer name,
and direct print on/off (off = Done only, no print).

## Staff button / access control (per account)
Admin -> Staff -> Edit staff -> "Button / access control for this account":
tick which buttons that staff account can use (Print, Settle, Hold, Discount,
Price check, History, Due collect, Day close, Return). Save korlei Sales
Panel e sathe sathe apply hoy — staff ke abar login korte hoy na.
Global seller permissions (Settings) off thakle sobar jonno off thakbe.

## Admin password bhule gele (owner recovery)
Data folder e `OWNER-RECOVERY-KEY.txt` file ache — RetailPulse.exe er pasher
folder e, oi folder e lekha na gele user folder er `RetailPulse` folder e.
File ta owner-only (staff account khulte parbe na), bhitore recovery key.
Sign In screen e "Forgot password?" -> name `Admin` -> recovery key boshao ->
notun password dao. Reset er por key bodle notun key hobe, file ta abar dekhe
safe jaygay copy rekhe dao. Plain password kothao thake na (hash save hoy),
staff password dekhte pare na. Staff password bhule gele Admin reset kore dibe.
