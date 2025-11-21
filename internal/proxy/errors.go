package proxy

import "errors"

var (
	// ErrPoolClosed indicates the connection pool is closed
	ErrPoolClosed = errors.New("connection pool is closed")

	// ErrProxyUnreachable indicates the proxy server cannot be reached
	ErrProxyUnreachable = errors.New("proxy server unreachable")

	// ErrAuthFailed indicates proxy authentication failed
	ErrAuthFailed = errors.New("proxy authentication failed")

	// ErrTimeout indicates a timeout occurred
	ErrTimeout = errors.New("proxy connection timeout")

	// ErrUnsupportedProtocol indicates an unsupported protocol
	ErrUnsupportedProtocol = errors.New("unsupported protocol")
)
