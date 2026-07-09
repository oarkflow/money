package money

import "encoding/binary"

const (
	protoFieldAmount   = 1
	protoFieldCurrency = 2
	protoFieldDecimals = 3
)

// MarshalProto allocates once and emits a canonical protobuf payload.
func (m Money) MarshalProto() []byte {
	buf := make([]byte, 0, 48)
	return m.AppendProto(buf)
}

// AppendProto writes into caller-provided memory to avoid allocations.
func (m Money) AppendProto(dst []byte) []byte {
	dst = append(dst, byte(protoFieldAmount<<3)|0)
	dst = encodeVarint(dst, zigZagEncode(m.amount))

	dst = append(dst, byte(protoFieldCurrency<<3)|2)
	dst = encodeVarint(dst, uint64(len(m.currency.Code)))
	dst = append(dst, m.currency.Code...)

	dst = append(dst, byte(protoFieldDecimals<<3)|0)
	dst = encodeVarint(dst, uint64(uint8(m.currency.Decimals)))
	return dst
}

// UnmarshalProto decodes the protobuf payload without heap churn.
func (m *Money) UnmarshalProto(b []byte) error {
	var (
		amount       int64
		amountSeen   bool
		code         string
		decimals     int8
		decimalsSeen bool
	)

	for i := 0; i < len(b); {
		key, n, ok := decodeVarint(b[i:])
		if !ok {
			return ErrCorruptProto
		}
		i += n
		field := key >> 3
		wire := key & 7

		switch field {
		case protoFieldAmount:
			if wire != 0 {
				return ErrCorruptProto
			}
			val, consumed, ok := decodeVarint(b[i:])
			if !ok {
				return ErrCorruptProto
			}
			i += consumed
			amount = zigZagDecode(val)
			amountSeen = true

		case protoFieldCurrency:
			if wire != 2 {
				return ErrCorruptProto
			}
			ln, consumed, ok := decodeVarint(b[i:])
			if !ok {
				return ErrCorruptProto
			}
			i += consumed
			end := i + int(ln)
			if end > len(b) {
				return ErrCorruptProto
			}
			code = string(b[i:end])
			i = end

		case protoFieldDecimals:
			if wire != 0 {
				return ErrCorruptProto
			}
			val, consumed, ok := decodeVarint(b[i:])
			if !ok || val > uint64(maxCurrencyDecimals) {
				return ErrCorruptProto
			}
			i += consumed
			decimals = int8(val)
			decimalsSeen = true

		default:
			switch wire {
			case 0:
				_, consumed, ok := decodeVarint(b[i:])
				if !ok {
					return ErrCorruptProto
				}
				i += consumed
			case 2:
				ln, consumed, ok := decodeVarint(b[i:])
				if !ok {
					return ErrCorruptProto
				}
				i += consumed
				if i+int(ln) > len(b) {
					return ErrCorruptProto
				}
				i += int(ln)
			default:
				return ErrCorruptProto
			}
		}
	}

	if !amountSeen || code == "" {
		return ErrCorruptProto
	}

	curr, ok := GetCurrency(code)
	if !ok {
		if !decimalsSeen {
			return ErrInvalidCurrency
		}
		var err error
		curr, err = newCurrencyChecked(code, decimals, "", "")
		if err != nil {
			return err
		}
	} else if decimalsSeen && curr.Decimals != decimals {
		return ErrInvalidCurrency
	}

	m.amount = amount
	m.currency = curr
	return nil
}

func encodeVarint(dst []byte, v uint64) []byte {
	for v >= 0x80 {
		dst = append(dst, byte(v)|0x80)
		v >>= 7
	}
	return append(dst, byte(v))
}

func decodeVarint(src []byte) (uint64, int, bool) {
	var (
		value uint64
		shift uint
	)
	for i, b := range src {
		value |= uint64(b&0x7F) << shift
		if b < 0x80 {
			return value, i + 1, true
		}
		shift += 7
		if shift >= 64 {
			return 0, 0, false
		}
	}
	return 0, 0, false
}

func zigZagEncode(v int64) uint64 {
	return uint64(v<<1) ^ uint64(v>>63)
}

func zigZagDecode(v uint64) int64 {
	return int64((v >> 1) ^ uint64(-(int64(v & 1))))
}

// FlatBuffers section ///////////////////////////////////////////////////////

const (
	fbFieldCount = 3
	fbVTableSize = 4 + 2*fbFieldCount
	fbTableSize  = 20
)

// FlatBufferSize returns the exact byte budget for a money flatbuffer.
func (m Money) FlatBufferSize() int {
	stringSection := align4(4 + len(m.currency.Code) + 1)
	tableStart := alignUp(4+fbVTableSize, 8)
	return tableStart + fbTableSize + stringSection
}

