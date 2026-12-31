"""The build tool of the release: its flags, queries, events, artifacts and cache."""

import hashlib
import json
import re
import subprocess
from collections import Counter
from collections.abc import Iterable, Iterator, Mapping, Sequence
from dataclasses import dataclass, field
from datetime import timedelta
from enum import StrEnum
from pathlib import Path
from typing import Self

_LABEL = re.compile(r"^//(?P<package>[\w./-]*)(?::(?P<name>[\w.+-]+))?$")


@dataclass(frozen=True, order=True)
class Label:
    """The address of one build target."""

    package: str
    name: str

    def __post_init__(self) -> None:
        if not self.name:
            raise ValueError("label: name is required")

    @classmethod
    def parse(cls, text: str) -> Self:
        """Parse a label such as //firmware/radio:image."""
        found = _LABEL.match(text.strip())
        if found is None:
            raise ValueError(f"label {text!r}: want //package:name")
        package = found["package"]
        name = found["name"] or package.rpartition("/")[2]
        return cls(package=package, name=name)

    def __str__(self) -> str:
        return f"//{self.package}:{self.name}"

    def is_under(self, package: str) -> bool:
        """Report whether the target is in the package or below it."""
        return self.package == package or self.package.startswith(f"{package}/")

    def sibling(self, name: str) -> "Label":
        """Return the label of another target in the same package."""
        return Label(package=self.package, name=name)

    def output_dir(self, root: Path) -> Path:
        """Return the directory that holds the outputs of the target."""
        return root / "bin" / self.package


def parse_labels(lines: Iterable[str]) -> list[Label]:
    """Parse one label from each line that is not blank."""
    return [Label.parse(line) for line in lines if line.strip()]


def by_package(labels: Iterable[Label]) -> dict[str, list[Label]]:
    """Group the labels by package, in sorted order."""
    groups: dict[str, list[Label]] = {}
    for label in sorted(labels):
        groups.setdefault(label.package, []).append(label)
    return groups


class Mode(StrEnum):
    """The compilation mode of a build."""

    DEBUG = "dbg"
    FAST = "fastbuild"
    RELEASE = "opt"


class Board(StrEnum):
    """The hardware that an image runs on."""

    EDGE = "edge"
    CORE = "core"
    LAB = "lab"


_BOARD_PLATFORMS: Mapping[Board, str] = {
    Board.EDGE: "//platforms:edge_arm64",
    Board.CORE: "//platforms:core_x86",
    Board.LAB: "//platforms:lab_x86",
}

_MODE_FEATURES: Mapping[Mode, tuple[str, ...]] = {
    Mode.DEBUG: ("asserts", "symbols"),
    Mode.FAST: (),
    Mode.RELEASE: ("lto", "strip"),
}


@dataclass(frozen=True)
class Flags:
    """The command-line flags of one build."""

    mode: Mode = Mode.FAST
    board: Board = Board.LAB
    jobs: int = 8
    keep_going: bool = False
    defines: Mapping[str, str] = field(default_factory=dict)

    def __post_init__(self) -> None:
        if self.jobs < 1:
            raise ValueError(f"flags: jobs is {self.jobs}, want 1 or more")
        for name in self.defines:
            if not name.isidentifier():
                raise ValueError(f"flags: define {name!r} is not an identifier")

    def to_args(self) -> list[str]:
        """Render the flags in the order that the build tool reads them."""
        args = [
            f"--compilation_mode={self.mode}",
            f"--platforms={_BOARD_PLATFORMS[self.board]}",
            f"--jobs={self.jobs}",
        ]
        args += [f"--features={name}" for name in _MODE_FEATURES[self.mode]]
        args += [f"--define={name}={value}" for name, value in sorted(self.defines.items())]
        if self.keep_going:
            args.append("--keep_going")
        return args

    def with_define(self, name: str, value: str) -> "Flags":
        """Return the flags with one more define."""
        return Flags(
            mode=self.mode,
            board=self.board,
            jobs=self.jobs,
            keep_going=self.keep_going,
            defines={**self.defines, name: value},
        )


