"""Exercise built CLIs using only synthetic browser data."""

from contextlib import closing
import json
import os
from pathlib import Path
import sqlite3
import subprocess
import sys
import tempfile


def expected_profile_warning(name, arguments, database, stderr):
    if sys.platform != "win32" or name != "ig-cookies" or str(database) not in arguments:
        return False
    root = database.parent.parent
    lines = stderr.splitlines()
    return (
        len(lines) == 2
        and lines[0] == "[ig-cookies] sweetcookie warnings:"
        and lines[1].startswith(f"- sweetcookie: master key read failed ({root}): open {root / 'Local State'}:")
    )


def main():
    binaries = Path(sys.argv[1]).resolve()
    expected_version = sys.argv[2] if len(sys.argv) > 2 else None
    with tempfile.TemporaryDirectory(prefix="metcli-smoke-") as temporary:
        fixture = Path(temporary)
        database = fixture / "Default" / "Cookies"
        database.parent.mkdir()
        with closing(sqlite3.connect(database)) as connection, connection:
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
            if result.stderr and not expected_profile_warning(name, arguments, database, result.stderr):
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

        output = fixture / "export.json"
        if sys.platform == "darwin":
            subprocess.run(
                ["/bin/chmod", "+a", "everyone allow read,file_inherit,directory_inherit", str(fixture)],
                check=True,
            )
        args = ["--profile", str(database), "--json", "--out", str(output)]
        for existing in (False, True):
            if existing:
                output.write_text("old", encoding="utf-8")
                output.chmod(0o644)
            result = subprocess.run(
                [str(binaries / "ig-cookies"), *args], env=environment,
                text=True, capture_output=True, timeout=15, check=True,
            )
            if result.stdout or json.loads(output.read_text(encoding="utf-8")) != cookies:
                raise RuntimeError("file export differs from standard output")
            if os.name == "posix" and output.stat().st_mode & 0o777 != 0o600:
                raise RuntimeError("expected owner-only file mode")
            if sys.platform == "darwin":
                listing = subprocess.check_output(["/bin/ls", "-le", str(output)], text=True)
                if "inherited allow read" in listing:
                    raise RuntimeError("unexpected inherited read permission")

        if os.name == "posix":
            if os.geteuid() != 0:
                output.write_text("saved", encoding="utf-8")
                output.chmod(0o400)
                reject("ig-cookies", args, "output")
                if output.read_text(encoding="utf-8") != "saved":
                    raise RuntimeError("expected read-only export to stay unchanged")
                output.chmod(0o600)
            original = fixture / "original"
            output.rename(original)
            output.symlink_to(original)
            original.write_text("original", encoding="utf-8")
            reject("ig-cookies", args, "regular file")
            if not output.is_symlink() or original.read_text(encoding="utf-8") != "original":
                raise RuntimeError("expected original file and link to stay unchanged")

    print("CLI smoke passed: help, version, SQLite cookie JSON/header export, domain/name filtering")


if __name__ == "__main__":
    main()
