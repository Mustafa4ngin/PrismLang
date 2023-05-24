package compiler

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
)

var magic = [4]byte{'P', 'R', 'S', 'M'}

const serializeVersion byte = 1

func SerializeFunction(fn *FunctionObj) ([]byte, error) {
	var buf bytes.Buffer
	w := &serialWriter{w: &buf}

	buf.Write(magic[:])
	buf.WriteByte(serializeVersion)

	w.writeString(fn.Name)
	w.writeInt32(int32(fn.Arity))
	w.writeInt32(int32(fn.UpvalueCount))

	w.writeInt32(int32(len(fn.Chunk.Code)))
	buf.Write(fn.Chunk.Code)

	w.writeInt32(int32(len(fn.Chunk.Constants)))
	for _, c := range fn.Chunk.Constants {
		if err := w.writeConstant(c); err != nil {
			return nil, err
		}
	}

	w.writeInt32(int32(len(fn.Chunk.Lines)))
	for _, lr := range fn.Chunk.Lines {
		w.writeInt32(int32(lr.StartOffset))
		w.writeInt32(int32(lr.Line))
	}

	return buf.Bytes(), nil
}

func DeserializeFunction(data []byte) (*FunctionObj, error) {
	r := &serialReader{r: bytes.NewReader(data)}

	var m [4]byte
	if _, err := io.ReadFull(r.r, m[:]); err != nil {
		return nil, fmt.Errorf("read magic: %w", err)
	}
	if m != magic {
		return nil, fmt.Errorf("invalid magic bytes")
	}

	ver, err := r.readByte()
	if err != nil {
		return nil, err
	}
	if ver != serializeVersion {
		return nil, fmt.Errorf("unsupported version: %d", ver)
	}

	name, _ := r.readString()
	arity, _ := r.readInt32()
	upvalueCount, _ := r.readInt32()

	codeLen, _ := r.readInt32()
	code := make([]byte, codeLen)
	io.ReadFull(r.r, code)

	constLen, _ := r.readInt32()
	constants := make([]interface{}, constLen)
	for i := 0; i < int(constLen); i++ {
		constants[i], _ = r.readConstant()
	}

	lineLen, _ := r.readInt32()
	lines := make([]LineRun, lineLen)
	for i := 0; i < int(lineLen); i++ {
		offset, _ := r.readInt32()
		line, _ := r.readInt32()
		lines[i] = LineRun{StartOffset: int(offset), Line: int(line)}
	}

	chunk := &Chunk{
		Code:      code,
		Constants: constants,
		Lines:     lines,
		Name:      name,
		constIdx:  make(map[interface{}]int),
	}
	for i, c := range constants {
		chunk.constIdx[c] = i
	}

	return &FunctionObj{
		Chunk:        chunk,
		Name:         name,
		Arity:        int(arity),
		UpvalueCount: int(upvalueCount),
	}, nil
}

type serialWriter struct {
	w io.Writer
}

func (sw *serialWriter) writeInt32(v int32) {
	binary.Write(sw.w, binary.LittleEndian, v)
}

func (sw *serialWriter) writeInt64(v int64) {
	binary.Write(sw.w, binary.LittleEndian, v)
}

func (sw *serialWriter) writeFloat64(v float64) {
	binary.Write(sw.w, binary.LittleEndian, math.Float64bits(v))
}

func (sw *serialWriter) writeString(s string) {
	sw.writeInt32(int32(len(s)))
	io.WriteString(sw.w, s)
}

func (sw *serialWriter) writeConstant(c interface{}) error {
	switch v := c.(type) {
	case int64:
		sw.w.(io.Writer).Write([]byte{0x01})
		sw.writeInt64(v)
	case float64:
		sw.w.(io.Writer).Write([]byte{0x02})
		sw.writeFloat64(v)
	case string:
		sw.w.(io.Writer).Write([]byte{0x03})
		sw.writeString(v)
	case *FunctionObj:
		sw.w.(io.Writer).Write([]byte{0x04})
		data, err := SerializeFunction(v)
		if err != nil {
			return err
		}
		sw.writeInt32(int32(len(data)))
		sw.w.(io.Writer).Write(data)
	default:
		sw.w.(io.Writer).Write([]byte{0x00})
	}
	return nil
}

type serialReader struct {
	r *bytes.Reader
}

func (sr *serialReader) readByte() (byte, error) {
	return sr.r.ReadByte()
}

func (sr *serialReader) readInt32() (int32, error) {
	var v int32
	err := binary.Read(sr.r, binary.LittleEndian, &v)
	return v, err
}

func (sr *serialReader) readInt64() (int64, error) {
	var v int64
	err := binary.Read(sr.r, binary.LittleEndian, &v)
	return v, err
}

func (sr *serialReader) readFloat64() (float64, error) {
	var bits uint64
	err := binary.Read(sr.r, binary.LittleEndian, &bits)
	return math.Float64frombits(bits), err
}

func (sr *serialReader) readString() (string, error) {
	length, err := sr.readInt32()
	if err != nil {
		return "", err
	}
	buf := make([]byte, length)
	_, err = io.ReadFull(sr.r, buf)
	return string(buf), err
}

func (sr *serialReader) readConstant() (interface{}, error) {
	tag, err := sr.readByte()
	if err != nil {
		return nil, err
	}
	switch tag {
	case 0x01:
		return sr.readInt64()
	case 0x02:
		return sr.readFloat64()
	case 0x03:
		return sr.readString()
	case 0x04:
		length, _ := sr.readInt32()
		data := make([]byte, length)
		io.ReadFull(sr.r, data)
		return DeserializeFunction(data)
	default:
		return nil, nil
	}
}