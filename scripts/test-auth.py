#!/usr/bin/env python3
"""Run the auth example against a fresh PostgreSQL container and compiled server."""
import base64
import contextlib
import hashlib
import http.client
import json
import os
import secrets
import socket
import subprocess
import tempfile
import time
import unittest
from http.cookies import SimpleCookie
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def run(*args, **kwargs):
    return subprocess.run(args, check=True, text=True, **kwargs)


def wait_for(probe):
    for _ in range(150):
        if probe():
            return
        time.sleep(0.2)
    raise TimeoutError("Service did not become ready in 30 seconds")


@contextlib.contextmanager
def database():
    password = secrets.token_hex(24)
    env = dict(os.environ, POSTGRES_PASSWORD=password)
    container = run("docker", "run", "-d", "--rm", "-p", "127.0.0.1::5432",
                    "-e", "POSTGRES_PASSWORD", "postgres:17.7-alpine",
                    env=env, capture_output=True).stdout.strip()
    try:
        mapping = run("docker", "port", container, "5432/tcp", capture_output=True)
        port = mapping.stdout.strip().split(":")[-1]
        wait_for(lambda: subprocess.run(
            ["docker", "exec", container, "pg_isready", "-h", "127.0.0.1", "-U", "postgres"],
            capture_output=True).returncode == 0)
        yield container, f"postgres://postgres:{password}@127.0.0.1:{port}/postgres?sslmode=disable"
    finally:
        run("docker", "rm", "-f", container, stdout=subprocess.DEVNULL)


@contextlib.contextmanager
def server(binary, work, env, secure=False):
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        port = sock.getsockname()[1]
    addr = f"127.0.0.1:{port}"
    origin = "https://example.test" if secure else f"http://{addr}"
    config = dict(env, LISTEN_ADDR=addr, APP_ORIGIN=origin)
    proc = subprocess.Popen([binary], cwd=work, env=config, stdout=subprocess.DEVNULL)
    def ready():
        if proc.poll() is not None:
            raise RuntimeError("Server exited during startup")
        try:
            with socket.create_connection(("127.0.0.1", port), timeout=1):
                return True
        except OSError:
            return False
    try:
        wait_for(ready)
        yield port, origin
    finally:
        proc.terminate()
        proc.wait(timeout=10)


