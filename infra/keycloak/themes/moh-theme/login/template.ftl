<#macro registrationLayout bodyClass="" displayInfo=false displayMessage=true displayRequiredFields=false>
<!DOCTYPE html>
<html class="${properties.kcHtmlClass!}" lang="<#if locale??>${locale.currentLanguageTag}<#else>en</#if>">
<head>
    <meta charset="utf-8" />
    <meta http-equiv="Content-Type" content="text/html; charset=UTF-8" />
    <meta name="robots" content="noindex, nofollow" />
    <meta name="viewport" content="width=device-width,initial-scale=1" />
    <meta name="theme-color" content="#003d78" />

    <title>${msg("loginTitle",(realm.displayName!''))}</title>

    <#if properties.meta?has_content>
        <#list properties.meta?split(' ') as meta>
            <meta name="${meta?split('==')[0]}" content="${meta?split('==')[1]}" />
        </#list>
    </#if>

    <link rel="icon" href="${url.resourcesPath}/img/logo-mark.png" />
    <#if properties.stylesCommon?has_content>
        <#list properties.stylesCommon?split(' ') as style>
            <link rel="stylesheet" href="${url.resourcesCommonPath}/${style}" />
        </#list>
    </#if>
    <#if properties.styles?has_content>
        <#list properties.styles?split(' ') as style>
            <link rel="stylesheet" href="${url.resourcesPath}/${style}" />
        </#list>
    </#if>
    <script src="${url.resourcesPath}/js/login.js" defer></script>
</head>

<body class="moh-login-body ${bodyClass}">
    <div class="moh-flag-stripe" aria-hidden="true"><span></span><span></span><span></span></div>

    <div class="moh-shell">
        <aside class="moh-brand-panel">
            <div class="moh-brand-top">
                <div class="moh-logo-tile">
                    <img src="${url.resourcesPath}/img/logo-mark.png" alt="Coat of arms of Uganda" class="moh-logo" />
                </div>
                <div class="moh-brand-text">
                    <div class="moh-brand-kicker">Republic of Uganda</div>
                    <div class="moh-brand-name">Ministry of Health</div>
                    <div class="moh-brand-product">Integrated Health Portal</div>
                </div>
            </div>

            <div class="moh-brand-content">
                <h1>Secure access to connected health systems</h1>
                <p>
                    Sign in once to access approved Ministry of Health applications,
                    dashboards, and services.
                </p>

                <ul class="moh-feature-list">
                    <li>
                        <span class="moh-feature-icon" aria-hidden="true">
                            <svg viewBox="0 0 24 24"><path d="M12 2a5 5 0 0 1 5 5v3h1a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2v-8a2 2 0 0 1 2-2h1V7a5 5 0 0 1 5-5Zm0 2a3 3 0 0 0-3 3v3h6V7a3 3 0 0 0-3-3Z"/></svg>
                        </span>
                        <span><strong>Single sign-on</strong>One account for every approved system</span>
                    </li>
                    <li>
                        <span class="moh-feature-icon" aria-hidden="true">
                            <svg viewBox="0 0 24 24"><path d="M9 11a4 4 0 1 1 0-8 4 4 0 0 1 0 8Zm0 2c3.3 0 7 1.6 7 4v2a1 1 0 0 1-1 1H3a1 1 0 0 1-1-1v-2c0-2.4 3.7-4 7-4Zm8.5-4.5 1.4 1.4 3-3 1.1 1.1-4.1 4.1-2.5-2.5 1.1-1.1Z"/></svg>
                        </span>
                        <span><strong>Role-based access</strong>See only the applications you are authorised to use</span>
                    </li>
                    <li>
                        <span class="moh-feature-icon" aria-hidden="true">
                            <svg viewBox="0 0 24 24"><path d="M12 2 4 5v6c0 5 3.4 9.7 8 11 4.6-1.3 8-6 8-11V5l-8-3Zm-1.2 13.6-3.5-3.5 1.4-1.4 2.1 2.1 4.6-4.6 1.4 1.4-6 6Z"/></svg>
                        </span>
                        <span><strong>Session security</strong>Sessions are protected and activity is audited</span>
                    </li>
                </ul>
            </div>

            <div class="moh-brand-footer">
                © ${.now?string("yyyy")} Ministry of Health Uganda
            </div>
        </aside>

        <main class="moh-form-panel">
            <div class="moh-mobile-brand">
                <div class="moh-logo-tile moh-logo-tile-sm">
                    <img src="${url.resourcesPath}/img/logo-mark.png" alt="Coat of arms of Uganda" class="moh-logo" />
                </div>
                <div>
                    <div class="moh-brand-name">Ministry of Health</div>
                    <div class="moh-brand-product">Integrated Health Portal</div>
                </div>
            </div>

            <div class="moh-form-wrap">
                <div class="moh-form-card">
                    <#nested "header">

                    <#if displayMessage && message?has_content>
                        <div class="moh-alert moh-alert-${message.type}" role="<#if message.type = 'error'>alert<#else>status</#if>">
                            <span class="moh-alert-icon" aria-hidden="true"></span>
                            <span class="moh-alert-text">${kcSanitize(message.summary)?no_esc}</span>
                        </div>
                    </#if>

                    <#nested "form">

                    <#if displayInfo>
                        <div class="moh-info-block">
                            <#nested "info">
                        </div>
                    </#if>
                </div>

                <p class="moh-meta">
                    <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 2 4 5v6c0 5 3.4 9.7 8 11 4.6-1.3 8-6 8-11V5l-8-3Z"/></svg>
                    <span>Authorised users only. Activity may be monitored and audited.</span>
                </p>
            </div>

            <#include "footer.ftl">
        </main>
    </div>
</body>
</html>
</#macro>
