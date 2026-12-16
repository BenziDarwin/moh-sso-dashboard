#!/usr/bin/env python3
"""Throwaway Keycloak for testing a connected application on a laptop.

Starts Keycloak 26.0.5 over HTTPS (a throwaway certificate) with one realm,
ts-lab style, holding everything the identity-sync contract and portal
sign-in need for one application:

  <app>                    confidential client: code flow + PKCE, the
                           <app>_roles ID-token mapper, back-channel logout,
                           roles <app>_access and identity_sync
  <app>-identity-sync      the sync client (audience <app>, role identity_sync)
  lab-other-service        another service client with <app> in aud (expects 403)
  lab-plain-service        a service client without <app> in aud (expects 401)
  lab.user / lab.noaccess  a user with <app>_access and one without

Every secret and password here is a fake fixture value, valid only in the lab.

  python3 infra/scripts/app-auth-lab.py up --app my-app --origin http://127.0.0.1:8081
  python3 infra/scripts/app-auth-lab.py conformance --app my-app --origin http://127.0.0.1:8081 \\
      --linkable 18,19 --ineligible 20
  python3 infra/scripts/app-auth-lab.py down --app my-app

See docs/integrations/build-a-connected-application.md.
"""

import argparse
import base64
import json
import os
import pathlib
import shutil
import subprocess
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
import ssl

KEYCLOAK_IMAGE = "quay.io/keycloak/keycloak:26.0.5"
REALM = "lab"
PASSWORD = "Lab-Fixture-Only-1"
ADMIN_PASSWORD = "lab-fake-admin"
REPO = pathlib.Path(__file__).resolve().parents[2]


def secret(name):
    return f"lab-fake-{name}-secret"


def lab_dir(args):
    return pathlib.Path(args.dir or REPO / ".app-auth-lab" / args.app).resolve()


def container(args):
    return f"app-auth-lab-{args.app}"


def issuer(args):
    return f"https://localhost:{args.port}/realms/{REALM}"


def backchannel_url(origin):
    # Keycloak runs in a container: reach the host's loopback through Docker's alias.
    u = urllib.parse.urlsplit(origin)
    host = "host.docker.internal" if u.hostname in ("127.0.0.1", "localhost", "::1") else u.hostname
    port = f":{u.port}" if u.port else ""
    return f"{u.scheme}://{host}{port}/auth/sso/backchannel-logout"


def realm(app, origin, callback_path):
    sync = app + "-identity-sync"
    audience = {"name": "audience", "protocol": "openid-connect", "protocolMapper": "oidc-audience-mapper",
                "config": {"included.client.audience": app, "id.token.claim": "false", "access.token.claim": "true"}}

    def service(client_id, mappers, roles_optional=False):
        client = {"clientId": client_id, "enabled": True, "publicClient": False, "secret": secret(client_id),
                  "serviceAccountsEnabled": True, "standardFlowEnabled": False, "directAccessGrantsEnabled": False,
                  "protocolMappers": mappers}
        if roles_optional:
            # One client gives both a token with identity_sync (scope=roles)
            # and one without it, for the suite's missing-role check.
            client["defaultClientScopes"] = ["profile", "email", "basic"]
            client["optionalClientScopes"] = ["roles"]
        return client

    def user(name, roles):
        return {"username": name, "email": f"{name}@example.org", "emailVerified": True, "enabled": True,
                "firstName": "Lab", "lastName": name.split(".")[-1].title(),
                "credentials": [{"type": "password", "value": PASSWORD, "temporary": False}],
                "clientRoles": {app: roles} if roles else {}}

    return {
        "realm": REALM, "enabled": True, "accessTokenLifespan": 1800,
        "clients": [
            {"clientId": app, "enabled": True, "publicClient": False, "secret": secret(app),
             "standardFlowEnabled": True,
             # Password grants only so the lab can mint a user token for the suite.
             "directAccessGrantsEnabled": True,
             "redirectUris": [origin + callback_path], "webOrigins": [origin],
             "attributes": {"pkce.code.challenge.method": "S256", "post.logout.redirect.uris": origin + "/login",
                            "backchannel.logout.url": backchannel_url(origin),
                            "backchannel.logout.session.required": "true"},
             "protocolMappers": [
                 {"name": "access roles", "protocol": "openid-connect",
                  "protocolMapper": "oidc-usermodel-client-role-mapper",
                  "config": {"usermodel.clientRoleMapping.clientId": app, "claim.name": app + "_roles",
                             "multivalued": "true", "jsonType.label": "String", "id.token.claim": "true",
                             "access.token.claim": "false", "userinfo.token.claim": "false"}},
                 audience]},
            service(sync, [audience], roles_optional=True),
            service("lab-other-service", [audience]),
            service("lab-plain-service", []),
        ],
        "roles": {"client": {app: [{"name": app + "_access"}, {"name": "identity_sync"}]}},
        "users": [
            {"username": "service-account-" + sync, "enabled": True, "serviceAccountClientId": sync,
             "clientRoles": {app: ["identity_sync"]}},
            {"username": "service-account-lab-other-service", "enabled": True,
             "serviceAccountClientId": "lab-other-service", "clientRoles": {app: ["identity_sync"]}},
            {"username": "service-account-lab-plain-service", "enabled": True,
             "serviceAccountClientId": "lab-plain-service"},
            user("lab.user", [app + "_access"]),
            user("lab.noaccess", []),
        ],
    }


