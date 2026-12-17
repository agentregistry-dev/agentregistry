"use client"

import { useEffect, useState } from "react"
import { getVersionV0 } from "@/lib/admin-api"
import { productVersion, type ProductVersion } from "@/lib/product-version"

export type ProductVersionState =
  | { loading: true }
  | { loading: false; version: ProductVersion | null }

// Module level, so every caller shares one request and the version logs once per page load.
let request: Promise<ProductVersion | null> | undefined
let loaded: ProductVersion | null | undefined

export function loadProductVersion() {
  request ??= getVersionV0()
    .then(({ data }) => (data ? productVersion(data.version, data.git_commit, data.build_time) : null))
    .catch(() => null)
    .then((version) => {
      loaded = version
      if (version) console.info(version.logLine)
      return version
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
