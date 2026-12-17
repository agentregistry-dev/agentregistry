"use client"

import { useRef, useState } from "react"
import Link from "next/link"
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from "@/components/ui/tooltip"
import type { ProductVersionState } from "@/lib/use-product-version"

/**
 * A `Version` label and a chip linking to Settings → About.
 * The tooltip opens only on a local build or when the chip text is cut off.
 */
export function FooterVersion({ state }: { state: ProductVersionState }) {
  const textRef = useRef<HTMLSpanElement>(null)
  const [tooltipOpen, setTooltipOpen] = useState(false)

  // Holds the row's space while loading, so nothing moves when the chip arrives.
  if (state.loading) {
    return (
      <div aria-hidden data-testid="footer-version-placeholder" className="invisible flex h-5 items-center gap-2">
        <span className="text-sm">Version</span>
        <span className="h-5 w-16" />
      </div>
    )
  }

  const { version } = state
  if (!version) return null

  const truncated = () => {
    const text = textRef.current
    return !!text && text.scrollWidth > text.clientWidth
  }

  return (
    <div data-testid="footer-version" className="flex h-5 min-w-0 items-center gap-2">
      <span aria-hidden className="whitespace-nowrap text-sm text-muted-foreground">
        Version
      </span>
      <TooltipProvider delayDuration={200}>
        <Tooltip
          open={tooltipOpen}
          onOpenChange={(open) => setTooltipOpen(open && (version.localBuild || truncated()))}
        >
          <TooltipTrigger asChild>
            <Link
              href="/settings"
              aria-label={version.label}
              data-testid="footer-version-chip"
              // Hover is the pressed style at half strength; a ring drawn as a shadow keeps the size fixed.
              className="block h-5 min-w-0 max-w-40 rounded-md bg-muted/50 px-1.5 text-xs leading-5 text-foreground/70 shadow-[inset_0_0_0_1px_hsl(var(--border))] ring-offset-background hover:bg-muted/75 hover:text-foreground/[0.85] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 active:bg-muted active:text-foreground"
            >
              <span ref={textRef} data-testid="footer-version-text" className="block truncate">
                {version.value}
              </span>
            </Link>
          </TooltipTrigger>
          <TooltipContent side="top" data-testid="footer-version-tooltip" className="max-w-none whitespace-nowrap text-xs">
            {version.localBuild ? `Commit: ${version.commit} (local)` : `Version: ${version.tag}`}
          </TooltipContent>
        </Tooltip>
      </TooltipProvider>
    </div>
  )
}
