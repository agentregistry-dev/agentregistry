"use client"

import { useEffect, useSyncExternalStore } from "react"
import { getVersionV0 } from "@/lib/admin-api"
import { productVersion, type ProductVersion } from "@/lib/product-version"

export type ProductVersionState =
  | { loading: true }
  | { loading: false; version: ProductVersion | null }

const LOADING: ProductVersionState = { loading: true }

// Module level, so every consumer shares one request and the version logs once per page load.
// A failed request is dropped; the next mount retries and the result reaches every consumer.
let request: Promise<ProductVersion | null> | undefined
let snapshot: ProductVersionState = LOADING
const listeners = new Set<() => void>()

function publish(next: ProductVersionState) {
  snapshot = next
  listeners.forEach((listener) => listener())
}

export function loadProductVersion() {
  // A retry after a failure shows loading again, not `Version unknown.`, until it settles.
  if (!request && !snapshot.loading) publish(LOADING)
  request ??= getVersionV0()
    .then(({ data, error }) => {
      if (!data) throw error ?? new Error("No version data")
      const version = productVersion(data.version, data.git_commit, data.build_time)
      if (version) console.info(version.logLine)
      publish({ loading: false, version })
      return version
    })
    .catch(() => {
      request = undefined
      publish({ loading: false, version: null })
      return null
    })
  return request
}

function subscribe(listener: () => void) {
  listeners.add(listener)
  return () => {
    listeners.delete(listener)
  }
}

/** The running build's version, fetched from `/v0/version`; `null` when unknown or the fetch fails. */
export function useProductVersion(): ProductVersionState {
  const state = useSyncExternalStore(subscribe, () => snapshot, () => LOADING)
  useEffect(() => {
    loadProductVersion()
  }, [])
  return state
}
