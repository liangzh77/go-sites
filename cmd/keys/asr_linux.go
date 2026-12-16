package main

import (
	"context"
	"net"
	"net/http"
	"os/user"
	"strconv"
	"syscall"
)

// Other members of the chat socket's group do not get access to ASR.
func (a *app) enableASR(srv *http.Server, mux *http.ServeMux) {
	u, err := user.Lookup("kejian-infer")
	if err != nil {
		return
	}
	srv.ConnContext = func(ctx context.Context, c net.Conn) context.Context {
		unix, ok := c.(*net.UnixConn)
		if !ok {
			return ctx
		}
		raw, err := unix.SyscallConn()
		if err != nil {
			return ctx
		}
		var cred *syscall.Ucred
		var sockErr error
		err = raw.Control(func(fd uintptr) {
			cred, sockErr = syscall.GetsockoptUcred(int(fd), syscall.SOL_SOCKET, syscall.SO_PEERCRED)
		})
		if err == nil && sockErr == nil && cred != nil && strconv.FormatUint(uint64(cred.Uid), 10) == u.Uid {
			return context.WithValue(ctx, asrCaller{}, true)
		}
		return ctx
	}
	mux.HandleFunc("POST /v1/tools/asr", a.localASR)
}
