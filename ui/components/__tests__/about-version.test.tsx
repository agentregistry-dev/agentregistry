import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"
import { AboutVersion } from "../about-version"
import { productVersion } from "@/lib/product-version"

const COMMIT = "85f11fb8f24628dca3665ca3c875c2b4cb2eee7d"
const ready = (version: string, commit = "", builtAt = "") => ({
  loading: false as const,
  version: productVersion(version, commit, builtAt),
})

describe("AboutVersion", () => {
  it("shows a release's version, build date, repository and release notes", () => {
    render(<AboutVersion state={ready("v0.5.0", COMMIT, "2026-12-10")} />)
    expect(screen.getByText("Version Information")).toBeInTheDocument()
    expect(screen.getByTestId("about-version-value")).toHaveTextContent(/^0\.5\.0$/)
    expect(screen.queryByTestId("about-commit")).not.toBeInTheDocument()
    expect(screen.getByTestId("about-build-date-value")).toHaveTextContent("December 10, 2026")
    expect(screen.getByTestId("about-repository-link")).toHaveAttribute(
      "href",
      "https://github.com/agentregistry-dev/agentregistry",
    )
    const notes = screen.getByRole("link", { name: "View release notes (opens in a new tab)" })
    expect(notes).toHaveAttribute("href", "https://github.com/agentregistry-dev/agentregistry/releases/tag/v0.5.0")
    expect(notes).toHaveAttribute("target", "_blank")
  })

  it("shows only the full commit on a local build, unlinked and without release notes", () => {
    render(<AboutVersion state={ready("v0.0.0-g85f11fb", COMMIT)} />)
    const commit = screen.getByTestId("about-commit-value")
    expect(commit).toHaveTextContent(COMMIT)
    expect(commit.closest("a")).toBeNull()
    expect(screen.queryByTestId("about-version")).not.toBeInTheDocument()
    expect(screen.queryByTestId("about-build-date")).not.toBeInTheDocument()
    expect(screen.queryByTestId("about-release-notes-link")).not.toBeInTheDocument()
    expect(screen.getAllByRole("button")).toHaveLength(1)
  })

  it("shows a nightly's version with no release notes", () => {
    render(<AboutVersion state={ready("v0.0.0-alpha.85f11fb8f246", COMMIT)} />)
    expect(screen.getByTestId("about-version-value")).toHaveTextContent("0.0.0-alpha.85f11fb8f246")
    expect(screen.queryByTestId("about-commit")).not.toBeInTheDocument()
    expect(screen.queryByTestId("about-release-notes-link")).not.toBeInTheDocument()
  })

  it("copies the version and says so in place", async () => {
    const user = userEvent.setup()
    render(<AboutVersion state={ready("0.5.0")} />)
    const button = screen.getByTestId("about-copy-version")
    const status = screen.getByRole("status")
    expect(button).toHaveAccessibleName("Copy version")
    expect(status).toBeEmptyDOMElement()
    expect(button).not.toContainElement(status)
    await user.click(button)
    expect(await navigator.clipboard.readText()).toBe("0.5.0")
    expect(button).toHaveAccessibleName("Copied")
    expect(status).toHaveTextContent(/^Copied$/)
  })

  it("copies the full commit on a local build", async () => {
    const user = userEvent.setup()
    render(<AboutVersion state={ready("", COMMIT)} />)
    await user.click(screen.getByRole("button", { name: "Copy commit" }))
    expect(await navigator.clipboard.readText()).toBe(COMMIT)
    expect(screen.getByTestId("about-copy-commit-status")).toHaveTextContent(/^Copied$/)
  })

  it("says when the copy fails", async () => {
    const user = userEvent.setup()
    render(<AboutVersion state={ready("0.5.0")} />)
    vi.spyOn(navigator.clipboard, "writeText").mockRejectedValue(new Error("denied"))
    Object.defineProperty(document, "execCommand", { configurable: true, value: () => false })
    await user.click(screen.getByRole("button", { name: "Copy version" }))
    expect(screen.getByTestId("about-copy-version")).toHaveAccessibleName("Copy failed")
    expect(screen.getByRole("status")).toHaveTextContent(/^Copy failed$/)
    Reflect.deleteProperty(document, "execCommand")
  })

  it("says the version is unknown, with no card", () => {
    render(<AboutVersion state={{ loading: false, version: null }} />)
    expect(screen.getByText("Version unknown.")).toBeInTheDocument()
    expect(screen.queryByTestId("about")).not.toBeInTheDocument()
  })

  it("renders nothing while loading", () => {
    const { container } = render(<AboutVersion state={{ loading: true }} />)
    expect(container).toBeEmptyDOMElement()
  })
})
