// Generated from OpenAPI by harness-core. Keep positional IPC callers type-safe.
import * as client from './client'
export const operations = {
  "status": () => client.callStatus(),
  "check": () => client.callCheck(),
  "set": (input: Parameters<typeof client.callSet>[0]["input"]) => client.callSet({ input }),
  "clear": () => client.callClear()
} as const

export type Method = keyof typeof operations
export type Args<M extends Method> = Parameters<(typeof operations)[M]>
export type Result<M extends Method> = Awaited<ReturnType<(typeof operations)[M]>>
export function invoke<M extends Method>(method: M, ...args: Args<M>): Promise<Result<M>> {
  if (!Object.hasOwn(operations, method)) throw Error('Invalid plugin method')
  const call = operations[method] as (...args: Args<M>) => Promise<Result<M>>
  return call(...args)
}
