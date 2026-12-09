//go:build tinygo

package async

import (
	"fmt"
	"internal/task"
	"runtime"
	"sync"
	"unsafe"
)

// This is the TinyGo implementation. Exports are stackful and every goroutine
// is a thread that blocks on its own waitable set. A thread that blocks in
// waitable-set.wait does not stop the other threads. There is no callback
// loop, no task state and no scheduler idle hook.

// TINYGO: Defer and the wake replace DrainHook. Their state is per thread.
var (
	localMu sync.Mutex
	defers  = map[*task.Task][]func(){}
	wakes   = map[*task.Task]*Wake{}
)

// Defer runs f on the calling thread after the export body returned its
// result. The export does not complete until f returns.
func Defer(f func()) {
	t := task.Current()
	localMu.Lock()
	defers[t] = append(defers[t], f)
	localMu.Unlock()
}

// Run runs the body of an async export on the calling thread, then the
// functions that the body registered with Defer.
func Run(closure func()) uint32 {
	closure()
	t := task.Current()
	localMu.Lock()
	fs := defers[t]
	delete(defers, t)
	localMu.Unlock()
	for _, f := range fs {
		f()
	}
	return CALLBACK_CODE_EXIT
}

// Cancelled is the panic value of SubtaskWait when the subtask was cancelled
// because its wake fired.
type Cancelled struct{}

// A Wake makes SubtaskWait on the thread that set it cancel the subtask when
// the waitable, a read in progress, has an event.
type Wake struct {
	Waitable uint32

	// Fired is set when the waitable had an event.
	Fired bool
}

// SetWake sets the wake for the calling thread. Nil clears it.
func SetWake(w *Wake) {
	t := task.Current()
	localMu.Lock()
	if w == nil {
		delete(wakes, t)
	} else {
		wakes[t] = w
	}
	localMu.Unlock()
}

// Callback is not used. Exports are stackful and have no callback.
func Callback(event0, event1, event2 uint32) uint32 {
	panic("async: callback exports are not used")
}

// waitFor blocks the calling thread until the waitable has an event and
// returns the event and its payload.
func waitFor(handle uint32) (event, payload uint32) {
	set := waitableSetNew()
	waitableJoin(handle, set)
	var buf [2]uint32
	pinner := runtime.Pinner{}
	pinner.Pin(&buf)
	event = waitableSetWait(set, unsafe.Pointer(&buf[0]))
	pinner.Unpin()
	waitableJoin(handle, 0)
	waitableSetDrop(set)
	return event, buf[1]
}

func SubtaskWait(status uint32) {
	subtask := status >> 4
	status = status & 0xF

	switch status {
	case STATUS_STARTING, STATUS_STARTED:
		localMu.Lock()
		wake := wakes[task.Current()]
		localMu.Unlock()
		if wake == nil {
			event, payload := waitFor(subtask)
			if event != EVENT_SUBTASK || payload != STATUS_RETURNED {
				panic(fmt.Sprintf("unexpected subtask event %v payload %v", event, payload))
			}
			subtaskDrop(subtask)
			return
		}

		set := waitableSetNew()
		waitableJoin(subtask, set)
		waitableJoin(wake.Waitable, set)
		var buf [2]uint32
		pinner := runtime.Pinner{}
		pinner.Pin(&buf)
		event := waitableSetWait(set, unsafe.Pointer(&buf[0]))
		pinner.Unpin()
		// A waitable in a set cannot be used synchronously, so leave the set
		// before the cancel.
		waitableJoin(wake.Waitable, 0)
		waitableJoin(subtask, 0)
		waitableSetDrop(set)
		state := buf[1]
		if event != EVENT_SUBTASK {
			wake.Fired = true
			state = subtaskCancel(subtask)
		}
		subtaskDrop(subtask)
		if state != STATUS_RETURNED {
			panic(Cancelled{})
		}

	case STATUS_RETURNED:

	default:
		panic(fmt.Sprintf("unexpected subtask status: %v", status))
	}
}

func FutureOrStreamWait(code uint32, handle int32) (uint32, uint32) {
	if code == RETURN_CODE_BLOCKED {
		_, code = waitFor(uint32(handle))
	}

	count := code >> 4
	code = code & 0xF

	return code, count
}

func Yield() {
	runtime.Gosched()
}

//go:wasmimport $root [waitable-set-new]
//go:noescape
func waitableSetNew() uint32

//go:wasmimport $root [waitable-set-wait]
//go:noescape
func waitableSetWait(waitableSet uint32, eventPayload unsafe.Pointer) uint32

//go:wasmimport $root [waitable-set-drop]
//go:noescape
func waitableSetDrop(waitableSet uint32)

//go:wasmimport $root [waitable-join]
//go:noescape
func waitableJoin(waitable, waitableSet uint32)

//go:wasmimport $root [subtask-drop]
//go:noescape
func subtaskDrop(subtask uint32)

//go:wasmimport $root [subtask-cancel]
//go:noescape
func subtaskCancel(subtask uint32) uint32
