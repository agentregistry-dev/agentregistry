"use client"

import { useEffect, useState, type ReactNode } from "react"
import { Check, Copy, ExternalLink, X } from "lucide-react"
import { buttonVariants } from "@/components/ui/button"
import { copyText } from "@/lib/copy-text"
import { cn } from "@/lib/utils"
import { REPOSITORY, writtenDate } from "@/lib/product-version"
import type { ProductVersionState } from "@/lib/use-product-version"

/** Copies `value` and says so in place, without a toast. */
function CopyButton({ value, name }: { value: string; name: string }) {
  const [result, setResult] = useState<"copied" | "failed" | null>(null)

  useEffect(() => {
    if (!result) return
    const timer = window.setTimeout(() => setResult(null), 2000)
    return () => window.clearTimeout(timer)
  }, [result])

  const copy = async () => setResult((await copyText(value)) ? "copied" : "failed")

  return (
    <>
      <button
        type="button"
        // After a copy the name follows the visible text; the status span below announces it.
        aria-label={result ? undefined : `Copy ${name}`}
        data-testid={`about-copy-${name}`}
        onClick={copy}
        // Fixed width, so swapping the label never moves anything.
        className={cn(
          "inline-flex h-7 w-[7.5rem] shrink-0 items-center justify-center gap-1.5 rounded-md border border-input bg-transparent px-2 text-xs ring-offset-background hover:bg-accent/50 hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 active:bg-accent active:text-foreground",
          result === "copied"
            ? "text-emerald-700 dark:text-emerald-400"
            : result === "failed"
              ? "text-red-700 dark:text-red-400"
              : "text-muted-foreground",
        )}
      >
        {result === "copied" ? (
          <Check className="h-3.5 w-3.5" aria-hidden />
        ) : result === "failed" ? (
          <X className="h-3.5 w-3.5" aria-hidden />
        ) : (
          <Copy className="h-3.5 w-3.5" aria-hidden />
        )}
        {result === "copied" ? "Copied" : result === "failed" ? "Copy failed" : "Copy"}
      </button>
      {/* Outside the button, since a button's children are presentational. sr-only is absolute, so it adds no gap. */}
      <span role="status" data-testid={`about-copy-${name}-status`} className="sr-only">
        {result === "copied" ? "Copied" : result === "failed" ? "Copy failed" : ""}
      </span>
    </>
  )
}

function Row({ label, testId, children }: { label: string; testId: string; children: ReactNode }) {
  return (
    // Narrow windows stack the label above the value, so the value keeps room to read.
    <div data-testid={testId} className="flex min-h-12 flex-col justify-center gap-1 py-2 sm:flex-row sm:items-center sm:gap-4">
      <span className="text-sm text-muted-foreground sm:w-28 sm:shrink-0">{label}</span>
      <div className="flex min-w-0 flex-1 items-center gap-4">{children}</div>
    </div>
  )
}

const value = "min-w-0 flex-1 select-text break-all text-sm"

/** The running build's one identifier (a release's version or a local build's commit), build date and repository. */
export function AboutVersion({ state }: { state: ProductVersionState }) {
  if (state.loading) return null
  const { version } = state

  if (!version) {
    return (
      <p data-testid="about-empty" className="text-sm text-muted-foreground">
        Version unknown.
      </p>
    )
  }

  return (
    <div className="max-w-2xl">
      <p className="mb-2 text-xs text-muted-foreground">Version Information</p>
      <div data-testid="about" className="divide-y rounded-lg border bg-card px-4">
        {version.tag ? (
          <Row label="Version" testId="about-version">
            <span data-testid="about-version-value" className={value}>
              {version.tag}
            </span>
            <CopyButton value={version.tag} name="version" />
          </Row>
        ) : (
          <Row label="Commit" testId="about-commit">
            <span data-testid="about-commit-value" className={cn(value, "font-mono text-[13px]")}>
              {version.commit}
            </span>
            <CopyButton value={version.commit} name="commit" />
          </Row>
        )}
        {version.buildDate ? (
          <Row label="Build Date" testId="about-build-date">
            <span data-testid="about-build-date-value" className={value}>
              {writtenDate(version.buildDate)}
            </span>
          </Row>
        ) : null}
        <Row label="Repository" testId="about-repository">
          <span className={value}>
            <a
              href={`https://github.com/${REPOSITORY}`}
              target="_blank"
              rel="noopener noreferrer"
              data-testid="about-repository-link"
              aria-label={`${REPOSITORY} (opens in a new tab)`}
              className="inline-flex items-center gap-1 rounded-sm text-foreground underline decoration-muted-foreground/50 underline-offset-4 ring-offset-background hover:decoration-foreground/75 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 active:decoration-foreground active:decoration-2"
            >
              {REPOSITORY}
              <ExternalLink className="h-3 w-3" aria-hidden />
            </a>
          </span>
        </Row>
      </div>
      {version.releaseNotesUrl ? (
        <a
          href={version.releaseNotesUrl}
          target="_blank"
          rel="noopener noreferrer"
          data-testid="about-release-notes-link"
          aria-label="View release notes (opens in a new tab)"
          className={cn(
            buttonVariants({ variant: "outline", size: "sm" }),
            "mt-3 gap-1.5 transition-none hover:bg-accent/50 hover:text-foreground active:bg-accent active:text-foreground",
          )}
        >
          View release notes
          <ExternalLink className="h-3.5 w-3.5" aria-hidden />
        </a>
      ) : null}
    </div>
  )
}
