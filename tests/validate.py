"""Validate the narrow app metadata and version consistency."""
import re
from pathlib import Path
import yaml

read = lambda file: yaml.safe_load(Path(file).read_text())
repo = read("repository.yaml")
app = read("solidping-agent/config.yaml")
assert all(isinstance(repo[k], str) for k in ("name", "url", "maintainer"))
assert app["slug"] == "solidping_agent"
assert sorted(app["arch"]) == ["aarch64", "amd64"]
assert app["stage"] == "experimental"
assert app["privileged"] == ["NET_RAW"] and app["apparmor"] is True
assert all(app[k] is False for k in (
    "host_network", "homeassistant_api", "hassio_api", "auth_api", "docker_api", "full_access"
))
assert not any(k in app for k in ("ports", "map", "ingress", "watchdog"))
assert app["options"]["allowed_networks"] == "public"
assert app["schema"]["enrollment_token"] == "password?" and "enrollment_token" not in app["options"]
for language in ("en", "nl"):
    translated = read(f"solidping-agent/translations/{language}.yaml")["configuration"]
    assert sorted(translated) == sorted(app["schema"])
docker = Path("solidping-agent/Dockerfile").read_text()
assert re.search(rf"^FROM ghcr\.io/solidping/solidping:{re.escape(app['version'])}@sha256:[a-f0-9]{{64}}$", docker, re.M)
assert re.search(r"^FROM --platform=\$BUILDPLATFORM golang:.*@sha256:[a-f0-9]{64} AS launcher$", docker, re.M)
assert f"v{app['version']}" in Path("README.md").read_text()
print("Metadata passed")
