package main

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

//go:embed patches.json
var patchData []byte

type operation struct {
	Offset int    `json:"offset"`
	Remove int    `json:"remove"`
	Insert string `json:"insert"`
}
type variant struct {
	SHA string      `json:"sha256"`
	Ops []operation `json:"ops"`
}
type manifest struct {
	SHA      string             `json:"original_sha256"`
	Size     int                `json:"original_size"`
	Variants map[string]variant `json:"variants"`
	Legacy   map[string]string  `json:"legacy"`
}

var data manifest

func init() {
	if err := json.Unmarshal(patchData, &data); err != nil {
		panic(err)
	}
}
func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func key(summons, immunity bool) string {
	a, b := "0", "0"
	if summons {
		a = "1"
	}
	if immunity {
		b = "1"
	}
	return a + b
}
func classify(b []byte) string {
	h := digest(b)
	if h == data.SHA {
		return "Original (supported)"
	}
	for k, v := range data.Variants {
		if h == v.SHA {
			return "V1.0 beta (" + k + ")"
		}
	}
	if x, ok := data.Legacy[h]; ok {
		return "Previous auto-battle build: " + x
	}
	return "Unknown / unsupported"
}
func known(b []byte) bool { return classify(b) != "Unknown / unsupported" }
func patched(original []byte, k string) ([]byte, error) {
	if len(original) != data.Size || digest(original) != data.SHA {
		return nil, errors.New("Original game file does not match the supported build.")
	}
	v, ok := data.Variants[k]
	if !ok {
		return nil, errors.New("Unknown patch variant")
	}
	var buf bytes.Buffer
	p := 0
	for _, op := range v.Ops {
		if op.Offset < p || op.Remove < 0 || op.Offset > len(original) || op.Remove > len(original)-op.Offset {
			return nil, errors.New("Invalid patch range")
		}
		insert, e := hex.DecodeString(op.Insert)
		if e != nil {
			return nil, e
		}
		buf.Write(original[p:op.Offset])
		buf.Write(insert)
		p = op.Offset + op.Remove
	}
	buf.Write(original[p:])
	b := buf.Bytes()
	if digest(b) != v.SHA {
		return nil, errors.New("Patched output checksum mismatch; nothing installed")
	}
	return b, nil
}

const backupName = "hlboot.dat.autobattle-original"

func gameFile(dir string) string { return filepath.Join(dir, "hlboot.dat") }
func readGame(dir string) ([]byte, error) {
	if dir == "" {
		return nil, errors.New("Select your Wartales installation folder first")
	}
	return os.ReadFile(gameFile(dir))
}
func original(dir string, current []byte) ([]byte, error) {
	if digest(current) == data.SHA {
		return current, nil
	}
	for _, name := range []string{backupName, "hlboot.dat.backup", "hlboot.dat.bak", "hlboot.dat.original"} {
		b, e := os.ReadFile(filepath.Join(dir, name))
		if e == nil && digest(b) == data.SHA {
			return b, nil
		}
	}
	return nil, errors.New("No verified original backup found. Restore the original hlboot.dat or verify game files in Steam, then try again.")
}
func backup(dir string, b []byte) error {
	p := filepath.Join(dir, backupName)
	old, e := os.ReadFile(p)
	if e == nil {
		if digest(old) != data.SHA {
			return errors.New("Existing launcher backup is not the supported original; refusing to overwrite it")
		}
		return nil
	}
	if !os.IsNotExist(e) {
		return e
	}
	f, e := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if e != nil {
		return e
	}
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		os.Remove(p)
		return e
	}
	old, e = os.ReadFile(p)
	if e != nil || digest(old) != data.SHA {
		return errors.New("Backup verification failed; game file left unchanged")
	}
	return nil
}
func writeVerified(dir string, before, after []byte) error {
	p := gameFile(dir)
	f, e := os.CreateTemp(dir, ".autobattle-*.tmp")
	if e != nil {
		return e
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	_, e = f.Write(after)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return e
	}
	b, e := os.ReadFile(tmp)
	if e != nil || digest(b) != digest(after) {
		return errors.New("Temporary file verification failed")
	}
	current, e := os.ReadFile(p)
	if e != nil || digest(current) != digest(before) {
		return errors.New("Game file changed during operation; refusing to overwrite")
	}
	if e = replaceFile(tmp, p); e != nil {
		return e
	}
	current, e = os.ReadFile(p)
	if e != nil || digest(current) != digest(after) {
		return errors.New("Final verification failed. Use Restore original or Steam file verification before launching.")
	}
	return nil
}
func install(dir string, summons, immunity bool) (string, error) {
	if e := ensureClosed(); e != nil {
		return "", e
	}
	b, e := readGame(dir)
	if e != nil {
		return "", e
	}
	if !known(b) {
		return "", fmt.Errorf("Unsupported or differently modded hlboot.dat. Nothing changed. SHA-256: %s", digest(b))
	}
	o, e := original(dir, b)
	if e != nil {
		return "", e
	}
	target, e := patched(o, key(summons, immunity))
	if e != nil {
		return "", e
	}
	if e = backup(dir, o); e != nil {
		return "", e
	}
	if digest(b) == digest(target) {
		return "Already installed with these options. Original backup verified.", nil
	}
	if e = writeVerified(dir, b, target); e != nil {
		return "", e
	}
	return "Installed and verified. Manual combat at launch. F8 toggle / F9 manual / F10 auto.", nil
}
func restore(dir string) (string, error) {
	if e := ensureClosed(); e != nil {
		return "", e
	}
	b, e := readGame(dir)
	if e != nil {
		return "", e
	}
	if digest(b) == data.SHA {
		return "The original supported file is already installed.", nil
	}
	if !known(b) {
		return "", errors.New("Unknown game file; refusing to overwrite another mod or a newer game build")
	}
	o, e := original(dir, b)
	if e != nil {
		return "", e
	}
	if e = writeVerified(dir, b, o); e != nil {
		return "", e
	}
	return "Original restored and verified. Backup retained.", nil
}
