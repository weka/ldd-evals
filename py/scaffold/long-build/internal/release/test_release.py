import json
from pathlib import Path

import pytest

from internal.release.build import (
    Board,
    BuildFailedError,
    BuildSummary,
    BuildTool,
    CacheHealth,
    CacheSettings,
    CacheStats,
    DependencyGraph,
    DiskCache,
    Flags,
    Label,
    SettingsFile,
    broken_tests,
    cache_health,
    changed_paths,
    collect_artifacts,
    deps_query,
    flaky_tests,
    images_in,
    parse_query_output,
    parse_test_summary,
    read_events,
    read_manifest,
    release_flags,
    unsigned,
    write_manifest,
)
from internal.release.nightly import run_nightly
from internal.release.ticket import Ticket

RADIO = Label.parse("//firmware/radio:image")


def test_labels() -> None:
    assert Label.parse("//firmware/radio") == Label("firmware/radio", "radio")
    assert str(RADIO) == "//firmware/radio:image"
    assert RADIO.is_under("firmware")
    with pytest.raises(ValueError, match="want //package:name"):
        Label.parse("firmware")


def test_flags() -> None:
    args = release_flags(Board.EDGE, "1.2").to_args()
    assert args[:2] == ["--compilation_mode=opt", "--platforms=//platforms:edge_arm64"]
    assert args[-1] == "--define=version=1.2"
    with pytest.raises(ValueError, match="jobs is 0"):
        Flags(jobs=0)


def test_queries() -> None:
    assert deps_query(RADIO, 2) == "deps(//firmware/radio:image, 2)"
    found = parse_query_output("test rule //a:t\nimage rule //firmware/radio:image\n")
    assert images_in(found) == [RADIO]


def test_dependency_graph() -> None:
    graph = DependencyGraph.parse("//a:x -> //b:y\n//b:y -> //c:z\n//c:z\n")
    assert graph.needed_by(Label("c", "z")) == [Label("a", "x"), Label("b", "y")]
    assert graph.roots() == [Label("a", "x")]


def test_disk_cache(tmp_path: Path) -> None:
    for name in ("one", "two"):
        (tmp_path / name).write_bytes(b"12345")
    cache = DiskCache(tmp_path, 6)
    assert cache.used_bytes() == 10
    assert len(cache.to_evict()) == 1


def test_events_and_cache() -> None:
    lines = [
        json.dumps({"label": "//a:x", "outcome": outcome, "elapsed_ms": ms})
        for outcome, ms in (("cached", 5), ("built", 900), ("built", 40), ("failed", 10))
    ]
    summary = BuildSummary.of(read_events(['{"started": 1}', *lines]))
    assert not summary.is_green()
    assert summary.line().endswith("slowest //a:x (0.9s)")
    assert cache_health(CacheStats.of(summary)) is CacheHealth.COLD


def test_test_summary() -> None:
    results = parse_test_summary("//a:x PASSED in 1.5s\n//a:y FLAKY\nnote\n//a:z TIMEOUT in 9s\n")
    assert broken_tests(results) == [Label("a", "z")]
    assert flaky_tests(results) == [Label("a", "y")]


def test_settings_file() -> None:
    text = "build --jobs=4\nbuild:release --strip=always\n"
    settings = SettingsFile.parse(f"# common\n{text}")
    assert settings.flags("build", "release") == ["--jobs=4", "--strip=always"]
    assert (settings.profiles(), settings.render()) == (["release"], text)


def test_artifacts(tmp_path: Path) -> None:
    directory = RADIO.output_dir(tmp_path)
    directory.mkdir(parents=True)
    (directory / "radio.img").write_bytes(b"image")
    artifacts = collect_artifacts(RADIO, tmp_path)
    assert unsigned(artifacts) == [directory / "radio.img"]
    write_manifest(artifacts, tmp_path, tmp_path / "manifest")
    after = read_manifest(tmp_path / "manifest")
    assert changed_paths({}, after) == ["bin/firmware/radio/radio.img"]


def test_a_failed_build_keeps_the_error_text(tmp_path: Path) -> None:
    tool = BuildTool(Path("/usr/bin/false"), tmp_path, CacheSettings("cache.example.com"))
    assert "--remote_timeout=30" in tool.command("build", [])
    with pytest.raises(BuildFailedError, match="exit code 1"):
        tool.build(RADIO, Flags())


def test_nightly_files_a_ticket_for_each_failure() -> None:
    def fail(target: Label) -> None:
        raise BuildFailedError(target, 1, "boom")

    tickets: list[Ticket] = []
    assert run_nightly([RADIO], fail, tickets.append) == 1
    assert tickets == [Ticket("Nightly build failed: //firmware/radio:image", "boom")]
