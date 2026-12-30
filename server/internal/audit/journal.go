package audit

import (
	"bufio"
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/Dr0nj/regente-server/internal/db"
	"github.com/Dr0nj/regente-server/internal/packing"
)

// Cada bloco é independente e tem checksum Zstd. O ACK só é publicado
// depois do Sync. A assinatura original de cada registro continua obrigatória.
const magic = "RGAUD1\n"
const stride = 4096
const maxBlock = MaxBatchBytes + 1024

type point struct{ seq, offset int64 }

func frame(raw []byte) ([]byte, error) {
	if len(raw) == 0 || len(raw) > maxBlock {
		return nil, fmt.Errorf("audit block size out of bounds")
	}
	b := packing.Compress(raw)
	if len(b) > maxBlock+4096 {
		return nil, fmt.Errorf("audit frame too large")
	}
	return append(binary.BigEndian.AppendUint32(nil, uint32(len(b))), b...), nil
}

// Percorre a partir da primeira linha ou de um bloco indexado. Uma cauda
// parcial nunca é tratada como EOF limpo.
func walkJournal(f *os.File, offset, end int64, packed bool, visit func(db.AuditRecord, int64) error) error {
	rd := bufio.NewReaderSize(io.NewSectionReader(f, offset, end-offset), maxBlock+1)
	for offset < end {
		start := offset
		var block []byte
		if packed {
			var header [4]byte
			if _, err := io.ReadFull(rd, header[:]); err != nil {
				return err
			}
			n := binary.BigEndian.Uint32(header[:])
			if n == 0 || n > maxBlock+4096 {
				return fmt.Errorf("invalid audit frame length")
			}
			buf := make([]byte, n)
			if _, err := io.ReadFull(rd, buf); err != nil {
				return err
			}
			var err error
			block, err = packing.Unpack(buf, maxBlock)
			if err != nil {
				return err
			}
			offset += 4 + int64(n)
		} else {
			line, err := rd.ReadSlice('\n')
			if err != nil {
				return fmt.Errorf("incomplete audit journal: %w", err)
			}
			block = line
			offset += int64(len(line))
		}
		for len(block) > 0 {
			line, tail, ok := bytes.Cut(block, []byte{'\n'})
			if !ok {
				return fmt.Errorf("incomplete collector record")
			}
			var r db.AuditRecord
			if err := json.Unmarshal(line, &r); err != nil {
				return fmt.Errorf("invalid collector record: %w", err)
			}
			if err := visit(r, start); err != nil {
				return err
			}
			block = tail
		}
	}
	return nil
}

func (c *Collector) remember(a ACK, offset int64) {
	if (a.Seq-1)%stride == 0 {
		c.points = append(c.points, point{a.Seq, offset})
	}
	c.last = a
}

// Só o prefixo já verificado é consultado em replay. Um índice esparso
// substitui o antigo mapa de todos os recibos em RAM.
func (c *Collector) matches(records []db.AuditRecord) bool {
	if len(records) == 0 {
		return true
	}
	first := records[0].Seq
	if first < 1 || first > c.last.Seq {
		return false
	}
	i := sort.Search(len(c.points), func(i int) bool { return c.points[i].seq > first }) - 1
	if i < 0 {
		return false
	}
	found := 0
	stop := fmt.Errorf("receipt range complete")
	err := walkJournal(c.file, c.points[i].offset, c.end, c.packed, func(old db.AuditRecord, _ int64) error {
		if old.Seq < first {
			return nil
		}
		if old != records[found] || db.VerifyAuditRecord(old, c.public, old.Previous, first+int64(found)) != nil {
			return fmt.Errorf("receipt mismatch")
		}
		found++
		if found == len(records) {
			return stop
		}
		return nil
	})
	return err == stop && found == len(records)
}

func OpenCollector(path, publicHex, token string) (*Collector, error) {
	return OpenJournal(path, publicHex, token, false)
}

