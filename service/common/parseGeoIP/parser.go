package parseGeoIP

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"sync"

	"github.com/v2rayA/v2rayA/kernel/v2ray/asset"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
)

type parserResult struct {
	ipv4 []string
	ipv6 []string
}

type parserCacheKey struct {
	path        string
	size        int64
	modTime     int64
	countryCode string
}

var parserCache = make(map[parserCacheKey]parserResult)
var parserCacheMu sync.Mutex

func Parser(filename string, countryCode string) ([]string, []string, error) {
	realpath, err := asset.GetV2rayLocationAsset(filename)
	if err != nil {
		return nil, nil, err
	}
	// Serialize misses, including stat, so a waiter cannot restore an old generation.
	parserCacheMu.Lock()
	defer parserCacheMu.Unlock()
	info, err := os.Stat(realpath)
	if err != nil {
		return nil, nil, err
	}

	cacheKey := parserCacheKey{
		path:        realpath,
		size:        info.Size(),
		modTime:     info.ModTime().UnixNano(),
		countryCode: countryCode,
	}
	if result, ok := parserCache[cacheKey]; ok {
		return result.ipv4, result.ipv6, nil
	}
	for key := range parserCache {
		if key.path == realpath && (key.size != cacheKey.size || key.modTime != cacheKey.modTime) {
			delete(parserCache, key)
		}
	}

	f, err := os.Open(realpath)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()

	ipv4List, ipv6List, err := parseGeoIP(f, info.Size(), countryCode)
	if err != nil {
		return ipv4List, ipv6List, err
	}

	parserCache[cacheKey] = parserResult{ipv4: ipv4List, ipv6: ipv6List}
	return ipv4List, ipv6List, nil
}

// maxCountryField bounds the country code field, which is a two-letter code or
// a short group name such as PRIVATE.
const maxCountryField = 64

func parseGeoIP(r io.Reader, size int64, countryCode string) ([]string, []string, error) {
	br := bufio.NewReader(r)

	// GeoIPList contains repeated GeoIP messages in field 1. The asset is
	// roughly 22 MiB, too much to hold in memory on a router with 256 MiB of
	// RAM. Read one entry at a time, skip unrelated countries without loading
	// them and stop at the requested one.
	for size > 0 {
		tag, err := readUvarint(br, &size)
		if err != nil {
			return nil, nil, err
		}
		if tag != protowire.EncodeTag(1, protowire.BytesType) {
			return nil, nil, fmt.Errorf("unexpected tag %d in geoip list", tag)
		}
		length, err := readUvarint(br, &size)
		if err != nil {
			return nil, nil, err
		}
		if size < 0 || length > uint64(size) {
			return nil, nil, io.ErrUnexpectedEOF
		}
		size -= int64(length)

		head, err := br.Peek(int(min(length, maxCountryField)))
		if err != nil {
			return nil, nil, err
		}
		if isOtherCountry(head, countryCode) {
			if _, err := br.Discard(int(length)); err != nil {
				return nil, nil, err
			}
			continue
		}

		entryData := make([]byte, length)
		if _, err := io.ReadFull(br, entryData); err != nil {
			return nil, nil, err
		}
		var geo GeoIP
		if err := proto.Unmarshal(entryData, &geo); err != nil {
			return nil, nil, err
		}
		if geo.CountryCode != countryCode {
			continue
		}

		var ipv4List []string
		var ipv6List []string
		for _, c := range geo.Cidr {
			ip := net.IP(c.Ip)
			if strings.Contains(ip.String(), ":") {
				ipv6List = append(ipv6List, fmt.Sprintf("%s/%d", ip.String(), c.Prefix))
			} else {
				if strings.Contains(ip.String(), "198.18.0.0") {
					// 跳过fakeip
					continue
				}
				ipv4List = append(ipv4List, fmt.Sprintf("%s/%d", ip.String(), c.Prefix))
			}
		}
		return ipv4List, ipv6List, nil
	}

	return nil, nil, nil
}

func readUvarint(br *bufio.Reader, size *int64) (uint64, error) {
	v, err := binary.ReadUvarint(br)
	if err != nil {
		return 0, err
	}
	*size -= int64(protowire.SizeVarint(v))
	return v, nil
}

// isOtherCountry reads the country code, which encoders write first, without
// allocating the CIDRs after it. The decoder handles any other layout.
func isOtherCountry(entry []byte, countryCode string) bool {
	number, wireType, n := protowire.ConsumeTag(entry)
	if n < 0 || number != 1 || wireType != protowire.BytesType {
		return false
	}
	code, m := protowire.ConsumeBytes(entry[n:])
	return m >= 0 && string(code) != countryCode
}
