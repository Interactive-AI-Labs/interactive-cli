package platform

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

const nameCacheTTL = 5 * time.Minute

type nameCacheEntry struct {
	Id string `json:"id"`
	At int64  `json:"at"`
}

// UseNameCache caches organization and project name → id lookups under dir, per host and credentials.
func (c *APIClient) UseNameCache(dir string) {
	h := sha256.New()
	for _, s := range []string{c.hostname, c.token, c.apiKey} {
		h.Write([]byte(s + "\x00"))
	}
	for _, ck := range c.cookies {
		if ck != nil {
			h.Write([]byte(ck.Name + "=" + ck.Value + "\x00"))
		}
	}
	c.nameCachePath = filepath.Join(dir, "name-cache", hex.EncodeToString(h.Sum(nil))[:16]+".json")
}

func (c *APIClient) readNameCache() map[string]nameCacheEntry {
	entries := map[string]nameCacheEntry{}
	if data, err := os.ReadFile(c.nameCachePath); err == nil {
		_ = json.Unmarshal(data, &entries)
	}
	return entries
}

func (c *APIClient) cachedId(key string) (string, bool) {
	if c.nameCachePath == "" {
		return "", false
	}
	e, ok := c.readNameCache()[key]
	if !ok || time.Since(time.Unix(e.At, 0)) >= nameCacheTTL {
		return "", false
	}
	c.usedNameCache = true
	return e.Id, true
}

// storeId is best-effort; a lost write between processes only costs a refetch.
func (c *APIClient) storeId(key, id string) {
	if c.nameCachePath == "" {
		return
	}
	entries := c.readNameCache()
	for k, e := range entries {
		if time.Since(time.Unix(e.At, 0)) >= nameCacheTTL {
			delete(entries, k)
		}
	}
	entries[key] = nameCacheEntry{Id: id, At: time.Now().Unix()}
	data, err := json.Marshal(entries)
	if err != nil {
		return
	}
	dir := filepath.Dir(c.nameCachePath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return
	}
	_, werr := tmp.Write(data)
	cerr := tmp.Close()
	if werr != nil || cerr != nil || os.Rename(tmp.Name(), c.nameCachePath) != nil {
		_ = os.Remove(tmp.Name())
	}
}
