---
"@moh-sso/microfrontend": minor
---

Add `ExtensionSlot`, which renders a slot's extension instances in order: each instance has its own loading state, error and retry, and render failures stay in their instance; instances keep their state across reordering, update in place when their settings change, and are unmounted when they leave the slot. Focus stays in the slot when the focused instance is removed, and the default layout is a responsive grid the host can tune or replace. The mounting adapter's element is now marked `data-extension-parcel`.
