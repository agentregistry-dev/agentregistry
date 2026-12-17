import { describe, expect, it } from "vitest"
import { productVersion, writtenDate } from "../product-version"

const COMMIT = "a1b2c3d4e5f60718293a4b5c6d7e8f9012345678"
const RELEASES = "https://github.com/agentregistry-dev/agentregistry/releases/tag"

describe("productVersion", () => {
  it("shows only the release version, dropping the commit", () => {
    expect(productVersion("v0.5.0", COMMIT, "2026-12-10")).toEqual({
      value: "0.5.0",
      label: "Version 0.5.0",
      localBuild: false,
      tag: "0.5.0",
      commit: "",
      releaseNotesUrl: `${RELEASES}/v0.5.0`,
      logLine: "Version 0.5.0",
      buildDate: "2026-12-10",
    })
  })

  it("strips one leading v before a digit, and nothing else", () => {
    expect(productVersion("0.5.0", "")?.releaseNotesUrl).toBe(`${RELEASES}/v0.5.0`)
    expect(productVersion("V1.2.3", "")?.value).toBe("1.2.3")
    expect(productVersion("vendor", "")?.value).toBe("vendor")
    expect(productVersion("vv1.2.3", "")?.value).toBe("vv1.2.3")
  })

  it.each(["2026.11.1-patch.0", "1.2.3-rc.1", "1.0.0-beta-2", "0.0.10", "10.0.0-1"])(
    "treats %j as a published release",
    (version) => {
      expect(productVersion(version, COMMIT)).toMatchObject({
        value: version,
        localBuild: false,
        commit: "",
        releaseNotesUrl: `${RELEASES}/v${version}`,
      })
    },
  )

  it.each(["v0.0.0-alpha.85f11fb8f246", "v0.0.0-alpha.g0123456789ab", "0.0.0-nightly.1"])(
    "shows the nightly %j as a version, with no commit or release notes",
    (version) => {
      const expected = version.replace(/^v/, "")
      for (const commit of [COMMIT, ""]) {
        expect(productVersion(version, commit)).toMatchObject({
          value: expected,
          label: `Version ${expected}`,
          localBuild: false,
          tag: expected,
          commit: "",
          releaseNotesUrl: "",
          logLine: `Version ${expected}`,
        })
      }
    },
  )

  it("shows the short hash on a local build, with the full hash for the tooltip and About", () => {
    expect(productVersion("", COMMIT)).toEqual({
      value: "a1b2c3d",
      label: `Version ${COMMIT} (local build)`,
      localBuild: true,
      tag: "",
      commit: COMMIT,
      releaseNotesUrl: "",
      logLine: `Version a1b2c3d (local build), commit ${COMMIT}`,
      buildDate: "",
    })
  })

  it.each(["", "dev", "unknown", "UNKNOWN", "  dev \n", "0.0.0", "v0.0.0", "v0.0.0-a1b2c3d", "0.0.0-A1B2C3D4E5F6", "v0.0.0-g85f11fb", "v0.4.0-50-g85f11fb"])(
    "treats %j as a local build and shows the commit",
    (version) => {
      expect(productVersion(version, COMMIT)).toMatchObject({
        value: "a1b2c3d",
        localBuild: true,
        tag: "",
        commit: COMMIT,
        releaseNotesUrl: "",
      })
    },
  )

  it.each(["", "unknown"])("takes the hash from a git-describe suffix when the commit is %j", (commit) => {
    expect(productVersion("v0.4.0-50-g85f11fb", commit)).toEqual({
      value: "85f11fb",
      label: "Version 85f11fb (local build)",
      localBuild: true,
      tag: "",
      commit: "85f11fb",
      releaseNotesUrl: "",
      logLine: "Version 85f11fb (local build), commit 85f11fb",
      buildDate: "",
    })
  })

  it("shows a local-looking version as given when no hash is known, with no release notes", () => {
    expect(productVersion("0.0.0", "unknown")).toMatchObject({
      value: "0.0.0",
      tag: "0.0.0",
      localBuild: false,
      commit: "",
      releaseNotesUrl: "",
    })
    expect(productVersion("v0.0.0-abc1234", "")).toMatchObject({
      value: "0.0.0-abc1234",
      localBuild: false,
      releaseNotesUrl: "",
    })
  })

  it("returns null when neither the version nor the commit is known", () => {
    expect(productVersion("", "")).toBeNull()
    expect(productVersion("dev", "unknown", "unknown")).toBeNull()
    expect(productVersion(undefined, undefined, "2026-12-10")).toBeNull()
  })

  it.each([
    ["2026-12-10", "2026-12-10"],
    [" 2026-12-10 ", "2026-12-10"],
    ["2026-12-10T08:30:00Z", "2026-12-10"],
    ["2026-12-10T08:30:00.123Z", "2026-12-10"],
    ["2026-12-10T23:30:00-02:00", "2026-12-11"],
    ["2026-12-10T03:00:00+05:30", "2026-12-09"],
  ])("reads the build time %j as the UTC date %j", (builtAt, date) => {
    expect(productVersion("0.5.0", "", builtAt)?.buildDate).toBe(date)
    expect(productVersion("", COMMIT, builtAt)?.buildDate).toBe(date)
  })

  it.each(["", "unknown", "garbage", "2026-02-30", "2026-13-01", "2026-12-10T08:30:00", "Dec 10 2026", "1796891400"])(
    "leaves the build date empty for %j",
    (builtAt) => {
      expect(productVersion("0.5.0", "", builtAt)?.buildDate).toBe("")
      expect(productVersion("", COMMIT, builtAt)?.buildDate).toBe("")
    },
  )
})

describe("writtenDate", () => {
  it("spells the month out in full", () => {
    expect(writtenDate("2026-12-10")).toBe("December 10, 2026")
    expect(writtenDate("2026-01-02")).toBe("January 2, 2026")
  })

  it("returns nothing for an empty or invalid date", () => {
    expect(writtenDate("")).toBe("")
    expect(writtenDate("not-a-date")).toBe("")
  })
})
