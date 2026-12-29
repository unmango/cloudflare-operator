package xds

// KeepaliveMinTime exposes the server's ping enforcement to the specs.
const KeepaliveMinTime = keepaliveMinTime

// XDSPingWindow is the longest Envoy can hold a dead xDS stream: one ping
// interval with its default 15% jitter, then the ping's timeout.
const XDSPingWindow = xdsPingInterval*115/100 + xdsPingTimeout