// OpenJournal conserva JSONL por padrão. A conversão explícita exige um
// único escritor. Só substitui o arquivo após validar a cadeia inteira,
// sincronizar e reler os blocos produzidos.
func OpenJournal(path, publicHex, token string, compress bool) (*Collector, error) {
	key, err := hex.DecodeString(strings.TrimSpace(publicHex))
	if err != nil || len(key) != ed25519.PublicKeySize || len(token) < 32 {
		return nil, fmt.Errorf("collector requires a public key and a token of at least 32 characters")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0600)
	if err != nil {
		return nil, err
	}
	ok := false
	defer func() {
		if !ok {
			f.Close()
		}
	}()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || (runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0) {
		return nil, fmt.Errorf("collector journal requires an owner-only regular file")
	}
	c := &Collector{file: f, public: key, token: token, end: info.Size()}
	header := make([]byte, len(magic))
	_, err = f.ReadAt(header, 0)
	c.packed = err == nil && string(header) == magic
	start := int64(0)
	if c.packed {
		start = int64(len(magic))
	}
	var upgrade *os.File
	var group bytes.Buffer
	expected := sha256.New()
	var newEnd int64
	flush := func() error {
		if group.Len() == 0 {
			return nil
		}
		b, e := frame(group.Bytes())
		if e != nil {
			return e
		}
		if _, e = upgrade.Write(b); e != nil {
			return e
		}
		newEnd += int64(len(b))
		group.Reset()
		return nil
	}
	if compress && !c.packed {
		upgrade, err = os.CreateTemp(filepath.Dir(path), ".collector-*.part")
		if err != nil {
			return nil, err
		}
		defer func() {
			if upgrade != nil {
				upgrade.Close()
				os.Remove(upgrade.Name())
			}
		}()
		if _, err = upgrade.WriteString(magic); err != nil {
			return nil, err
		}
		newEnd = int64(len(magic))
	}
	err = walkJournal(f, start, c.end, c.packed, func(r db.AuditRecord, off int64) error {
		if r.Stream == "" || (c.last.Stream != "" && r.Stream != c.last.Stream) {
			return fmt.Errorf("collector stream mismatch")
		}
		if e := db.VerifyAuditRecord(r, c.public, c.last.Hash, c.last.Seq+1); e != nil {
			return e
		}
		if upgrade != nil {
			b, e := json.Marshal(r)
			if e != nil {
				return e
			}
			if group.Len()+len(b)+1 > MaxBatchBytes {
				if e = flush(); e != nil {
					return e
				}
			}
			off = newEnd
			expected.Write(b)
			group.Write(b)
			group.WriteByte('\n')
		}
		c.remember(ACK{r.Stream, r.Seq, r.Hash}, off)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("invalid audit journal, restore verified copy: %w", err)
	}
	if upgrade != nil {
		if err = flush(); err != nil {
			return nil, err
		}
		if err = upgrade.Sync(); err != nil {
			return nil, err
		}
		got := sha256.New()
		if _, err = upgrade.ReadAt(header, 0); err != nil || string(header) != magic {
			return nil, fmt.Errorf("invalid journal header after conversion")
		}
		err = walkJournal(upgrade, int64(len(magic)), newEnd, true, func(r db.AuditRecord, _ int64) error {
			b, e := json.Marshal(r)
			if e == nil {
				got.Write(b)
			}
			return e
		})
		if err != nil || !bytes.Equal(expected.Sum(nil), got.Sum(nil)) {
			return nil, fmt.Errorf("journal conversion verification failed")
		}
		now, e := os.Lstat(path)
		if e != nil || !os.SameFile(info, now) || now.Size() != info.Size() || !info.ModTime().Equal(now.ModTime()) {
			return nil, fmt.Errorf("source changed during journal conversion")
		}
		if err = upgrade.Close(); err != nil {
			return nil, err
		}
		if err = f.Close(); err != nil {
			return nil, err
		}
		if err = os.Rename(upgrade.Name(), path); err != nil {
			return nil, err
		}
		upgrade = nil
		if runtime.GOOS != "windows" {
			dir, e := os.Open(filepath.Dir(path))
			if e != nil {
				return nil, e
			}
			e = dir.Sync()
			dir.Close()
			if e != nil {
				return nil, e
			}
		}
		f, err = os.OpenFile(path, os.O_RDWR|os.O_APPEND, 0600)
		if err != nil {
			return nil, err
		}
		c.file, c.packed, c.end = f, true, newEnd
	}
	ok = true
	return c, nil
}
