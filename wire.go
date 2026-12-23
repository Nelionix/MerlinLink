package main

import (
	"bytes"
	"compress/zlib"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"time"
)

// Public initial pairing value for the UniFi L3 device protocol. Only use
// initial pairing on a trusted segment. This is not a trust anchor.
const bootstrap = "ba86f2bbe107c7c57eb5f2690775c712"
const maxBody = 1024 * 1024

var malformed = errors.New("некорректный ответ inform")
var be = binary.BigEndian

func controllerURL(s string) error {
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "http" || u.Path != "/inform" || u.User != nil || s != "http://"+u.Host+"/inform" {
		return errors.New("нужен http://IPv4:порт/inform")
	}
	ip, err := netip.ParseAddrPort(u.Host)
	if err != nil || ip.Port() == 0 || !ip.Addr().Is4() || (!ip.Addr().IsPrivate() && !ip.Addr().IsLoopback()) {
		return errors.New("укажите частный IPv4 и порт контроллера")
	}
	return nil
}

func blockFor(key string) (cipher.Block, error) {
	raw, err := hex.DecodeString(key)
	if err != nil || len(raw) != 16 {
		return nil, malformed
	}
	return aes.NewCipher(raw)
}

func encodeFrame(mac, key string, gcm bool, v any) ([]byte, error) {
	hw, e := net.ParseMAC(mac)
	if e != nil || len(hw) != 6 {
		return nil, malformed
	}
	block, e := blockFor(key)
	if e != nil {
		return nil, e
	}
	var buf bytes.Buffer
	writer := zlib.NewWriter(&buf)
	if e = json.NewEncoder(writer).Encode(v); e != nil {
		return nil, e
	}
	if e = writer.Close(); e != nil {
		return nil, e
	}
	body := buf.Bytes()
	header := make([]byte, 40)
	copy(header, "TNBU")
	be.PutUint32(header[4:], 1)
	copy(header[8:], hw)
	be.PutUint32(header[32:], 1)
	iv := header[16:32]
	if _, e = rand.Read(iv); e != nil {
		return nil, e
	}
	if gcm {
		aead, e := cipher.NewGCMWithNonceSize(block, len(iv))
		if e != nil {
			return nil, e
		}
		be.PutUint16(header[14:], 11)
		be.PutUint32(header[36:], uint32(len(body)+aead.Overhead()))
		return aead.Seal(header, iv, body, header), nil
	}
	pad := aes.BlockSize - len(body)%aes.BlockSize
	body = append(body, bytes.Repeat([]byte{byte(pad)}, pad)...)
	be.PutUint16(header[14:], 3)
	be.PutUint32(header[36:], uint32(len(body)))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(body, body)
	return append(header, body...), nil
}

func readLimited(r io.Reader) ([]byte, error) {
	b, e := io.ReadAll(io.LimitReader(r, maxBody+1))
	if e != nil || len(b) > maxBody {
		return nil, malformed
	}
	return b, nil
}

func decodeFrame(frame []byte, mac, key string, requireGCM bool) ([]byte, error) {
	if len(frame) <= 40 || len(frame) > maxBody || string(frame[:4]) != "TNBU" || be.Uint32(frame[4:]) != 1 || be.Uint32(frame[32:]) != 1 || int(be.Uint32(frame[36:])) != len(frame)-40 || net.HardwareAddr(frame[8:14]).String() != mac {
		return nil, malformed
	}
	block, e := blockFor(key)
	if e != nil {
		return nil, e
	}
	flags := be.Uint16(frame[14:])
	if flags & ^uint16(11) != 0 || flags&1 == 0 || (requireGCM && flags&8 == 0) {
		return nil, malformed
	}
	iv, body := frame[16:32], frame[40:]
	if flags&8 != 0 {
		aead, e := cipher.NewGCMWithNonceSize(block, len(iv))
		if e != nil {
			return nil, e
		}
		body, e = aead.Open(nil, iv, body, frame[:40])
		if e != nil {
			return nil, malformed
		}
	} else {
		if len(body)%aes.BlockSize != 0 {
			return nil, malformed
		}
		out := make([]byte, len(body))
		cipher.NewCBCDecrypter(block, iv).CryptBlocks(out, body)
		n := int(out[len(out)-1])
		if n < 1 || n > aes.BlockSize || !bytes.Equal(out[len(out)-n:], bytes.Repeat([]byte{byte(n)}, n)) {
			return nil, malformed
		}
		body = out[:len(out)-n]
	}
	if flags&2 == 0 {
		return body, nil
	}
	zr, e := zlib.NewReader(bytes.NewReader(body))
	if e != nil {
		return nil, malformed
	}
	defer zr.Close()
	return readLimited(zr)
}

// No proxy, redirects, cookies or external names. The destination is pinned
// locally, including when a controller advertises another inform URL.
var client = &http.Client{Timeout: 8 * time.Second, Transport: &http.Transport{DisableCompression: true, MaxResponseHeaderBytes: 16384, IdleConnTimeout: 45 * time.Second}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func exchange(ctx context.Context, s Pairing, payload any) (*Reply, error) {
	if e := controllerURL(s.URL); e != nil {
		return nil, e
	}
	frame, e := encodeFrame(s.MAC, s.Key, s.GCM, payload)
	if e != nil {
		return nil, e
	}
	req, e := http.NewRequestWithContext(ctx, "POST", s.URL, bytes.NewReader(frame))
	if e != nil {
		return nil, e
	}
	req.Header.Set("Content-Type", "application/x-binary")
	res, e := client.Do(req)
	if e != nil {
		return nil, errors.New("нет связи с контроллером")
	}
	defer res.Body.Close()
	if res.StatusCode == 404 && !s.paired() {
		return nil, nil
	}
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("контроллер ответил HTTP %d", res.StatusCode)
	}
	buf, e := readLimited(res.Body)
	if e != nil {
		return nil, e
	}
	raw, e := decodeFrame(buf, s.MAC, s.Key, s.GCM)
	if e != nil {
		return nil, fmt.Errorf("%w (%s байт)", malformed, strconv.Itoa(len(buf)))
	}
	var r Reply
	if e = json.Unmarshal(raw, &r); e != nil || r.Type == "" {
		return nil, malformed
	}
	return &r, nil
}
