// Command swfpatch compiles client-addon and builds a copy of the game loader SWF
// with it as document class: it takes the DoABC tags of the add-on SWF, puts them
// in front of the SymbolClass tag of the game SWF and makes the add-on the root.
// The original game SWF is only read.
package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

const (
	tagEnd         = 0
	tagSymbolClass = 76
	tagDoABC       = 82
)

type tag struct {
	code int
	data []byte
}

type movie struct {
	version byte
	header  []byte
	tags    []tag
}

func main() {
	game := flag.String("game", "frontend/s/sv/GameLoaders.swf", "original loader SWF")
	addon := flag.String("addon", "bin/autoboot.swf", "compiled add-on SWF")
	class := flag.String("class", "AutoBoot", "add-on document class")
	out := flag.String("out", "frontend/s/sv/AutoLoader.swf", "patched SWF to write")
	flex := flag.String("flex", defaultDir("FLEX_HOME", "tools", "flex"), "Flex SDK with libs/player/30.0/playerglobal.swc")
	java := flag.String("java", defaultDir("JAVA_HOME", "scoop", "apps", "temurin8-jdk", "current"), "Java 8 home")
	moduleOnly := flag.Bool("module", false, "only rebuild the reloadable panel module")
	flag.Parse()
	if err := buildModule(*flex, *java); err != nil {
		fmt.Fprintln(os.Stderr, "swfpatch: module:", err)
		os.Exit(1)
	}
	if *moduleOnly {
		return
	}
	if err := compile(*flex, *java, "AutoBoot.as", *addon); err != nil {
		fmt.Fprintln(os.Stderr, "swfpatch: compile:", err)
		os.Exit(1)
	}
	if err := run(*game, *addon, *class, *out); err != nil {
		fmt.Fprintln(os.Stderr, "swfpatch:", err)
		os.Exit(1)
	}
}

func run(gamePath, addonPath, class, outPath string) error {
	game, err := read(gamePath)
	if err != nil {
		return err
	}
	addon, err := read(addonPath)
	if err != nil {
		return err
	}
	var code []tag
	for _, t := range addon.tags {
		if t.code == tagDoABC {
			code = append(code, t)
		}
	}
	if len(code) == 0 {
		return errors.New("add-on has no DoABC tag")
	}
	patched := false
	tags := make([]tag, 0, len(game.tags)+len(code))
	for _, t := range game.tags {
		if t.code == tagSymbolClass {
			data, found, err := replaceRoot(t.data, class)
			if err != nil {
				return err
			}
			if found {
				tags = append(tags, code...)
				t.data, patched = data, true
			}
		}
		tags = append(tags, t)
	}
	if !patched {
		return errors.New("game SWF has no root symbol")
	}
	game.tags = tags
	return write(outPath, game)
}

func replaceRoot(data []byte, class string) ([]byte, bool, error) {
	if len(data) < 2 {
		return nil, false, errors.New("short SymbolClass tag")
	}
	count := binary.LittleEndian.Uint16(data)
	out := append([]byte{}, data[:2]...)
	rest, found := data[2:], false
	for range count {
		if len(rest) < 3 {
			return nil, false, errors.New("truncated SymbolClass tag")
		}
		end := bytes.IndexByte(rest[2:], 0)
		if end < 0 {
			return nil, false, errors.New("unterminated symbol name")
		}
		entry := rest[:2+end+1]
		if binary.LittleEndian.Uint16(rest) == 0 {
			entry = append(append([]byte{0, 0}, class...), 0)
			found = true
		}
		out = append(out, entry...)
		rest = rest[2+end+1:]
	}
	return out, found, nil
}

func read(path string) (*movie, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(raw) < 8 {
		return nil, fmt.Errorf("%s: not a SWF", path)
	}
	body := raw[8:]
	switch string(raw[:3]) {
	case "FWS":
	case "CWS":
		zr, err := zlib.NewReader(bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		if body, err = io.ReadAll(zr); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("%s: unsupported signature %q", path, raw[:3])
	}
	if len(body) < 1 {
		return nil, fmt.Errorf("%s: empty body", path)
	}
	rect := (5 + 4*int(body[0]>>3) + 7) / 8
	pos := rect + 4
	if pos > len(body) {
		return nil, fmt.Errorf("%s: truncated header", path)
	}
	m := &movie{version: raw[3], header: body[:pos]}
	for pos+2 <= len(body) {
		head := binary.LittleEndian.Uint16(body[pos:])
		pos += 2
		code, size := int(head>>6), int(head&0x3f)
		if size == 0x3f {
			if pos+4 > len(body) {
				return nil, fmt.Errorf("%s: truncated tag length", path)
			}
			size = int(binary.LittleEndian.Uint32(body[pos:]))
			pos += 4
		}
		if size < 0 || pos+size > len(body) {
			return nil, fmt.Errorf("%s: truncated tag %d", path, code)
		}
		m.tags = append(m.tags, tag{code: code, data: body[pos : pos+size]})
		pos += size
		if code == tagEnd {
			break
		}
	}
	return m, nil
}

func write(path string, m *movie) error {
	body := append([]byte{}, m.header...)
	for _, t := range m.tags {
		if t.code == tagEnd {
			body = binary.LittleEndian.AppendUint16(body, 0)
			continue
		}
		body = binary.LittleEndian.AppendUint16(body, uint16(t.code<<6|0x3f))
		body = binary.LittleEndian.AppendUint32(body, uint32(len(t.data)))
		body = append(body, t.data...)
	}
	var out bytes.Buffer
	out.WriteString("CWS")
	out.WriteByte(m.version)
	out.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(body)+8)))
	zw := zlib.NewWriter(&out)
	if _, err := zw.Write(body); err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return os.WriteFile(path, out.Bytes(), 0o644)
}
