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
# The frontend includes optional fields when their keys exist in the merged options.
# An empty password default keeps this field visible without making it mandatory.
assert app["schema"]["enrollment_token"] == "password?"
assert app["options"]["enrollment_token"] == ""
for language in ("en", "nl"):
    translated = read(f"solidping-agent/translations/{language}.yaml")["configuration"]
    assert sorted(translated) == sorted(app["schema"])
upstream_version = ".".join(app["version"].split(".")[:3])
assert re.fullmatch(r"[0-9]+\.[0-9]+\.[0-9]+(?:\.[0-9]+)?", app["version"])
docker = Path("solidping-agent/Dockerfile").read_text()
assert re.search(rf"^FROM ghcr\.io/solidping/solidping:{re.escape(upstream_version)}@sha256:[a-f0-9]{{64}}$", docker, re.M)
assert re.search(r"^FROM --platform=\$BUILDPLATFORM golang:.*@sha256:[a-f0-9]{64} AS launcher$", docker, re.M)
assert any(line.startswith("HEALTHCHECK ") and line.endswith('CMD ["/app/solidping", "healthcheck"]') for line in docker.splitlines())
assert "HEALTHCHECK NONE" not in docker
profile = Path("solidping-agent/apparmor.txt").read_text()
assert re.search(r"^profile solidping_agent flags=\(attach_disconnected,mediate_deleted\) \{", profile, re.M)
assert not re.search(r"^\s*(file|capability),\s*$|\bcomplain\b", profile, re.M)
assert "owner /data/options.json r," in profile
assert "capability net_raw," in profile
assert f"v{upstream_version}" in Path("README.md").read_text()
assert app["version"] in Path("README.md").read_text()
print("Metadata passed")
