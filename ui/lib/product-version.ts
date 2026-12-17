/** What the footer and the About tab show for the running build. */
export interface ProductVersion {
  /** The chip text: the release version, or the 7-char commit on a local build. */
  value: string
  /** The chip's accessible name: `Version <full value>`, plus "(local build)" on a local build. */
  label: string
  /** No release version is set, or the version marks a local build. */
  localBuild: boolean
  /** The version without a `v`; empty on a local build. */
  tag: string
  /** The full commit of a local build; empty on a release. */
  commit: string
  /** The GitHub release page for `tag`; empty on a local build or a `0.0.0-*` prerelease. */
  releaseNotesUrl: string
  /** The line logged to the console once per page load. */
  logLine: string
  /** The UTC build date as `YYYY-MM-DD`; empty when unknown or unparseable. */
  buildDate: string
}

export const REPOSITORY = "agentregistry-dev/agentregistry"

const PLACEHOLDERS = new Set(["", "dev", "unknown"])

// `0.0.0`, `0.0.0-<sha>` or a git-describe `-g<sha>` suffix mark a local build.
// Any other `0.0.0-*`, like a nightly's `0.0.0-alpha.<sha>`, is published but has no release notes.
const PLACEHOLDER_VERSION = /^0\.0\.0(-[0-9a-f]{7,40})?$/i
const DESCRIBE_SUFFIX = /-g([0-9a-f]{7,40})$/i
const UNRELEASED_VERSION = /^0\.0\.0-/

// An ISO 8601 date, or a date and time with a `Z` or `±hh:mm` offset.
const ISO_DATE = /^\d{4}-\d{2}-\d{2}(T\d{2}:\d{2}(:\d{2}(\.\d+)?)?(Z|[+-]\d{2}:\d{2}))?$/i

function known(value = "") {
  const trimmed = value.trim()
  return PLACEHOLDERS.has(trimmed.toLowerCase()) ? "" : trimmed
}

function utcDate(value = "") {
  const trimmed = value.trim()
  if (!ISO_DATE.test(trimmed)) return ""
  // Date.parse rolls an impossible day like 02-30 into the next month, so reject it first.
  const [year, month, day] = trimmed.slice(0, 10).split("-").map(Number)
  if (new Date(Date.UTC(year, month - 1, day)).getUTCDate() !== day) return ""
  const time = Date.parse(trimmed)
  return Number.isNaN(time) ? "" : new Date(time).toISOString().slice(0, 10)
}

/** The version for a build, or `null` when neither its version nor its commit is known. */
export function productVersion(version?: string, commit?: string, builtAt?: string): ProductVersion | null {
  const release = known(version).replace(/^v(?=\d)/i, "")
  const describeSha = DESCRIBE_SUFFIX.exec(release)?.[1] ?? ""
  const looksLocal = PLACEHOLDER_VERSION.test(release) || describeSha !== ""
  const hash = known(commit) || describeSha
  const buildDate = utcDate(builtAt)

  // A release's tag already names its commit, so the commit is dropped.
  // A local-looking version with no hash anywhere shows as given.
  if (release && (!looksLocal || !hash)) {
    const tagged = !looksLocal && !UNRELEASED_VERSION.test(release)
    return {
      value: release,
      label: `Version ${release}`,
      localBuild: false,
      tag: release,
      commit: "",
      releaseNotesUrl: tagged ? `https://github.com/${REPOSITORY}/releases/tag/v${release}` : "",
      logLine: `Version ${release}`,
      buildDate,
    }
  }
  if (!hash) return null
  const short = hash.slice(0, 7)
  return {
    value: short,
    label: `Version ${hash} (local build)`,
    localBuild: true,
    tag: "",
    commit: hash,
    releaseNotesUrl: "",
    logLine: `Version ${short} (local build), commit ${hash}`,
    buildDate,
  }
}

/** `2026-12-10` as "December 10, 2026", so day and month order never confuse. */
export function writtenDate(isoDate: string) {
  const date = new Date(`${isoDate}T00:00:00Z`)
  if (!isoDate || Number.isNaN(date.getTime())) return ""
  return new Intl.DateTimeFormat("en-US", { dateStyle: "long", timeZone: "UTC" }).format(date)
}
