import { act, render, screen } from "@testing-library/react"
import { StrictMode } from "react"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

const getVersionV0 = vi.fn()
vi.mock("@/lib/admin-api", () => ({ getVersionV0: () => getVersionV0() }))

// A fresh module per test resets the once-per-page-load request.
async function loadHook() {
  vi.resetModules()
  const { useProductVersion } = await import("../use-product-version")
  function Probe({ id }: { id: string }) {
    const state = useProductVersion()
    return <p data-testid={id}>{state.loading ? "loading" : (state.version?.value ?? "none")}</p>
  }
  return Probe
}

describe("useProductVersion", () => {
  let info: ReturnType<typeof vi.spyOn>

  beforeEach(() => {
    getVersionV0.mockReset()
    info = vi.spyOn(console, "info").mockImplementation(() => {})
  })

  afterEach(() => info.mockRestore())

  it("fetches once and logs one line for every caller", async () => {
    getVersionV0.mockResolvedValue({ data: { version: "v0.5.0", git_commit: "abc", build_time: "2026-12-10" } })
    const Probe = await loadHook()
    render(
      <StrictMode>
        <Probe id="footer" />
        <Probe id="about" />
      </StrictMode>,
    )
    expect(screen.getByTestId("footer")).toHaveTextContent("loading")
    expect(await screen.findByText("0.5.0", { selector: "[data-testid=footer]" })).toBeInTheDocument()
    expect(screen.getByTestId("about")).toHaveTextContent("0.5.0")
    expect(getVersionV0).toHaveBeenCalledTimes(1)
    expect(info).toHaveBeenCalledTimes(1)
    expect(info).toHaveBeenCalledWith("Version 0.5.0")
  })

  it("logs the commit on a local build", async () => {
    const commit = "85f11fb8f24628dca3665ca3c875c2b4cb2eee7d"
    getVersionV0.mockResolvedValue({ data: { version: "v0.0.0-g85f11fb", git_commit: commit, build_time: "unknown" } })
    const Probe = await loadHook()
    render(<Probe id="footer" />)
    expect(await screen.findByText("85f11fb")).toBeInTheDocument()
    expect(info).toHaveBeenCalledWith(`Version 85f11fb (local build), commit ${commit}`)
  })

  it.each([
    ["rejects", () => getVersionV0.mockRejectedValue(new Error("offline"))],
    ["returns an error", () => getVersionV0.mockResolvedValue({ data: undefined, error: { status: 500 } })],
    ["has no version", () => getVersionV0.mockResolvedValue({ data: { version: "dev", git_commit: "unknown", build_time: "unknown" } })],
  ])("resolves to no version when the request %s", async (_, arrange) => {
    arrange()
    const Probe = await loadHook()
    render(<Probe id="footer" />)
    expect(await screen.findByText("none")).toBeInTheDocument()
    expect(info).not.toHaveBeenCalled()
  })

  it("retries on a later mount after a failed request and updates every consumer", async () => {
    getVersionV0.mockRejectedValueOnce(new Error("offline"))
    const Probe = await loadHook()
    render(<Probe id="footer" />)
    expect(await screen.findByText("none", { selector: "[data-testid=footer]" })).toBeInTheDocument()

    // The footer stays mounted; Settings mounting later retries and both show loading until it lands.
    let resolve!: (value: unknown) => void
    getVersionV0.mockReturnValueOnce(new Promise((done) => (resolve = done)))
    render(<Probe id="about" />)
    expect(screen.getByTestId("about")).toHaveTextContent("loading")
    expect(screen.getByTestId("footer")).toHaveTextContent("loading")
    await act(async () => resolve({ data: { version: "v0.5.0", git_commit: "abc", build_time: "unknown" } }))
    expect(screen.getByTestId("about")).toHaveTextContent("0.5.0")
    expect(screen.getByTestId("footer")).toHaveTextContent("0.5.0")
    expect(getVersionV0).toHaveBeenCalledTimes(2)
    expect(info).toHaveBeenCalledTimes(1)
  })
})