def release_flags(board: Board, version: str) -> Flags:
    """Return the flags of a release build for a board."""
    return Flags(mode=Mode.RELEASE, board=board, defines={"version": version})


class RuleKind(StrEnum):
    """The kind of rule that declares a target."""

    BINARY = "binary"
    LIBRARY = "library"
    TEST = "test"
    IMAGE = "image"


@dataclass(frozen=True)
class QueriedTarget:
    """One target in the answer to a query."""

    label: Label
    kind: RuleKind


def deps_query(label: Label, depth: int | None = None) -> str:
    """Return the query for the dependencies of a target."""
    if depth is None:
        return f"deps({label})"
    if depth < 1:
        raise ValueError(f"query: depth is {depth}, want 1 or more")
    return f"deps({label}, {depth})"


def reverse_deps_query(label: Label, universe: str = "//...") -> str:
    """Return the query for the targets that need a target."""
    return f"rdeps({universe}, {label})"


def kind_query(kind: RuleKind, inner: str) -> str:
    """Return the query for the targets of one kind in another query."""
    return f"kind('{kind} rule', {inner})"


def union_query(queries: Sequence[str]) -> str:
    """Return the query for the targets that any of the queries finds."""
    if not queries:
        raise ValueError("query: a union needs one query or more")
    return " union ".join(f"({query})" for query in queries)


def parse_query_line(line: str) -> QueriedTarget:
    """Parse a line such as 'image rule //firmware:radio'."""
    kind, separator, label = line.strip().partition(" rule ")
    if not separator:
        raise ValueError(f"query line {line!r}: want '<kind> rule <label>'")
    return QueriedTarget(label=Label.parse(label), kind=RuleKind(kind))


def parse_query_output(text: str) -> list[QueriedTarget]:
    """Parse the answer of the query command, sorted by label."""
    targets = [parse_query_line(line) for line in text.splitlines() if line.strip()]
    return sorted(targets, key=lambda target: target.label)


@dataclass(frozen=True)
class DependencyGraph:
    """The targets of a workspace and the targets that each one needs."""

    edges: Mapping[Label, frozenset[Label]]

    @classmethod
    def parse(cls, text: str) -> Self:
        """Parse lines such as '//a:x -> //b:y'. A line without an arrow is a leaf."""
        edges: dict[Label, set[Label]] = {}
        for line in filter(str.strip, text.splitlines()):
            source, arrow, needed = line.partition("->")
            targets = edges.setdefault(Label.parse(source), set())
            if arrow:
                targets.add(Label.parse(needed))
        return cls({label: frozenset(needed) for label, needed in edges.items()})

    def needs(self, label: Label) -> frozenset[Label]:
        """Return every target that a target needs, directly or not."""
        seen: set[Label] = set()
        waiting = [label]
        while waiting:
            for needed in self.edges.get(waiting.pop(), frozenset()):
                if needed not in seen:
                    seen.add(needed)
                    waiting.append(needed)
        return frozenset(seen)

    def needed_by(self, label: Label) -> list[Label]:
        """Return the targets that need a target, directly or not."""
        return sorted(source for source in self.edges if label in self.needs(source))

    def roots(self) -> list[Label]:
        """Return the targets that no other target needs."""
        needed = {label for targets in self.edges.values() for label in targets}
        return sorted(label for label in self.edges if label not in needed)


def images_in(targets: Iterable[QueriedTarget]) -> list[Label]:
    """Return the labels of the images."""
    return [target.label for target in targets if target.kind is RuleKind.IMAGE]


_TARGET_FIELD = '"label"'


class Outcome(StrEnum):
    """How the build of one target ended."""

    BUILT = "built"
    CACHED = "cached"
    FAILED = "failed"
    SKIPPED = "skipped"


@dataclass(frozen=True)
class TargetEvent:
    """One completed target in the event stream."""

    label: Label
    outcome: Outcome
    elapsed: timedelta

    @classmethod
    def parse(cls, line: str) -> Self:
        """Parse one JSON line of the event stream."""
        raw = json.loads(line)
        try:
            return cls(
                label=Label.parse(raw["label"]),
                outcome=Outcome(raw["outcome"]),
                elapsed=timedelta(milliseconds=raw["elapsed_ms"]),
            )
        except KeyError as err:
            raise ValueError(f"build event: field {err} is missing") from err


