;; Minimal example WASM plugin for dbm.
;; Replies to initialize/describe with a fixed name, ignoring the request.
;; Compile with: wat2wasm fake.wat -o fake.wasm

(module
  ;; Exported linear memory
  (memory (export "memory") 1)

  ;; JSON response: {"jsonrpc":"2.0","id":0,"result":{...}}
  (data (i32.const 1024) "{\"jsonrpc\":\"2.0\",\"id\":0,\"result\":{\"protocol\":1,\"name\":\"wasmfake\",\"kind\":\"fake\",\"capabilities\":[]}}")

  ;; Reserve 16 bytes for the request (simplified bump allocator).
  (func (export "alloc") (param i32) (result i32)
    i32.const 16)

  ;; No-op: a bump allocator does not reuse memory.
  (func (export "dealloc") (param i32) (param i32))

  ;; Return (1024 << 32) | 98, the response pointer and length.
  (func (export "invoke") (param i32) (param i32) (result i64)
    i64.const 4398046511104
    i64.const 98
    i64.or)
)
