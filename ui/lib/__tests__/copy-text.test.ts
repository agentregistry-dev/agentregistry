import { afterEach, describe, expect, it, vi } from "vitest"
import { copyText } from "../copy-text"

const execCommand = (result: boolean | Error) =>
  Object.defineProperty(document, "execCommand", {
    configurable: true,
    value: vi.fn(() => {
      if (result instanceof Error) throw result
      return result
    }),
  })

describe("copyText", () => {
  afterEach(() => {
    vi.restoreAllMocks()
    // Drop the own properties set below, so the prototype's come back.
    Reflect.deleteProperty(navigator, "clipboard")
    Reflect.deleteProperty(document, "execCommand")
  })

  it("uses the Clipboard API when it is available", async () => {
    const writeText = vi.spyOn(navigator.clipboard, "writeText").mockResolvedValue()
    execCommand(false)
    expect(await copyText("0.5.0")).toBe(true)
    expect(writeText).toHaveBeenCalledWith("0.5.0")
    expect(document.execCommand).not.toHaveBeenCalled()
  })

  it("falls back to execCommand when the Clipboard API is missing", async () => {
    Object.defineProperty(navigator, "clipboard", { configurable: true, value: undefined })
    let copied = ""
    Object.defineProperty(document, "execCommand", {
      configurable: true,
      value: vi.fn(() => {
        copied = document.querySelector("textarea")?.value ?? ""
        return true
      }),
    })
    expect(await copyText("85f11fb")).toBe(true)
    expect(document.execCommand).toHaveBeenCalledWith("copy")
    expect(copied).toBe("85f11fb")
    expect(document.querySelector("textarea")).toBeNull()
  })

  it.each([false, new Error("blocked")])("fails when both ways fail (execCommand %s)", async (result) => {
    Object.defineProperty(navigator, "clipboard", { configurable: true, value: undefined })
    execCommand(result)
    expect(await copyText("0.5.0")).toBe(false)
    expect(document.querySelector("textarea")).toBeNull()
  })
})