// MarshalFlatBuffer allocates the exact slice and marshals the table.
func (m Money) MarshalFlatBuffer() ([]byte, error) {
	size := m.FlatBufferSize()
	buf := make([]byte, size)
	if err := m.WriteFlatBuffer(buf); err != nil {
		return nil, err
	}
	return buf, nil
}

// WriteFlatBuffer serializes into caller-provided storage.
func (m Money) WriteFlatBuffer(buf []byte) error {
	need := m.FlatBufferSize()
	if len(buf) < need {
		return ErrSmallBuffer
	}

	code := m.currency.Code
	stringStart := alignUp(alignUp(4+fbVTableSize, 8)+fbTableSize, 4)
	stringLen := len(code)
	total := need
	for i := 0; i < total; i++ {
		buf[i] = 0
	}

	tableStart := alignUp(4+fbVTableSize, 8)
	rootOffset := uint32(tableStart)
	binary.LittleEndian.PutUint32(buf[:4], rootOffset)

	vtableStart := 4
	binary.LittleEndian.PutUint16(buf[vtableStart:], fbVTableSize)
	binary.LittleEndian.PutUint16(buf[vtableStart+2:], fbTableSize)
	binary.LittleEndian.PutUint16(buf[vtableStart+4:], 4)
	binary.LittleEndian.PutUint16(buf[vtableStart+6:], 12)
	binary.LittleEndian.PutUint16(buf[vtableStart+8:], 16)

	binary.LittleEndian.PutUint32(buf[tableStart:], uint32(tableStart-vtableStart))
	binary.LittleEndian.PutUint64(buf[tableStart+4:], uint64(m.amount))

	currencyField := tableStart + 12
	currencyOffset := uint32(stringStart - currencyField)
	binary.LittleEndian.PutUint32(buf[currencyField:], currencyOffset)

	buf[tableStart+16] = byte(m.currency.Decimals)

	binary.LittleEndian.PutUint32(buf[stringStart:], uint32(stringLen))
	copy(buf[stringStart+4:], code)
	buf[stringStart+4+stringLen] = 0
	return nil
}

// UnmarshalFlatBuffer parses the custom money flatbuffer.
func (m *Money) UnmarshalFlatBuffer(b []byte) error {
	if len(b) < 4 {
		return ErrCorruptFlatbuf
	}
	tableStart := int(binary.LittleEndian.Uint32(b[:4]))
	if tableStart <= 0 || tableStart+fbTableSize > len(b) {
		return ErrCorruptFlatbuf
	}

	vtableStart := tableStart - int(binary.LittleEndian.Uint32(b[tableStart:]))
	if vtableStart < 4 || vtableStart+fbVTableSize > len(b) {
		return ErrCorruptFlatbuf
	}

	amountOffset := int(binary.LittleEndian.Uint16(b[vtableStart+4:]))
	currencyOffset := int(binary.LittleEndian.Uint16(b[vtableStart+6:]))
	decimalsOffset := int(binary.LittleEndian.Uint16(b[vtableStart+8:]))

	amountPos := tableStart + amountOffset
	currencyPos := tableStart + currencyOffset
	decimalsPos := tableStart + decimalsOffset

	if amountPos+8 > len(b) || currencyPos+4 > len(b) || decimalsPos >= len(b) {
		return ErrCorruptFlatbuf
	}

	amount := int64(binary.LittleEndian.Uint64(b[amountPos:]))

	strOff := int(binary.LittleEndian.Uint32(b[currencyPos:]))
	stringStart := currencyPos + strOff
	if stringStart+4 > len(b) {
		return ErrCorruptFlatbuf
	}
	stringLen := int(binary.LittleEndian.Uint32(b[stringStart:]))
	strData := stringStart + 4
	if strData+stringLen > len(b) {
		return ErrCorruptFlatbuf
	}
	code := string(b[strData : strData+stringLen])

	decimals := int8(b[decimalsPos])
	if validateDecimals(decimals) != nil {
		return ErrCorruptFlatbuf
	}

	curr, ok := GetCurrency(code)
	if !ok {
		var err error
		curr, err = newCurrencyChecked(code, decimals, "", "")
		if err != nil {
			return err
		}
	} else if curr.Decimals != decimals {
		return ErrInvalidCurrency
	}

	m.amount = amount
	m.currency = curr
	return nil
}

func align4(n int) int {
	return (n + 3) &^ 3
}

func alignUp(n, align int) int {
	mask := align - 1
	return (n + mask) &^ mask
}