def read_events(lines: Iterable[str]) -> Iterator[TargetEvent]:
    """Read the target events of a stream and leave out the other event types."""
    for line in lines:
        if _TARGET_FIELD in line:
            yield TargetEvent.parse(line)


@dataclass(frozen=True)
class BuildSummary:
    """The result of one build over all its targets."""

    counts: Mapping[Outcome, int]
    failed: tuple[Label, ...]
    slowest: TargetEvent | None

    @classmethod
    def of(cls, events: Iterable[TargetEvent]) -> Self:
        """Add up the events of one build."""
        seen = list(events)
        return cls(
            counts=Counter(event.outcome for event in seen),
            failed=tuple(sorted(e.label for e in seen if e.outcome is Outcome.FAILED)),
            slowest=max(seen, key=lambda event: event.elapsed, default=None),
        )

    def is_green(self) -> bool:
        """Report whether no target failed."""
        return not self.failed

    def line(self) -> str:
        """Return the summary as one line of text."""
        parts = [f"{self.counts.get(o, 0)} {o}" for o in Outcome]
        text = ", ".join(parts)
        if self.slowest is None:
            return text
        return f"{text}, slowest {self.slowest.label} ({self.slowest.elapsed.total_seconds()}s)"


@dataclass(frozen=True)
class Artifact:
    """One output file of a build."""

    path: Path
    size: int
    sha256: str

    @classmethod
    def measure(cls, path: Path) -> Self:
        """Read a file and measure it."""
        data = path.read_bytes()
        return cls(path=path, size=len(data), sha256=hashlib.sha256(data).hexdigest())

    def manifest_line(self, root: Path) -> str:
        """Return the line of the artifact in a manifest."""
        return f"{self.sha256}  {self.size:>12}  {self.path.relative_to(root).as_posix()}"


_IMAGE_SUFFIX = ".img"
_SIGNATURE_SUFFIX = ".sig"
_ARTIFACT_SUFFIXES = frozenset({_IMAGE_SUFFIX, _SIGNATURE_SUFFIX, ".map", ".bin"})


def collect_artifacts(label: Label, root: Path) -> list[Artifact]:
    """Measure the artifacts of a target, in the order of their paths."""
    directory = label.output_dir(root)
    if not directory.is_dir():
        raise FileNotFoundError(f"artifacts of {label}: {directory} is not a directory")
    paths = sorted(p for p in directory.iterdir() if p.suffix in _ARTIFACT_SUFFIXES)
    return [Artifact.measure(path) for path in paths]


def unsigned(artifacts: Iterable[Artifact]) -> list[Path]:
    """Return the images that have no signature beside them."""
    paths = {artifact.path for artifact in artifacts}
    images = sorted(path for path in paths if path.suffix == _IMAGE_SUFFIX)
    return [path for path in images if path.with_suffix(_SIGNATURE_SUFFIX) not in paths]


def write_manifest(artifacts: Sequence[Artifact], root: Path, destination: Path) -> None:
    """Write the manifest of the artifacts."""
    if not artifacts:
        raise ValueError(f"manifest {destination}: no artifacts")
    lines = [artifact.manifest_line(root) for artifact in artifacts]
    destination.write_text("\n".join(lines) + "\n", encoding="utf-8")


def read_manifest(source: Path) -> dict[str, str]:
    """Read a manifest into a map from the path to the checksum."""
    checksums: dict[str, str] = {}
    for line in source.read_text(encoding="utf-8").splitlines():
        checksum, _, path = line.split(maxsplit=2)
        checksums[path] = checksum
    return checksums


def changed_paths(before: Mapping[str, str], after: Mapping[str, str]) -> list[str]:
    """Return the paths that are new or have another checksum."""
    return sorted(path for path, checksum in after.items() if before.get(path) != checksum)


