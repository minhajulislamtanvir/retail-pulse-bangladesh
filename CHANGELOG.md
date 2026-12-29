# Changelog
## 2.1.0 — 2026-12-25
- Admin sidebar hide / small / large: topbar button or Ctrl+B hides/shows the sidebar; Small (icons only) / Normal / Large buttons at the sidebar bottom and in Settings; drag the sidebar right edge to any size (double-click = normal). Choice saved on this computer. Design otherwise unchanged.
## 2.0.0 — 2026-12-25
- Design unchanged (exact existing design, internal features only).
- Empty start: no demo data — Admin adds everything.
- Settings A-Z Admin control: billing buttons (rename/hide/shortcut), print preview (before print / after settle / never), payment accounts, tax/VAT, CRM optional on/off, analytics dashboard widgets, costing rates, return rules, seller permissions.
- Product + service selling (service has no stock).
- Returns report in Reports: total return + refund per account + per staff, Returns Excel.
- Detailed costing calculator (transport/packaging/labour/overhead/wastage/margin) + costing breakdown.
## 1.4.0 — 2026-12-25
- Back navigation in every section: Apple-style animated Back button + breadcrumb in Admin (slide-in forward, slide-back on return, Esc / Alt+Left goes back, modal closes first) and Sales sheets (Back button + Billing breadcrumb, Esc / Alt+Left). Navigation history remembers where you came from.
## 1.3.0 — 2026-12-25
- Fixed billing search showing ৳0 / no stock amount for Admin-added stock: Admin saves sell price as `sell`, Sales now reads it. Search results always show stock quantity (In stock · N unit). Sales refreshes shared data before every search, so newly added stock appears immediately.
## 1.1.0 — 2026-12-25
Clean professional sign-in: no account hints on the sign-in screen,
no pre-made staff accounts — only accounts Admin creates (with a
password Admin sets) can sign in. Administrator password can be
changed in Controls. Smoother Apple-style button motion and
optimized transitions (GPU transforms, no global transitions).
## 1.0.0 — 2026-12-25
First actual Windows software build of Retail Pulse Bangladesh:
offline POS+ERP, one sign-in (Admin/Staff), SQLite storage,
auto-save draft power-cut restore, native window (WebView2 with
browser fallback), installer with location choice + shortcuts,
LAN/phone ready (opt-in), cloud-ready API documented.

## 1.2.0 — 2026-12-25
- Fixed installer deleting the freshly installed RetailPulse.exe (shortcuts pointed at a missing file, so the software did not open).
- Data folder now falls back to the user home folder when the install folder is read-only (same method as Personal Business ERP v4.1); errors show a message box and write retail-pulse.log instead of dying silently.
- Browser fallback tries a second opener if the first fails.