def run(*cmd, **kw):
    return subprocess.run(cmd, check=True, **kw)


def tls_context(d):
    return ssl.create_default_context(cafile=str(d / "ca.crt"))


def token(args, d, **form):
    url = issuer(args) + "/protocol/openid-connect/token"
    body = urllib.parse.urlencode(form).encode()
    with urllib.request.urlopen(urllib.request.Request(url, body), context=tls_context(d), timeout=15) as r:
        return json.load(r)["access_token"]


def cmd_up(args):
    for tool in ("docker", "openssl"):
        if not shutil.which(tool):
            sys.exit(f"{tool} is required")
    d = lab_dir(args)
    d.mkdir(parents=True, exist_ok=True)
    run("openssl", "req", "-x509", "-newkey", "rsa:2048", "-nodes", "-days", "7", "-subj", "/CN=localhost",
        "-addext", "subjectAltName=DNS:localhost,IP:127.0.0.1",
        "-keyout", str(d / "tls.key"), "-out", str(d / "ca.crt"), capture_output=True)
    os.chmod(d / "tls.key", 0o644)  # read by Keycloak's user inside the container
    (d / "realm.json").write_text(json.dumps(realm(args.app, args.origin, args.callback_path), indent=1))
    subprocess.run(["docker", "rm", "-f", container(args)], capture_output=True)
    run("docker", "run", "-d", "--name", container(args), "-p", f"127.0.0.1:{args.port}:8443",
        "--add-host", "host.docker.internal:host-gateway",
        "-e", "KC_BOOTSTRAP_ADMIN_USERNAME=admin", "-e", f"KC_BOOTSTRAP_ADMIN_PASSWORD={ADMIN_PASSWORD}",
        "-v", f"{d / 'realm.json'}:/opt/keycloak/data/import/realm.json:ro",
        "-v", f"{d / 'ca.crt'}:/etc/kc/tls.crt:ro", "-v", f"{d / 'tls.key'}:/etc/kc/tls.key:ro",
        KEYCLOAK_IMAGE, "start-dev", "--import-realm", "--https-port", "8443",
        "--https-certificate-file", "/etc/kc/tls.crt", "--https-certificate-key-file", "/etc/kc/tls.key",
        "--hostname", f"https://localhost:{args.port}", capture_output=True)
    discovery = issuer(args) + "/.well-known/openid-configuration"
    for _ in range(90):
        try:
            urllib.request.urlopen(discovery, context=tls_context(d), timeout=3).close()
            break
        except (urllib.error.URLError, ConnectionError, OSError):
            time.sleep(2)
    else:
        sys.exit(f"Keycloak did not come up; see: docker logs {container(args)}")
    env = {
        "PORTAL_SSO_ENABLED": "true",
        "OIDC_ISSUER": issuer(args),
        "OIDC_CLIENT_ID": args.app,
        "OIDC_CLIENT_SECRET": secret(args.app),
        "IDENTITY_SYNC_CLIENT_ID": args.app + "-identity-sync",
        "OIDC_CA_FILE": str(d / "ca.crt"),
        "APP_BASE_URL": args.origin,
        "IDENTITY_SYNC_TEST_PROBE": "1",
    }
    (d / "app.env").write_text("".join(f"export {k}={v}\n" for k, v in env.items()))
    print(f"Keycloak is up: {issuer(args)}")
    print(f"Admin console: https://localhost:{args.port}/admin (admin / {ADMIN_PASSWORD})")
    print(f"Users: lab.user (has {args.app}_access), lab.noaccess; password {PASSWORD}")
    print(f"App settings: source {d / 'app.env'}")


