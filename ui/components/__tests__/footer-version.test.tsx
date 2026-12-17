import { act, render, screen } from "@testing-library/react"
import { afterEach, describe, expect, it, vi } from "vitest"
import { FooterVersion } from "../footer-version"
import { productVersion } from "@/lib/product-version"

const COMMIT = "85f11fb8f24628dca3665ca3c875c2b4cb2eee7d"
const ready = (version: string, commit = "") => ({ loading: false as const, version: productVersion(version, commit) })

const focusChip = () => act(() => screen.getByTestId("footer-version-chip").focus())

describe("FooterVersion", () => {
  afterEach(() => vi.restoreAllMocks())

  it("shows a release version without the v, linking to Settings", () => {
    render(<FooterVersion state={ready("v0.5.0", COMMIT)} />)
    const chip = screen.getByRole("link", { name: "Version 0.5.0" })
    expect(chip).toHaveAttribute("href", "/settings")
    expect(chip).toHaveTextContent(/^0\.5\.0$/)
    expect(screen.getByText("Version")).not.toHaveAttribute("href")
  })

  it("shows the short commit on a local build, with the full commit in the tooltip", () => {
    render(<FooterVersion state={ready("v0.0.0-g85f11fb", COMMIT)} />)
    const chip = screen.getByRole("link", { name: `Version ${COMMIT} (local build)` })
    expect(chip).toHaveTextContent(/^85f11fb$/)
    focusChip()
    expect(screen.getByRole("tooltip")).toHaveTextContent(`Commit: ${COMMIT} (local)`)
  })

  it("has no tooltip for a release that fits", () => {
    render(<FooterVersion state={ready("0.5.0")} />)
    focusChip()
    expect(screen.queryByRole("tooltip")).not.toBeInTheDocument()
  })

  it("shows the full version in the tooltip when the chip text is cut off", () => {
    vi.spyOn(HTMLElement.prototype, "scrollWidth", "get").mockReturnValue(200)
    vi.spyOn(HTMLElement.prototype, "clientWidth", "get").mockReturnValue(120)
    render(<FooterVersion state={ready("0.0.0-alpha.85f11fb8f246")} />)
    focusChip()
    expect(screen.getByRole("tooltip")).toHaveTextContent("Version: 0.0.0-alpha.85f11fb8f246")
  })

  it("holds its space while loading, without a link", () => {
    render(<FooterVersion state={{ loading: true }} />)
    expect(screen.getByTestId("footer-version-placeholder")).toHaveAttribute("aria-hidden", "true")
    expect(screen.queryByRole("link")).not.toBeInTheDocument()
  })

  it("renders nothing when the version is unknown", () => {
    const { container } = render(<FooterVersion state={{ loading: false, version: null }} />)
    expect(container).toBeEmptyDOMElement()
  })
})
