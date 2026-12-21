"use client"

import { useState } from "react"
import { AboutVersion } from "@/components/about-version"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { useProductVersion } from "@/lib/use-product-version"

export default function SettingsPage() {
  const [tab, setTab] = useState("about")
  const version = useProductVersion()

  return (
    <main className="bg-background">
      <div className="container mx-auto px-6">
        <div className="border-b py-4">
          <h1 className="text-xl font-semibold">Settings</h1>
          <p className="text-[15px] text-muted-foreground">Manage settings for this Agent Registry install.</p>
        </div>

        <Tabs value={tab} onValueChange={setTab} className="py-6">
          {/* An underline marks the selected tab, so it never reads as a focus ring. */}
          <TabsList role="tablist" className="flex h-auto w-full rounded-none border-b bg-transparent p-0">
            <TabsTrigger
              value="about"
              role="tab"
              id="settings-about-tab"
              aria-controls="settings-about-panel"
              aria-selected={tab === "about"}
              className="relative rounded-b-none rounded-t-md bg-transparent px-3 pb-2.5 pt-1.5 shadow-none transition-none aria-selected:after:absolute aria-selected:after:inset-x-1 aria-selected:after:bottom-[-1px] aria-selected:after:h-[2px] aria-selected:after:rounded-full aria-selected:after:bg-primary hover:bg-accent/50 active:bg-accent"
            >
              About
            </TabsTrigger>
          </TabsList>
          <TabsContent
            value="about"
            role="tabpanel"
            id="settings-about-panel"
            aria-labelledby="settings-about-tab"
            className="mt-6"
          >
            <AboutVersion state={version} />
          </TabsContent>
        </Tabs>
      </div>
    </main>
  )
}
