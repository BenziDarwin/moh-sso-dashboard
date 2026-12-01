// Password visibility toggle.
document.addEventListener("click", function (event) {
  const toggle = event.target.closest("[data-password-toggle]");

  if (!toggle) {
    return;
  }

  event.preventDefault();

  const targetId = toggle.getAttribute("data-password-target") || "password";
  const password = document.getElementById(targetId);

  if (!password) {
    return;
  }

  const reveal = password.getAttribute("type") === "password";
  password.setAttribute("type", reveal ? "text" : "password");
  toggle.classList.toggle("is-visible", reveal);
  toggle.setAttribute("aria-pressed", reveal ? "true" : "false");
  toggle.setAttribute(
    "aria-label",
    reveal
      ? toggle.getAttribute("data-label-hide") || "Hide password"
      : toggle.getAttribute("data-label-show") || "Show password"
  );
  password.focus();
});

// Caps Lock warning on password fields.
function updateCapsHint(event) {
  const input = event.target;

  if (!input.matches || !input.matches("[data-caps-lock]") || !event.getModifierState) {
    return;
  }

  const hint = document.querySelector('[data-caps-hint="' + input.id + '"]');

  if (hint) {
    hint.hidden = !event.getModifierState("CapsLock");
  }
}

document.addEventListener("keydown", updateCapsHint);
document.addEventListener("keyup", updateCapsHint);
document.addEventListener(
  "blur",
  function (event) {
    if (event.target.matches && event.target.matches("[data-caps-lock]")) {
      const hint = document.querySelector('[data-caps-hint="' + event.target.id + '"]');
      if (hint) {
        hint.hidden = true;
      }
    }
  },
  true
);

// Show a busy state and block double submits. The button is not disabled,
// so its name/value is still sent with the form.
document.addEventListener("submit", function (event) {
  const form = event.target;

  if (!form.matches("[data-loading-form]")) {
    return;
  }

  if (form.dataset.submitting === "true") {
    event.preventDefault();
    return;
  }

  form.dataset.submitting = "true";

  const button = event.submitter || form.querySelector('button[type="submit"]');

  if (button) {
    button.classList.add("is-loading");
    button.setAttribute("aria-busy", "true");
  }
});

// Clear the busy state if the page is restored from the back/forward cache.
window.addEventListener("pageshow", function (event) {
  if (!event.persisted) {
    return;
  }

  document.querySelectorAll("[data-loading-form]").forEach(function (form) {
    delete form.dataset.submitting;
  });
  document.querySelectorAll(".is-loading").forEach(function (button) {
    button.classList.remove("is-loading");
    button.removeAttribute("aria-busy");
  });
});
