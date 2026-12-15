/**
 * A wire message as plain data: without protobuf-es's $typeName and $unknown, and with every nested
 * message present. The SDK's messages are these once each event's reader fills the nested messages a
 * shard left out (one at its zero value doesn't come); a test builds one by hand.
 */
export type Plain<T> = T extends readonly (infer E)[]
  ? Plain<E>[]
  : T extends { $typeName: string }
    ? { [K in Exclude<keyof T, '$typeName' | '$unknown'>]: Plain<Exclude<T[K], undefined>> }
    : T

/** An event as its receiver reads it: plain, without To, the player the shard routed it to. */
export type Received<T> = Omit<Plain<T>, 'To'>
