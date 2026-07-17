package u2smsg

import (
	"bufio"
	"encoding/binary"
	"errors"
	"io"
	"iter"
	"net"
)

type SmallMessage struct {
	Raw [65536]byte
	Len uint16
}

func (s *SmallMessage) ToSlice() []byte {
	return s.Raw[:s.Len]
}

func (s *SmallMessage) Length() int {
	return int(s.Len)
}

type StreamConn struct {
	*net.UnixConn
	*bufio.Reader
}

func (s StreamConn) Close() error { return s.UnixConn.Close() }

func (s StreamConn) GetMsg(buf *SmallMessage) error {
	length, err := s.getLength()
	if nil != err {
		return err
	}

	buf.Len = length

	return s.getData(buf)
}

func (s StreamConn) ToMessages() iter.Seq2[*SmallMessage, error] {
	return func(yield func(*SmallMessage, error) bool) {
		var buf SmallMessage
		for {
			err := s.GetMsg(&buf)
			if errors.Is(err, io.EOF) {
				return
			}

			if !yield(&buf, err) {
				return
			}
		}
	}
}

func (s StreamConn) getLength() (uint16, error) {
	var buf [2]byte
	_, err := io.ReadFull(s.Reader, buf[:])
	if nil != err {
		return 0, err
	}

	var length uint16 = binary.BigEndian.Uint16(buf[:])
	return length, nil
}

func (s StreamConn) getData(buf *SmallMessage) error {
	var expectedLen int = buf.Length()
	var lmtd []byte = buf.Raw[:expectedLen]
	_, err := io.ReadFull(s.Reader, lmtd)
	return err
}

type StreamListener struct{ *net.UnixListener }

func (l StreamListener) Close() error { return l.UnixListener.Close() }

func (l StreamListener) AcceptUnix() (StreamConn, error) {
	ucon, err := l.UnixListener.AcceptUnix()
	return StreamConn{
		UnixConn: ucon,
		Reader:   bufio.NewReader(ucon),
	}, err
}

type StreamAddr struct{ *net.UnixAddr }

func (a StreamAddr) ListenUnix() (StreamListener, error) {
	ulis, err := net.ListenUnix("unix", a.UnixAddr)
	return StreamListener{UnixListener: ulis}, err
}

type StreamPath string

func (p StreamPath) AsString() string { return string(p) }

func (p StreamPath) ToAddr() StreamAddr {
	return StreamAddr{
		UnixAddr: &net.UnixAddr{
			Name: p.AsString(),
			Net:  "unix",
		},
	}
}
