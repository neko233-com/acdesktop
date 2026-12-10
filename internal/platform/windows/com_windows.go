//go:build windows

package windows

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// comPtr is one COM interface pointer. It is never a Go pointer, so the
// collector neither moves nor frees what it names; Release frees it.
type comPtr = unsafe.Pointer

var (
	modOle32    = windows.NewLazySystemDLL("ole32.dll")
	modOleAut32 = windows.NewLazySystemDLL("oleaut32.dll")
	modUser32   = windows.NewLazySystemDLL("user32.dll")

	procCoInitializeEx   = modOle32.NewProc("CoInitializeEx")
	procCoCreateInstance = modOle32.NewProc("CoCreateInstance")
	procSysAllocString   = modOleAut32.NewProc("SysAllocString")
	procSysFreeString    = modOleAut32.NewProc("SysFreeString")
)

const (
	clsctxInprocServer  = 1
	coinitMultithreaded = 0
)

var (
	// CLSID_CUIAutomation8 is the object Windows 8 and later register; the
	// legacy CLSID_CUIAutomation is tried second for older images.
	clsidCUIAutomation8 = guidFrom(0xE22AD333, 0xB25F, 0x460C, [8]byte{0x83, 0xD0, 0x05, 0x81, 0x10, 0x73, 0x95, 0xC9})
	clsidCUIAutomation  = guidFrom(0xFF48DBA4, 0x60EF, 0x4201, [8]byte{0xAA, 0x87, 0x54, 0x10, 0x3E, 0x59, 0xBE, 0x2C})
	iidIUIAutomation    = guidFrom(0x30CBE57D, 0xD9D0, 0x452A, [8]byte{0xAB, 0x13, 0x7A, 0xC5, 0xAC, 0x48, 0x25, 0xEE})
)

func guidFrom(data1 uint32, data2, data3 uint16, data4 [8]byte) windows.GUID {
	return windows.GUID{Data1: data1, Data2: data2, Data3: data3, Data4: data4}
}

func failed(hr uintptr) bool { return int32(uint32(hr)) < 0 }

func hrError(op string, hr uintptr) error {
	return fmt.Errorf("%s: hresult 0x%08x", op, uint32(hr))
}

// comCall invokes one COM interface method by vtable slot. Slot 0-2 are
// IUnknown; a platform interface starts at slot 3.
func comCall(obj comPtr, slot int, args ...uintptr) (uintptr, error) {
	if obj == nil {
		return 0, fmt.Errorf("nil COM interface")
	}
	vtbl := *(*unsafe.Pointer)(obj)
	fn := *(*uintptr)(unsafe.Add(vtbl, uintptr(slot)*unsafe.Sizeof(uintptr(0))))
	if fn == 0 {
		return 0, fmt.Errorf("null vtable slot %d", slot)
	}
	call := make([]uintptr, 0, len(args)+1)
	call = append(call, uintptr(obj))
	call = append(call, args...)
	r, _, _ := syscall.SyscallN(fn, call...)
	runtime.KeepAlive(obj)
	if failed(r) {
		return r, hrError(fmt.Sprintf("vtable slot %d", slot), r)
	}
	return r, nil
}

func comRelease(obj comPtr) {
	if obj == nil {
		return
	}
	_, _ = comCall(obj, 2)
}

func coInitialize() error {
	hr, _, _ := procCoInitializeEx.Call(0, uintptr(coinitMultithreaded))
	if failed(hr) && int32(uint32(hr)) != 1 {
		return hrError("CoInitializeEx", hr)
	}
	return nil
}

func coCreateAutomation() (comPtr, error) {
	var lastErr error
	for _, clsid := range []*windows.GUID{&clsidCUIAutomation8, &clsidCUIAutomation} {
		var out unsafe.Pointer
		hr, _, _ := procCoCreateInstance.Call(
			uintptr(unsafe.Pointer(clsid)),
			0,
			uintptr(clsctxInprocServer),
			uintptr(unsafe.Pointer(&iidIUIAutomation)),
			uintptr(unsafe.Pointer(&out)),
		)
		if failed(hr) {
			lastErr = hrError("CoCreateInstance(CUIAutomation)", hr)
			continue
		}
		if out == nil {
			lastErr = fmt.Errorf("CoCreateInstance returned no interface")
			continue
		}
		return out, nil
	}
	return nil, lastErr
}

func bstrString(p *uint16) string {
	if p == nil {
		return ""
	}
	s := windows.UTF16PtrToString(p)
	_, _, _ = procSysFreeString.Call(uintptr(unsafe.Pointer(p)))
	return s
}

// bstrAlloc builds a BSTR and hands back its address as the raw word COM
// expects, so no uintptr ever flows back into an unsafe.Pointer here.
func bstrAlloc(s string) (uintptr, error) {
	utf16, err := windows.UTF16PtrFromString(s)
	if err != nil {
		return 0, err
	}
	p, _, _ := procSysAllocString.Call(uintptr(unsafe.Pointer(utf16)))
	if p == 0 {
		return 0, fmt.Errorf("SysAllocString failed")
	}
	return p, nil
}

func bstrFree(p uintptr) {
	if p != 0 {
		_, _, _ = procSysFreeString.Call(p)
	}
}
