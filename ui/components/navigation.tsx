"use client"

import Link from "next/link"
import { usePathname } from "next/navigation"
import { useTheme } from "next-themes"
import { useSyncExternalStore } from "react"
import { Moon, Settings, Sun } from "lucide-react"
import { Button } from "@/components/ui/button"
import Image from "next/image"
import { cn } from "@/lib/utils"

export function Navigation() {
  const pathname = usePathname()
  const { theme, setTheme } = useTheme()
  const mounted = useSyncExternalStore(() => () => {}, () => true, () => false)

  const isActive = (path: string) => {
    if (path === "/") {
      return pathname === "/"
    }
    return pathname.startsWith(path)
  }

  // Hover is the pressed fill at half strength.
  const itemClass = (path: string) =>
    cn(
      "relative flex items-center whitespace-nowrap rounded-md px-2 py-1.5 text-sm font-medium hover:bg-accent/50 active:bg-accent sm:px-3 sm:text-[15px]",
      isActive(path)
        ? "text-foreground after:absolute after:bottom-[-13px] after:left-1 after:right-1 after:h-[2px] after:bg-primary after:rounded-full"
        : "text-muted-foreground hover:text-foreground active:text-foreground",
    )

  return (
    <nav className="border-b bg-background sticky top-0 z-50">
      <div className="container mx-auto px-6">
        <div className="flex items-center gap-3 sm:gap-10 h-14">
          <Link href="/" className="flex items-center shrink-0 rounded-md px-1 py-1 sm:px-2">
            {/* Below sm only the mark shows, the logo's left square, so the nav fits a narrow window. */}
            <Image
              src={mounted && theme === "dark" ? "/logo-dark.svg" : "/logo-light.svg"}
              alt="Agent Registry"
              width={180}
              height={60}
              className="h-8 w-8 object-cover object-left sm:h-12 sm:w-auto"
            />
          </Link>

          <div className="flex items-center gap-1">
            <Link href="/" className={itemClass("/")}>
              Catalog
            </Link>
            <Link href="/deployed" className={itemClass("/deployed")}>
              Deployed
            </Link>
          </div>

          <div className="ml-auto flex items-center gap-1">
            <Link href="/settings" aria-label="Settings" className={itemClass("/settings")}>
              <Settings className="h-4 w-4 sm:hidden" aria-hidden />
              <span className="hidden sm:inline">Settings</span>
            </Link>
            {mounted && (
              <Button
                variant="ghost"
                size="icon"
                className="h-8 w-8 transition-none hover:bg-accent/50 active:bg-accent"
                onClick={() => setTheme(theme === "dark" ? "light" : "dark")}
                title={`Switch to ${theme === "dark" ? "light" : "dark"} mode`}
              >
                {theme === "dark" ? (
                  <Sun className="h-4 w-4" />
                ) : (
                  <Moon className="h-4 w-4" />
                )}
              </Button>
            )}
            {/* Holds the toggle's space until it mounts, so Settings doesn't jump. */}
            {!mounted && <div aria-hidden className="h-8 w-8" />}
          </div>
        </div>
      </div>
    </nav>
  )
}
