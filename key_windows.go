package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

type blob struct {
	Size uint32
	Data *byte
}

func protect(data []byte, decrypt bool) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("boş veri")
	}
	name := "CryptProtectData"
	if decrypt {
		name = "CryptUnprotectData"
	}
	in := blob{uint32(len(data)), &data[0]}
	var out blob
	ok, _, e := syscall.NewLazyDLL("crypt32.dll").NewProc(name).Call(uintptr(unsafe.Pointer(&in)), 0, 0, 0, 0, 1, uintptr(unsafe.Pointer(&out)))
	runtime.KeepAlive(data)
	if ok == 0 {
		return nil, e
	}
	defer syscall.NewLazyDLL("kernel32.dll").NewProc("LocalFree").Call(uintptr(unsafe.Pointer(out.Data)))
	return append([]byte(nil), unsafe.Slice(out.Data, out.Size)...), nil
}
func keyPath() (string, error) {
	p, e := os.UserConfigDir()
	return filepath.Join(p, "VaioAgent", "provider.dpapi"), e
}
func storeKey(k string) error {
	p, e := keyPath()
	if e != nil {
		return e
	}
	if k == "" {
		e = os.Remove(p)
		if os.IsNotExist(e) {
			return nil
		}
		return e
	}
	data, e := protect([]byte(k), false)
	if e != nil {
		return e
	}
	if e = os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		return e
	}
	return os.WriteFile(p, data, 0600)
}
func loadKey() string {
	p, e := keyPath()
	if e != nil {
		return ""
	}
	b, e := os.ReadFile(p)
	if e != nil {
		return ""
	}
	data, _ := protect(b, true)
	return string(data)
}

func geminiKeyPath() (string, error) {
	p, e := os.UserConfigDir()
	return filepath.Join(p, "VaioAgent", "gemini.dpapi"), e
}

func storeGeminiKey(k string) error {
	p, e := geminiKeyPath()
	if e != nil {
		return e
	}
	if k == "" {
		e = os.Remove(p)
		if os.IsNotExist(e) {
			return nil
		}
		return e
	}
	data, e := protect([]byte(k), false)
	if e != nil {
		return e
	}
	if e = os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		return e
	}
	return os.WriteFile(p, data, 0600)
}

func loadGeminiKey() string {
	p, e := geminiKeyPath()
	if e != nil {
		return ""
	}
	b, e := os.ReadFile(p)
	if e != nil {
		return ""
	}
	data, _ := protect(b, true)
	return string(data)
}

func syntheticKeyPath() (string, error) {
	p, e := os.UserConfigDir()
	return filepath.Join(p, "VaioAgent", "synthetic.dpapi"), e
}

func storeSyntheticKey(k string) error {
	p, e := syntheticKeyPath()
	if e != nil {
		return e
	}
	if k == "" {
		e = os.Remove(p)
		if os.IsNotExist(e) {
			return nil
		}
		return e
	}
	data, e := protect([]byte(k), false)
	if e != nil {
		return e
	}
	if e = os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		return e
	}
	return os.WriteFile(p, data, 0600)
}

func loadSyntheticKey() string {
	p, e := syntheticKeyPath()
	if e != nil {
		return ""
	}
	b, e := os.ReadFile(p)
	if e != nil {
		return ""
	}
	data, _ := protect(b, true)
	return string(data)
}
func openPage(url string) {
	exec.Command(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"), url).Run()
}