class TestStatus(StrEnum):
    """How one test target ended."""

    __test__ = False

    PASSED = "PASSED"
    FAILED = "FAILED"
    FLAKY = "FLAKY"
    TIMEOUT = "TIMEOUT"
    NO_STATUS = "NO STATUS"


_TEST_LINE = re.compile(
    r"^(?P<label>//\S+)\s+(?:\(cached\)\s+)?(?P<status>PASSED|FAILED|FLAKY|TIMEOUT|NO STATUS)"
    r"(?:\s+in\s+(?P<seconds>[\d.]+)s)?"
)
_BROKEN = frozenset({TestStatus.FAILED, TestStatus.TIMEOUT})


@dataclass(frozen=True)
class TestResult:
    """The result of one test target."""

    __test__ = False

    label: Label
    status: TestStatus
    elapsed: timedelta

    @classmethod
    def parse(cls, line: str) -> Self | None:
        """Parse one line of the test summary, or return None for a line of another kind."""
        found = _TEST_LINE.match(line)
        if found is None:
            return None
        return cls(
            label=Label.parse(found["label"]),
            status=TestStatus(found["status"]),
            elapsed=timedelta(seconds=float(found["seconds"] or 0)),
        )

    def is_broken(self) -> bool:
        """Report whether the test must stop a release."""
        return self.status in _BROKEN


def parse_test_summary(text: str) -> list[TestResult]:
    """Parse the results in the output of the test command."""
    results = (TestResult.parse(line) for line in text.splitlines())
    return [result for result in results if result is not None]


def broken_tests(results: Iterable[TestResult]) -> list[Label]:
    """Return the labels of the tests that must stop a release."""
    return sorted(result.label for result in results if result.is_broken())


def flaky_tests(results: Iterable[TestResult]) -> list[Label]:
    """Return the labels of the tests that passed only after a retry."""
    return sorted(result.label for result in results if result.status is TestStatus.FLAKY)


def slowest_tests(results: Iterable[TestResult], count: int) -> list[TestResult]:
    """Return the tests that took the most time."""
    if count < 1:
        raise ValueError(f"slowest tests: count is {count}, want 1 or more")
    return sorted(results, key=lambda result: result.elapsed, reverse=True)[:count]


@dataclass(frozen=True)
class SettingLine:
    """One line of the settings file of the build tool."""

    verb: str
    profile: str
    flag: str

    @classmethod
    def parse(cls, line: str) -> Self:
        """Parse a line such as 'build:release --strip=always'."""
        head, _, flag = line.strip().partition(" ")
        verb, _, profile = head.partition(":")
        if not flag.strip().startswith("--"):
            raise ValueError(f"settings line {line!r}: want '<verb>[:<profile>] --<flag>'")
        return cls(verb=verb, profile=profile, flag=flag.strip())

    def __str__(self) -> str:
        head = f"{self.verb}:{self.profile}" if self.profile else self.verb
        return f"{head} {self.flag}"


@dataclass(frozen=True)
class SettingsFile:
    """The settings file of the build tool in a workspace."""

    lines: tuple[SettingLine, ...]

    @classmethod
    def parse(cls, text: str) -> Self:
        """Parse a settings file and leave out its comments."""
        rows = (row.strip() for row in text.splitlines())
        return cls(tuple(SettingLine.parse(row) for row in rows if row and not row.startswith("#")))

    def flags(self, verb: str, profile: str = "") -> list[str]:
        """Return the flags of a verb, first the common ones and then those of the profile."""
        wanted = ("", profile) if profile else ("",)
        return [
            line.flag
            for name in wanted
            for line in self.lines
            if line.verb == verb and line.profile == name
        ]

    def profiles(self) -> list[str]:
        """Return the names of the profiles in the file."""
        return sorted({line.profile for line in self.lines if line.profile})

    def render(self) -> str:
        """Return the text of the file."""
        return "".join(f"{line}\n" for line in self.lines)


