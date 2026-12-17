"use client"

import { useEffect, useState } from "react"
import { getVersionV0 } from "@/lib/admin-api"
import { productVersion, type ProductVersion } from "@/lib/product-version"

export type ProductVersionState =
  | { loading: true }
  | { loading: false; version: ProductVersion | null }

// Module level, so every caller shares one request and the version logs once per page load.
// A failed request is dropped, so the next mount tries again.
let request: Promise<ProductVersion | null> | undefined
let loaded: ProductVersion | null | undefined

export function loadProductVersion() {
  request ??= getVersionV0()
    .then(({ data, error }) => {
      if (!data) throw error ?? new Error("No version data")
      const version = productVersion(data.version, data.git_commit, data.build_time)
      loaded = version
      if (version) console.info(version.logLine)
      return version
    })
    .catch(() => {
      request = undefined
      return null
    })
  return request
}

/** The running build's version, fetched from `/v0/version`; `null` when unknown or the fetch fails. */
export function useProductVersion(): ProductVersionState {
  const [state, setState] = useState<ProductVersionState>(() =>
    loaded === undefined ? { loading: true } : { loading: false, version: loaded },
  )

  useEffect(() => {
    let active = true
    loadProductVersion().then((version) => {
      if (active) setState({ loading: false, version })
    })
    return () => {
      active = false
    }
  }, [])

  return state
}
