//go:build wasip1

// Package plugin — host function imports.
//
// These declarations bind Go functions to the "interstorm" WASM host module
// exported by the interstorm API server runtime (platform/plugin/runtime.go).
// They are only compiled when targeting GOOS=wasip1.
package plugin

// interstorm.log(level i32, msgPtr i64, msgLen i64)
//
//go:wasmimport interstorm log
//go:noescape
func hostLog(level int32, ptr, length int64)

// interstorm.db_query(sqlPtr i64, sqlLen i64, paramsPtr i64, paramsLen i64, resultPtrPtr i64, resultLenPtr i64)
//
// Deprecated: has no error channel, so a query that fails to execute is
// indistinguishable from one that succeeded with zero rows. Use
// hostDBQuery2. Kept only so already-compiled plugin binaries that still
// import this signature keep working against newer hosts.
//
//go:wasmimport interstorm db_query
//go:noescape
func hostDBQuery(sqlPtr, sqlLen, paramsPtr, paramsLen, resultPtrPtr, resultLenPtr int64)

// interstorm.db_query2(sqlPtr i64, sqlLen i64, paramsPtr i64, paramsLen i64, resultPtrPtr i64, resultLenPtr i64, errPtrPtr i64, errLenPtr i64)
//
//go:wasmimport interstorm db_query2
//go:noescape
func hostDBQuery2(sqlPtr, sqlLen, paramsPtr, paramsLen, resultPtrPtr, resultLenPtr, errPtrPtr, errLenPtr int64)

// interstorm.db_exec(sqlPtr i64, sqlLen i64, paramsPtr i64, paramsLen i64, rowsAffectedPtr i64, errPtrPtr i64, errLenPtr i64)
//
//go:wasmimport interstorm db_exec
//go:noescape
func hostDBExec(sqlPtr, sqlLen, paramsPtr, paramsLen, rowsAffectedPtr, errPtrPtr, errLenPtr int64)

// interstorm.storage_get(keyPtr i64, keyLen i64, valuePtrPtr i64, valueLenPtr i64)
//
//go:wasmimport interstorm storage_get
//go:noescape
func hostStorageGet(keyPtr, keyLen, valuePtrPtr, valueLenPtr int64)

// interstorm.storage_set(keyPtr i64, keyLen i64, valuePtr i64, valueLen i64) -> ok i32
//
//go:wasmimport interstorm storage_set
//go:noescape
func hostStorageSet(keyPtr, keyLen, valuePtr, valueLen int64) int32

// interstorm.storage_delete(keyPtr i64, keyLen i64) -> ok i32
//
//go:wasmimport interstorm storage_delete
//go:noescape
func hostStorageDelete(keyPtr, keyLen int64) int32

// interstorm.cache_get(keyPtr i64, keyLen i64, valuePtrPtr i64, valueLenPtr i64)
//
//go:wasmimport interstorm cache_get
//go:noescape
func hostCacheGet(keyPtr, keyLen, valuePtrPtr, valueLenPtr int64)

// interstorm.cache_set(keyPtr i64, keyLen i64, valuePtr i64, valueLen i64, ttlSeconds i32) -> ok i32
//
//go:wasmimport interstorm cache_set
//go:noescape
func hostCacheSet(keyPtr, keyLen, valuePtr, valueLen int64, ttlSeconds int32) int32

// interstorm.cache_delete(keyPtr i64, keyLen i64) -> ok i32
//
//go:wasmimport interstorm cache_delete
//go:noescape
func hostCacheDelete(keyPtr, keyLen int64) int32

// interstorm.event_emit(topicPtr i64, topicLen i64, payloadPtr i64, payloadLen i64) -> ok i32
//
//go:wasmimport interstorm event_emit
//go:noescape
func hostEventEmit(topicPtr, topicLen, payloadPtr, payloadLen int64) int32

// interstorm.fetch(reqPtr i64, reqLen i64, resPtrPtr i64, resLenPtr i64)
//
//go:wasmimport interstorm fetch
//go:noescape
func hostFetch(reqPtr, reqLen, resPtrPtr, resLenPtr int64)

// interstorm.activity_record(payloadPtr i64, payloadLen i64) -> ok i32
//
//go:wasmimport interstorm activity_record
//go:noescape
func hostActivityRecord(payloadPtr, payloadLen int64) int32

// interstorm.config_get(keyPtr i64, keyLen i64, valuePtrPtr i64, valueLenPtr i64)
//
//go:wasmimport interstorm config_get
//go:noescape
func hostConfigGet(keyPtr, keyLen, valuePtrPtr, valueLenPtr int64)

// interstorm.permission_check(actionPtr i64, actionLen i64) -> ok i32 — whether
// the caller may perform the given IAM action ("<domain>:<verb>").
//
//go:wasmimport interstorm permission_check
//go:noescape
func hostPermissionCheck(permissionPtr, permissionLen int64) int32

// interstorm.settings_get(resPtrPtr i64, resLenPtr i64)
//
//go:wasmimport interstorm settings_get
//go:noescape
func hostSettingsGet(resPtrPtr, resLenPtr int64)