class AuthFlow(unittest.TestCase):
    def setUp(self):
        stack = contextlib.ExitStack()
        self.addCleanup(stack.close)
        self.work = Path(stack.enter_context(tempfile.TemporaryDirectory()))
        self.container, url = stack.enter_context(database())
        self.env = dict(os.environ, DATABASE_URL=url)
        for command in ("server", "migrate", "account"):
            run("go", "build", "-o", self.work / command, "./cmd/" + command, cwd=ROOT)
        self.command("migrate", "up")
        self.command("migrate", "down")
        self.assertEqual(self.sql("SELECT to_regclass('sessions') IS NULL"), "t")
        self.command("migrate", "up")
        self.password = secrets.token_hex(16)
        for role in ("member", "admin"):
            self.command("account", "-username", role, "-role", role, stdin=self.password)
        self.port, self.origin = stack.enter_context(server(self.work / "server", self.work, self.env))

    def command(self, name, *args, stdin=None):
        run(self.work / name, *args, env=self.env, cwd=self.work,
            input=stdin + "\n" if stdin else None)

    def sql(self, statement):
        return run("docker", "exec", "-i", self.container, "psql", "-XAt",
                   "-v", "ON_ERROR_STOP=1", "-U", "postgres", input=statement,
                   capture_output=True).stdout.strip()

    def request(self, method, path, status, *, body=None, origin=None, cookie=None):
        headers = {}
        if origin is not None:
            headers["Origin"] = origin
        if cookie:
            headers["Cookie"] = cookie
        payload = None
        if body is not None:
            headers["Content-Type"] = "application/json"
            payload = json.dumps(body)
        conn = http.client.HTTPConnection("127.0.0.1", self.port, timeout=5)
        try:
            conn.request(method, "/api/" + path, body=payload, headers=headers)
            response = conn.getresponse()
            data = response.read()
            self.assertEqual(response.getheader("Cache-Control"), "no-store")
            self.assertEqual(response.status, status, f"{method} /api/{path}")
            return response.getheader("Set-Cookie"), json.loads(data) if data else None
        finally:
            conn.close()

    def login(self, role, secure=False):
        header, body = self.request("POST", "login", 204, origin=self.origin,
                                    body={"username": role, "password": self.password})
        self.assertIsNone(body)
        cookie = SimpleCookie(header)["starter_session"]
        self.assertTrue(cookie["httponly"])
        self.assertEqual(bool(cookie["secure"]), secure)
        self.assertEqual(cookie["samesite"].lower(), "lax")
        self.assertEqual(cookie["path"], "/")
        self.assertEqual(cookie["domain"], "")
        self.assertTrue(0 < int(cookie["max-age"]) <= 8 * 3600)
        return cookie.key + "=" + cookie.value

    def test_authentication_and_permissions(self):
        self.request("GET", "projects", 401)
        self.request("GET", "session", 401, cookie="starter_session=unrecognized")
        login = {"username": "admin", "password": self.password}
        for origin in (None, "https://untrusted.example", "null"):
            self.request("POST", "login", 403, body=login, origin=origin)
        self.assertEqual(self.sql("SELECT count(*) FROM sessions"), "0")
        errors = []
        for name in ("admin", "no-such-user"):
            _, error = self.request("POST", "login", 401, origin=self.origin,
                                    body={"username": name, "password": "invalid-password"})
            errors.append(error["detail"])
        self.assertEqual(*errors)
        self.assertEqual(self.sql("SELECT count(*) FROM sessions"), "0")

        member = self.login("member")
        token = member.split("=", 1)[1]
        raw = base64.urlsafe_b64decode(token + "=" * (-len(token) % 4))
        self.assertEqual(len(raw), 32)
        stored = self.sql("SELECT encode(token_digest, 'hex') FROM sessions")
        self.assertTrue(stored == hashlib.sha256(raw).hexdigest(), "Expected a session digest")
        self.assertEqual(self.sql("SELECT count(*) FROM accounts WHERE password_hash LIKE '$2%'"), "2")
        _, identity = self.request("GET", "session", 200, cookie=member)
        self.assertEqual((identity["username"], identity["role"]), ("member", "member"))
        self.request("GET", "projects", 403, cookie=member)
        malformed = {"username": "member", "password": self.password, "role": "admin"}
        _, error = self.request("POST", "login", 422, body=malformed, origin=self.origin)
        self.assertTrue(self.password not in json.dumps(error), "Login errors must omit passwords")
        self.sql("UPDATE sessions SET expires_at = now() - interval '1 second'")
        self.request("GET", "session", 401, cookie=member)
        self.request("GET", "projects", 401, cookie=member)

        admin = self.login("admin")
        second = self.login("admin")
        self.assertTrue(admin != second, "Each login must issue a new token")
        self.sql("INSERT INTO projects (name) VALUES ('Auth test project')")
        _, result = self.request("GET", "projects", 200, cookie=admin)
        self.assertEqual([p["name"] for p in result["projects"]], ["Auth test project"])
        self.sql("UPDATE accounts SET role = 'member' WHERE username = 'admin'")
        self.request("GET", "projects", 403, cookie=admin)
        self.sql("UPDATE accounts SET role = 'admin' WHERE username = 'admin'")
        for origin in (None, "https://untrusted.example"):
            self.request("POST", "logout", 403, origin=origin, cookie=admin)
        self.request("GET", "session", 200, cookie=admin)
        cleared, _ = self.request("POST", "logout", 204, origin=self.origin, cookie=admin)
        self.assertEqual(SimpleCookie(cleared)["starter_session"]["max-age"], "0")
        self.request("GET", "session", 401, cookie=admin)
        self.request("GET", "projects", 401, cookie=admin)

        with server(self.work / "server", self.work, self.env, secure=True) as https:
            self.port, self.origin = https
            self.login("admin", secure=True)


if __name__ == "__main__":
    unittest.main(verbosity=2)
