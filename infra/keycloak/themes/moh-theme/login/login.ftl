<#import "template.ftl" as layout>

<@layout.registrationLayout displayMessage=true; section>
    <#if section = "header">
        <div class="moh-form-header">
            <h2>${msg("signInTitle")}</h2>
            <p>${msg("loginInstruction")}</p>
        </div>
    <#elseif section = "form">
        <form id="kc-form-login" class="moh-form" action="${url.loginAction}" method="post" data-loading-form>
            <div class="moh-field">
                <label for="username" class="moh-label">
                    <#if !realm.loginWithEmailAllowed>
                        ${msg("username")}
                    <#elseif !realm.registrationEmailAsUsername>
                        ${msg("usernameOrEmail")}
                    <#else>
                        ${msg("email")}
                    </#if>
                </label>
                <div class="moh-input-wrap">
                    <svg class="moh-input-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 12a4.5 4.5 0 1 1 0-9 4.5 4.5 0 0 1 0 9Zm0 2c4 0 8 2 8 5v1a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1v-1c0-3 4-5 8-5Z"/></svg>
                    <input
                        id="username"
                        name="username"
                        type="text"
                        class="moh-input"
                        value="${(login.username!'')}"
                        autocomplete="username"
                        autocapitalize="none"
                        spellcheck="false"
                        <#if usernameEditDisabled??>disabled<#else>autofocus</#if>
                        <#if messagesPerField?? && messagesPerField.existsError('username','password')>aria-invalid="true"</#if>
                    />
                </div>
            </div>

            <div class="moh-field">
                <label for="password" class="moh-label">${msg("password")}</label>
                <div class="moh-input-wrap moh-password-wrap">
                    <svg class="moh-input-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 2a5 5 0 0 1 5 5v3h1a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2v-8a2 2 0 0 1 2-2h1V7a5 5 0 0 1 5-5Zm0 2a3 3 0 0 0-3 3v3h6V7a3 3 0 0 0-3-3Z"/></svg>
                    <input
                        id="password"
                        name="password"
                        type="password"
                        class="moh-input"
                        autocomplete="current-password"
                        data-caps-lock
                        <#if messagesPerField?? && messagesPerField.existsError('username','password')>aria-invalid="true"</#if>
                    />
                    <button
                        type="button"
                        class="moh-password-toggle"
                        data-password-toggle
                        data-password-target="password"
                        data-label-show="${msg("showPassword")}"
                        data-label-hide="${msg("hidePassword")}"
                        aria-label="${msg("showPassword")}"
                        aria-pressed="false"
                    ></button>
                </div>
                <p class="moh-caps-hint" data-caps-hint="password" hidden>${msg("capsLockOn")}</p>
            </div>

            <#if (realm.rememberMe && !usernameEditDisabled??) || realm.resetPasswordAllowed>
                <div class="moh-form-options">
                    <#if realm.rememberMe && !usernameEditDisabled??>
                        <label class="moh-checkbox">
                            <input id="rememberMe" name="rememberMe" type="checkbox"
                                   <#if login.rememberMe??>checked</#if> />
                            <span>${msg("rememberMe")}</span>
                        </label>
                    <#else>
                        <span></span>
                    </#if>
                    <#if realm.resetPasswordAllowed>
                        <a class="moh-inline-link" href="${url.loginResetCredentialsUrl}">
                            ${msg("doForgotPassword")}
                        </a>
                    </#if>
                </div>
            </#if>

            <input type="hidden" id="id-hidden-input" name="credentialId" <#if auth?? && auth.selectedCredential?has_content>value="${auth.selectedCredential}"</#if> />

            <div class="moh-actions">
                <button class="moh-primary-btn" name="login" id="kc-login" type="submit">
                    <span class="moh-btn-spinner" aria-hidden="true"></span>
                    <span class="moh-btn-label">${msg("doLogIn")}</span>
                </button>
            </div>

            <#if realm.password && realm.registrationAllowed && !registrationDisabled??>
                <p class="moh-register-prompt">
                    ${msg("noAccount")}
                    <a class="moh-inline-link" href="${url.registrationUrl}">${msg("doRegister")}</a>
                </p>
            </#if>

            <#if social.providers?? && social.providers?size gt 0>
                <div class="moh-divider"><span>${msg("orContinueWith")}</span></div>

                <div class="moh-idp-grid">
                    <#list social.providers as p>
                        <a id="social-${p.alias}" class="moh-idp-btn" href="${p.loginUrl}">
                            ${p.displayName}
                        </a>
                    </#list>
                </div>
            </#if>
        </form>
    </#if>
</@layout.registrationLayout>
