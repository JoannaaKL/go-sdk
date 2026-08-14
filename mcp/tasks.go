// Copyright 2025 The Go MCP SDK Authors. All rights reserved.
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package mcp

import "fmt"

// ExtensionTasks is the identifier of the MCP Tasks extension, which lets a
// server answer a request with a durable task handle instead of the request's
// normal result. The client then polls the handle for completion.
//
// Declare it with [ClientCapabilities.AddExtension] or
// [ServerCapabilities.AddExtension], and test for it with
// [ClientCapabilities.HasExtension] or [ServerCapabilities.HasExtension].
//
// Declaring this extension is a promise to the peer, and this SDK does not yet
// implement task execution:
//
//   - A client that declares it must be prepared for any eligible request to
//     return a task handle in place of the result it asked for.
//   - A server that declares it must serve tasks/get, tasks/update and
//     tasks/cancel.
//
// Neither [NewClient] nor [NewServer] declares it by default. Do not declare it
// unless you implement that behavior yourself.
//
// See https://github.com/modelcontextprotocol/ext-tasks.
const ExtensionTasks = "io.modelcontextprotocol/tasks"

// UnsupportedTaskResultError reports that a peer answered a request with a task
// handle from the io.modelcontextprotocol/tasks extension, which this version
// of the SDK cannot resolve.
//
// A conforming server only returns a task handle to a client that declared
// [ExtensionTasks] on the request, so this error normally indicates a
// misbehaving server. It is also returned if you declared the extension
// yourself, via [ClientCapabilities.AddExtension], without implementing the
// polling flow.
type UnsupportedTaskResultError struct {
	// TaskID is the identifier of the task the peer created, if it supplied
	// one. It can be used to drive the task manually, or to cancel it.
	TaskID string
}

func (e *UnsupportedTaskResultError) Error() string {
	return fmt.Sprintf("peer returned a task handle (taskId %q) for the %s extension, "+
		"which this SDK does not implement", e.TaskID, ExtensionTasks)
}