@dataclass(frozen=True)
class CacheSettings:
    """The remote cache of a build."""

    host: str
    timeout: timedelta = timedelta(seconds=30)
    upload: bool = False

    def __post_init__(self) -> None:
        if not self.host:
            raise ValueError("cache: host is required")
        if self.timeout <= timedelta(0):
            raise ValueError(f"cache {self.host}: timeout must be over zero")

    def to_args(self) -> list[str]:
        """Render the flags of the cache."""
        return [
            f"--remote_cache=grpcs://{self.host}",
            f"--remote_timeout={int(self.timeout.total_seconds())}",
            f"--remote_upload_local_results={str(self.upload).lower()}",
        ]


@dataclass(frozen=True)
class DiskCache:
    """The local cache directory of the build tool."""

    directory: Path
    max_bytes: int

    def __post_init__(self) -> None:
        if self.max_bytes < 1:
            raise ValueError(f"disk cache {self.directory}: max_bytes must be over zero")

    def to_args(self) -> list[str]:
        """Render the flags of the disk cache."""
        return [
            f"--disk_cache={self.directory}",
            f"--experimental_disk_cache_gc_max_size={self.max_bytes}",
        ]

    def entries(self) -> list[Path]:
        """Return the entries, with the oldest one first."""
        files = (path for path in self.directory.rglob("*") if path.is_file())
        return sorted(files, key=lambda path: (path.stat().st_mtime, path))

    def used_bytes(self) -> int:
        """Return the size of all entries."""
        return sum(path.stat().st_size for path in self.entries())

    def to_evict(self) -> list[Path]:
        """Return the oldest entries that must go to get below the limit."""
        excess = self.used_bytes() - self.max_bytes
        evicted: list[Path] = []
        for path in self.entries():
            if excess <= 0:
                break
            evicted.append(path)
            excess -= path.stat().st_size
        return evicted


@dataclass(frozen=True)
class CacheStats:
    """How much of a build came from the cache."""

    hits: int
    misses: int

    @classmethod
    def of(cls, summary: BuildSummary) -> Self:
        """Count the hits and misses of a build."""
        return cls(
            hits=summary.counts.get(Outcome.CACHED, 0),
            misses=summary.counts.get(Outcome.BUILT, 0),
        )

    def ratio(self) -> float:
        """Return the part of the targets that the cache served."""
        total = self.hits + self.misses
        return self.hits / total if total else 0.0


class CacheHealth(StrEnum):
    """How well the cache serves a build."""

    GOOD = "good"
    COLD = "cold"
    EMPTY = "empty"


_COLD_RATIO = 0.5


def cache_health(stats: CacheStats) -> CacheHealth:
    """Return the health of the cache in one build."""
    if stats.hits == 0:
        return CacheHealth.EMPTY
    if stats.ratio() < _COLD_RATIO:
        return CacheHealth.COLD
    return CacheHealth.GOOD


class BuildFailedError(Exception):
    """A build command that ended with an error."""

    def __init__(self, target: Label, exit_code: int, stderr: str) -> None:
        super().__init__(f"build {target}: exit code {exit_code}")
        self.target = target
        self.exit_code = exit_code
        self.stderr = stderr


@dataclass(frozen=True)
class BuildTool:
    """The build tool in one workspace."""

    binary: Path
    workspace: Path
    cache: CacheSettings | None = None

    def command(self, verb: str, args: Sequence[str]) -> list[str]:
        """Return the command line of one verb."""
        cache = self.cache.to_args() if self.cache else []
        return [str(self.binary), verb, *cache, *args]

    def build(self, target: Label, flags: Flags) -> None:
        """Build one target."""
        done = self._run("build", [*flags.to_args(), str(target)])
        if done.returncode != 0:
            raise BuildFailedError(target, done.returncode, done.stderr)

    def query(self, expression: str) -> list[QueriedTarget]:
        """Run a query and parse its answer."""
        done = self._run("query", ["--output=label_kind", expression])
        if done.returncode != 0:
            raise RuntimeError(f"query {expression}: exit code {done.returncode}")
        return parse_query_output(done.stdout)

    def _run(self, verb: str, args: Sequence[str]) -> subprocess.CompletedProcess[str]:
        return subprocess.run(  # noqa: S603 - the binary and the verbs are ours
            self.command(verb, args),
            cwd=self.workspace,
            capture_output=True,
            text=True,
            check=False,
        )
