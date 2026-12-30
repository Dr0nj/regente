// Package packing mantém os bytes lógicos de JSON inalterados. O marcador
// começa fora do alfabeto inicial de JSON e não aparece no protocolo público.
package packing

import (
	"encoding/base64"
	"errors"
	"github.com/klauspost/compress/zstd"
	"strings"
)

const prefix = "@z1:"
const MaxPlan = 1 << 30

var encoder = func() *zstd.Encoder {
	e, err := zstd.NewWriter(nil, zstd.WithEncoderConcurrency(1), zstd.WithEncoderLevel(zstd.SpeedFastest), zstd.WithWindowSize(1<<20), zstd.WithEncoderCRC(true))
	if err != nil {
		panic(err)
	}
	return e
}()

// EncodeAll e DecodeAll admitem chamadas simultâneas. Um limite por domínio
// impede que um payload curto force a alocação de um plano diário.
func decoder(limit uint64) *zstd.Decoder {
	d, err := zstd.NewReader(nil, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxMemory(limit), zstd.WithDecoderMaxWindow(1<<20), zstd.WithDecoderLowmem(true))
	if err != nil {
		panic(err)
	}
	return d
}

var small = decoder(2 << 20)
var large = decoder(MaxPlan)

func Compress(b []byte) []byte { return encoder.EncodeAll(b, nil) }
func Unpack(b []byte, limit int) ([]byte, error) {
	d := small
	if limit > 2<<20 {
		d = large
	}
	raw, err := d.DecodeAll(b, nil)
	if err != nil || len(raw) > limit || len(raw) == 0 {
		return nil, errors.New("invalid compressed record")
	}
	return raw, nil
}
func Snapshot(s string) string {
	if len(s) > 1<<20 {
		return s
	}
	return Encode(s)
}
func Encode(s string) string {
	if len(s) < 256 {
		return s
	}
	buf := Compress([]byte(s))
	if base64.RawStdEncoding.EncodedLen(len(buf))+len(prefix) >= len(s) {
		return s
	}
	return prefix + base64.RawStdEncoding.EncodeToString(buf)
}
func Decode(s string, limit int) (string, error) {
	if !strings.HasPrefix(s, prefix) {
		return s, nil
	}
	if len(s) > limit || strings.ContainsAny(s, "\r\n") {
		return "", errors.New("invalid encoded length")
	}
	b, err := base64.RawStdEncoding.Strict().DecodeString(s[len(prefix):])
	if err != nil {
		return "", err
	}
	dec, err := Unpack(b, limit)
	return string(dec), err
}
