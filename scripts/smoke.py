"""Exercise built CLIs using only synthetic browser data."""

import json
import os
from pathlib import Path
import sqlite3
import subprocess
import sys
import tempfile


def main():
    binaries = Path(sys.argv[1]).resolve()
    expected_version = sys.argv[2] if len(sys.argv) > 2 else None
    with tempfile.TemporaryDirectory(prefix="metcli-smoke-") as temporary:
        fixture = Path(temporary)
        database = fixture / "Cookies"
        with sqlite3.connect(database) as connection:
            connection.execute("CREATE TABLE meta(key TEXT PRIMARY KEY, value TEXT)")
            connection.execute("INSERT INTO meta VALUES('version', '30')")
            connection.execute(
                "CREATE TABLE cookies(host_key TEXT, name TEXT, path TEXT, "
                "value TEXT, encrypted_value BLOB, expires_utc INTEGER, "
                "is_secure INTEGER, is_httponly INTEGER, samesite INTEGER)"
            )
            connection.executemany(
                "INSERT INTO cookies VALUES(?, ?, '/', ?, X'', 0, 1, 1, 1)",
                [
                    (".instagram.com", "sessionid", "synthetic-session"),
                    (".instagram.com", "csrftoken", "synthetic-csrf"),
                    (".example.com", "sessionid", "excluded-domain"),
                ],
            )

        # The supported override prevents OS credential-store access.
        environment = dict(
            os.environ, HOME=temporary, XDG_CONFIG_HOME=temporary,
            USERPROFILE=temporary, LOCALAPPDATA=temporary, APPDATA=temporary,
            GOOKIE_CHROME_SAFE_STORAGE_PASSWORD="synthetic-only",
        )

        def run(name, *arguments):
            result = subprocess.run(
                [str(binaries / name), *arguments],
                env=environment,
                text=True,
                capture_output=True,
                timeout=15,
                check=True,
            )
            if result.stderr:
                raise RuntimeError(f"{name} emitted unexpected diagnostics: {result.stderr}")
            return result.stdout

        for name in ("metcli", "ig-profile", "ig-cookies"):
            if "Usage:" not in run(name, "--help"):
                raise RuntimeError(f"{name} help is missing usage")
            version = run(name, "--version").strip()
            if expected_version is not None and version != f"{name} {expected_version}":
                raise RuntimeError(f"{name} version differs from {expected_version}: {version}")

        for command in ("", "profile", "feed", "urls", "home"):
            args = ["instagram"] + ([command] if command else [])
            if "Usage:" not in run("metcli", *args, "--help"):
                raise RuntimeError("missing Instagram command help")

        def reject(name, args, field):
            result = subprocess.run(
                [str(binaries / name), *args], env=environment, cwd=fixture,
                text=True, capture_output=True, timeout=15,
            )
            if not result.returncode or field not in result.stderr:
                raise RuntimeError(f"{name} did not reject invalid {field}")

        for name, args, options in (
            ("ig-cookies", [], ["profile", "names", "out"]),
            ("ig-profile", ["--user", "example"], ["profile", "names", "user"]),
            ("metcli", ["instagram", "profile", "example"], ["profile", "names"]),
            ("metcli", ["instagram", "feed", "example"], ["profile", "names", "source"]),
            ("metcli", ["instagram", "urls", "example"], ["profile", "names", "source"]),
            ("metcli", ["instagram", "home"], ["profile", "names"]),
        ):
            for option in options:
                flag = "--" + option
                for suffix in ([flag, ""], [flag, "  "], [flag + "="], [flag]):
                    reject(name, [*args, *suffix], option)
            reject(name, [*args, "--names", "a, "], "names")
        reject("ig-cookies", ["--out", "--json"], "out")
        reject("ig-profile", ["--profile", "--user", "example"], "profile")
        reject("ig-profile", ["example", "--profile", ""], "before")
        reject("metcli", ["instagram", "home", "--max=-1"], "max")
        reject("metcli", ["instagram", "feed", "example", "--source", "bad"], "source")

        cookies = json.loads(run("ig-cookies", "--profile", str(database), "--json"))
        values = {cookie["name"]: cookie["value"] for cookie in cookies}
        if len(cookies) != 2 or values != {
            "sessionid": "synthetic-session",
            "csrftoken": "synthetic-csrf",
        }:
            raise RuntimeError("synthetic cookie JSON export differs from the fixture")
        header = run(
            "ig-cookies", "--profile", str(database), "--names", "csrftoken", "--header"
        )
        if header != "Cookie: csrftoken=synthetic-csrf\n":
            raise RuntimeError("cookie name filtering or header export failed")

    print("CLI smoke passed: help, version, SQLite cookie JSON/header export, domain/name filtering")


if __name__ == "__main__":
    main()
