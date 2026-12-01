#!/usr/bin/env python3
"""Sign the local test user in to an application through the portal, over HTTP.

Drives the browser flow an application's portal sign-in uses: the app's
/api/v1/auth/sso/start, the Keycloak login form, and the app's callback. It
prints where the callback sends the person (or the refusal it returns), so an
application's sign-in checks, such as the portal access check, can be tested
without a browser. Local only. Credentials come from the env file that
local-platform-api.py wrote and are never printed.

  python3 infra/scripts/local-platform-signin.py http://localhost:8080
  python3 infra/scripts/local-platform-signin.py http://localhost:8080 --expect sso_error=denied

Exit status 0 when the callback's outcome matches --expect (default: any
redirect into the application, a completed sign-in), 1 otherwise.
"""
import argparse
import html
import http.cookiejar
import re
import ssl
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
LOOPBACK = {'localhost', '127.0.0.1', '::1'}
REDIRECTS = {301, 302, 303, 307, 308}


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        return None


def read_env(path):
    values = {}
    for line in path.read_text().splitlines():
        if '=' in line and not line.lstrip().startswith('#'):
            key, value = line.split('=', 1)
            values[key.strip()] = value.strip()
    return values


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument('origin', help='application origin, e.g. http://localhost:8080')
    parser.add_argument('--user-env', type=Path, default=ROOT / '.local-platform/test-user.env')
    parser.add_argument('--ca', type=Path, default=Path.home() / '.moh-dev-https/ca.crt',
                        help='CA that signed the local Keycloak certificate')
    parser.add_argument('--expect', default='', help='text the outcome must contain, e.g. sso_error=denied or '
                        'sso_portal_unavailable (default: a redirect that is not a refusal)')
    args = parser.parse_args()

    if urllib.parse.urlparse(args.origin).hostname not in LOOPBACK:
        raise SystemExit('the application must be on this machine')
    user = read_env(args.user_env)
    context = ssl.create_default_context(cafile=str(args.ca)) if args.ca.exists() else ssl.create_default_context()
    opener = urllib.request.build_opener(
        urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()),
        urllib.request.HTTPSHandler(context=context), NoRedirect())

    def send(url, data=None):
        request = urllib.request.Request(url, data=data)
        try:
            response = opener.open(request, timeout=30)
        except urllib.error.HTTPError as error:
            response = error
        body = response.read().decode('utf-8', 'replace')
        return response.status, response.headers.get('Location', ''), body

    status, location, _ = send(args.origin.rstrip('/') + '/api/v1/auth/sso/start')
    if status not in REDIRECTS or not location:
        raise SystemExit(f'start answered {status}, not a redirect to Keycloak')
    scopes = urllib.parse.parse_qs(urllib.parse.urlparse(location).query).get('scope', [''])[0]
    print(f'start -> Keycloak (scope: {scopes})')

    status, _, page = send(location)
    form = re.search(r'<form[^>]*id="kc-form-login"[^>]*action="([^"]+)"', page)
    if status != 200 or not form:
        raise SystemExit(f'Keycloak login page not found (HTTP {status})')
    status, location, page = send(html.unescape(form.group(1)), urllib.parse.urlencode({
        'username': user['PLATFORM_TEST_USERNAME'], 'password': user['PLATFORM_TEST_PASSWORD'], 'credentialId': '',
    }).encode())
    if status not in REDIRECTS or not location.startswith(args.origin.rstrip('/')):
        message = re.search(r'id="input-error[^"]*"[^>]*>\s*([^<]+)', page)
        raise SystemExit(f'Keycloak did not return to the app (HTTP {status}): '
                         + (message.group(1).strip() if message else 'check the user and required actions'))
    print('Keycloak sign-in -> app callback')

    status, location, body = send(location)
    code = re.search(r'"code"\s*:\s*"([^"]+)"', body)
    outcome = location or (code.group(1) if code else body[:120].replace('\n', ' '))
    print(f'callback -> HTTP {status} {outcome}')
    if args.expect:
        raise SystemExit(0 if args.expect in outcome else 1)
    raise SystemExit(0 if status in REDIRECTS and 'error' not in outcome else 1)


if __name__ == '__main__':
    main()
