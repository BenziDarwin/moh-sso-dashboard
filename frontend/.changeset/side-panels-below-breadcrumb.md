---
"@moh-sso/shell": patch
"@moh-sso/users": patch
"@moh-sso/documents": patch
"@moh-sso/report-scheduler": patch
"@moh-sso/ui": patch
---

Side panels are all the same width now, the one Announcements uses (28rem), so panels that opened small (account, admin navigation) or large (notifications, systems, documents, templates, report scheduler, user access) match the rest. Panels open right below the breadcrumb bar, which keeps its full width beside a docked panel; on pages without a breadcrumb bar they open below the header. Narrow-screen overlays open below the breadcrumb bar too. A maximized or narrow-screen overlay still dims the whole screen, header included, so nothing behind it looks clickable. A panel opened while another was maximized now starts at its own size, and a panel without the maximize button can't be left maximized.