def cmd_tokens(args):
    d = lab_dir(args)
    app, sync = args.app, args.app + "-identity-sync"
    cc = lambda client, **extra: token(args, d, grant_type="client_credentials", client_id=client,
                                       client_secret=secret(client), **extra)
    tokens = {
        "IDENTITY_SYNC_TOKEN": cc(sync, scope="roles"),
        "IDENTITY_SYNC_MISSING_ROLE_TOKEN": cc(sync),
        "IDENTITY_SYNC_OTHER_CLIENT_TOKEN": cc("lab-other-service"),
        "IDENTITY_SYNC_WRONG_AUDIENCE_TOKEN": cc("lab-plain-service"),
        "IDENTITY_SYNC_USER_TOKEN": token(args, d, grant_type="password", client_id=app, client_secret=secret(app),
                                          username="lab.user", password=PASSWORD, scope="openid"),
        # Signed by nobody: the app must answer 401.
        "IDENTITY_SYNC_EXPIRED_TOKEN": "eyJhbGciOiJSUzI1NiJ9." + base64.urlsafe_b64encode(b'{"exp":1}').decode().rstrip("=") + ".c2ln",
    }
    return tokens


def cmd_conformance(args):
    d = lab_dir(args)
    fixtures = {"application": args.app, "issuer": issuer(args),
                "linkableAccounts": args.linkable.split(","), "ineligibleAccount": args.ineligible}
    (d / "fixtures.json").write_text(json.dumps(fixtures))
    env = {**os.environ, **cmd_tokens(args)}
    base = ["go", "run", "./cmd/cli", "identity-sync", "conformance", "--origin", args.origin,
            "--fixtures", str(d / "fixtures.json"), "--probe"]
    if args.origin.startswith("http://"):
        base.append("--allow-http")
    print("Note: the suite links the linkable accounts to synthetic subjects. Clear those links before reusing them.",
          file=sys.stderr)
    sys.exit(subprocess.run(base, cwd=REPO / "backend", env=env).returncode)


def cmd_down(args):
    subprocess.run(["docker", "rm", "-f", container(args)], capture_output=True)
    shutil.rmtree(lab_dir(args), ignore_errors=True)
    print("Removed the lab Keycloak and its files.")


def main():
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = p.add_subparsers(dest="command", required=True)
    for name in ("up", "conformance", "down"):
        s = sub.add_parser(name)
        s.add_argument("--app", required=True, help="the application's Keycloak client ID")
        s.add_argument("--port", type=int, default=18443, help="Keycloak HTTPS port on 127.0.0.1")
        s.add_argument("--dir", help="where lab files go (default .app-auth-lab/<app>, git-ignored)")
        if name in ("up", "conformance"):
            s.add_argument("--origin", required=True, help="the app's origin, e.g. http://127.0.0.1:8081")
        if name == "up":
            s.add_argument("--callback-path", default="/auth/sso/callback")
        if name == "conformance":
            s.add_argument("--linkable", required=True, help="two eligible, unlinked account IDs, comma-separated")
            s.add_argument("--ineligible", required=True, help="an existing account that must not be linkable")
    args = p.parse_args()
    {"up": cmd_up, "conformance": cmd_conformance, "down": cmd_down}[args.command](args)


if __name__ == "__main__":
    main()
