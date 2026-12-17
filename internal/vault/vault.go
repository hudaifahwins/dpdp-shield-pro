package vault

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// EnvelopeEntry stores a per-session wrapped DEK + AES-256-GCM encrypted token map.
type EnvelopeEntry struct {
	WrappedDEK string `json:"wrapped_dek"`
	Nonce      string `json:"nonce"`
	Ciphertext string `json:"ciphertext"`
	ExpiresAt  int64  `json:"expires_at"`
}

// Vault provides AES-256-GCM envelope-encrypted ephemeral session token storage
// backed by Valkey/Redis with a thread-safe in-memory TTL fallback for local dev.
type Vault struct {
	masterKEK []byte
	ttl       time.Duration
	rdb       *redis.Client

	sessionLocks [64]sync.Mutex
	memMu        sync.RWMutex
	mem          map[string]EnvelopeEntry
}

func (v *Vault) shardLock(sessionID string) *sync.Mutex {
	h := fnv.New32a()
	_, _ = h.Write([]byte(sessionID))
	return &v.sessionLocks[h.Sum32()%64]
}

// New creates a Vault using a 32-byte Master KEK (hex-encoded) and optional Redis/Valkey URL.
func New(masterKEKHex string, redisURL string, ttl time.Duration) (*Vault, error) {
	kek, err := hex.DecodeString(masterKEKHex)
	if err != nil || len(kek) != 32 {
		return nil, errors.New("master KEK must be 64 hex chars (32 bytes)")
	}
	if ttl <= 0 {
		ttl = 30 * time.Minute
	}
	v := &Vault{
		masterKEK: kek,
		ttl:       ttl,
		mem:       make(map[string]EnvelopeEntry),
	}
	if redisURL != "" {
		opts, err := redis.ParseURL(redisURL)
		if err == nil {
			client := redis.NewClient(opts)
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			if err := client.Ping(ctx).Err(); err == nil {
				v.rdb = client
			}
		}
	}
	return v, nil
}

// Close closes the underlying Redis client if connected.
func (v *Vault) Close() error {
	if v.rdb != nil {
		return v.rdb.Close()
	}
	return nil
}

// GetOrCreateToken returns a deterministic, JSON-safe session token for (sessionID, entityType, rawValue)
// and persists the encrypted mapping under a per-session DEK wrapped by the Master KEK.
func (v *Vault) GetOrCreateToken(ctx context.Context, sessionID, entityType, rawValue string) (string, error) {
	if sessionID == "" {
		sessionID = "default-session"
	}
	// Deterministic short hash per session+value so repeated mentions in multi-turn conversations reuse the exact token.
	sum := sha256.Sum256([]byte(sessionID + "|" + entityType + "|" + rawValue))
	token := fmt.Sprintf("[%s:tok_%s]", entityType, hex.EncodeToString(sum[:6]))

	// Multi-pod safe path: atomic per-token Redis HSETNX + EXPIRE (zero read-modify-write races across K8s replicas)
	if v.rdb != nil {
		entry, err := v.sealSingleValue(rawValue)
		if err != nil {
			return "", err
		}
		b, _ := json.Marshal(entry)
		rkey := "rakshak:vault:h:" + sessionID
		pipe := v.rdb.Pipeline()
		pipe.HSetNX(ctx, rkey, token, b)
		pipe.Expire(ctx, rkey, v.ttl)
		if _, err := pipe.Exec(ctx); err == nil {
			return token, nil
		}
	}

	sl := v.shardLock(sessionID)
	sl.Lock()
	defer sl.Unlock()

	tokens, err := v.loadSessionMapLocked(ctx, sessionID)
	if err != nil {
		tokens = make(map[string]string)
	}
	if _, exists := tokens[token]; !exists {
		tokens[token] = rawValue
		if err := v.saveSessionMapLocked(ctx, sessionID, tokens); err != nil {
			return "", err
		}
	}
	return token, nil
}

// LookupSessionMap returns all token -> rawValue mappings for a session (decrypted in memory).
func (v *Vault) LookupSessionMap(ctx context.Context, sessionID string) (map[string]string, error) {
	if v.rdb != nil {
		rkey := "rakshak:vault:h:" + sessionID
		rawMap, err := v.rdb.HGetAll(ctx, rkey).Result()
		if err == nil && len(rawMap) > 0 {
			out := make(map[string]string, len(rawMap))
			for tok, rawJSON := range rawMap {
				var entry EnvelopeEntry
				if json.Unmarshal([]byte(rawJSON), &entry) != nil {
					continue
				}
				if val, err := v.openSingleValue(entry); err == nil {
					out[tok] = val
				}
			}
			return out, nil
		}
	}

	sl := v.shardLock(sessionID)
	sl.Lock()
	defer sl.Unlock()
	return v.loadSessionMapLocked(ctx, sessionID)
}

func (v *Vault) sealSingleValue(rawValue string) (EnvelopeEntry, error) {
	dek := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, dek); err != nil {
		return EnvelopeEntry{}, err
	}
	wrappedDEK, err := encryptAESGCMCombined(v.masterKEK, dek)
	if err != nil {
		return EnvelopeEntry{}, err
	}
	nonceB64, ctB64, err := encryptAESGCMSplit(dek, []byte(rawValue))
	if err != nil {
		return EnvelopeEntry{}, err
	}
	return EnvelopeEntry{
		WrappedDEK: wrappedDEK,
		Nonce:      nonceB64,
		Ciphertext: ctB64,
		ExpiresAt:  time.Now().Add(v.ttl).Unix(),
	}, nil
}

func (v *Vault) openSingleValue(entry EnvelopeEntry) (string, error) {
	dek, err := decryptAESGCM(v.masterKEK, entry.WrappedDEK)
	if err != nil {
		return "", err
	}
	pt, err := decryptAESGCMWithNonce(dek, entry.Nonce, entry.Ciphertext)
	if err != nil {
		return "", err
	}
	return string(pt), nil
}

func (v *Vault) loadSessionMapLocked(ctx context.Context, sessionID string) (map[string]string, error) {
	var entry EnvelopeEntry
	var found bool

	if v.rdb != nil {
		raw, err := v.rdb.Get(ctx, "rakshak:vault:"+sessionID).Bytes()
		if err == nil {
			if err := json.Unmarshal(raw, &entry); err == nil {
				found = true
			}
		}
	}
	if !found {
		nowUnix := time.Now().Unix()
		v.memMu.RLock()
		e, ok := v.mem[sessionID]
		v.memMu.RUnlock()
		if !ok || nowUnix > e.ExpiresAt {
			if ok {
				v.memMu.Lock()
				delete(v.mem, sessionID)
				v.memMu.Unlock()
			}
			return map[string]string{}, nil
		}
		entry = e
	}

	dek, err := decryptAESGCM(v.masterKEK, entry.WrappedDEK)
	if err != nil {
		return nil, err
	}
	plaintext, err := decryptAESGCMWithNonce(dek, entry.Nonce, entry.Ciphertext)
	if err != nil {
		return nil, err
	}
	var m map[string]string
	if err := json.Unmarshal(plaintext, &m); err != nil {
		return nil, err
	}
	return m, nil
}

func (v *Vault) saveSessionMapLocked(ctx context.Context, sessionID string, tokens map[string]string) error {
	dek := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, dek); err != nil {
		return err
	}
	wrappedDEK, err := encryptAESGCMCombined(v.masterKEK, dek)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(tokens)
	if err != nil {
		return err
	}
	nonceB64, ctB64, err := encryptAESGCMSplit(dek, payload)
	if err != nil {
		return err
	}
	entry := EnvelopeEntry{
		WrappedDEK: wrappedDEK,
		Nonce:      nonceB64,
		Ciphertext: ctB64,
		ExpiresAt:  time.Now().Add(v.ttl).Unix(),
	}
	if v.rdb != nil {
		b, _ := json.Marshal(entry)
		if err := v.rdb.Set(ctx, "rakshak:vault:"+sessionID, b, v.ttl).Err(); err == nil {
			return nil
		}
	}
	nowUnix := time.Now().Unix()
	v.memMu.Lock()
	if len(v.mem) > 1024 {
		for k, e := range v.mem {
			if nowUnix > e.ExpiresAt {
				delete(v.mem, k)
			}
		}
	}
	v.mem[sessionID] = entry
	v.memMu.Unlock()
	return nil
}

func encryptAESGCMCombined(key, plaintext []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, plaintext, nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

func decryptAESGCM(key []byte, b64 string) ([]byte, error) {
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(raw) < gcm.NonceSize() {
		return nil, errors.New("ciphertext too short")
	}
	nonce, ct := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	return gcm.Open(nil, nonce, ct, nil)
}

func encryptAESGCMSplit(key, plaintext []byte) (string, string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", "", err
	}
	ct := gcm.Seal(nil, nonce, plaintext, nil)
	return base64.StdEncoding.EncodeToString(nonce), base64.StdEncoding.EncodeToString(ct), nil
}

func decryptAESGCMWithNonce(key []byte, nonceB64, ctB64 string) ([]byte, error) {
	nonce, err := base64.StdEncoding.DecodeString(nonceB64)
	if err != nil {
		return nil, err
	}
	ct, err := base64.StdEncoding.DecodeString(ctB64)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return gcm.Open(nil, nonce, ct, nil)
}
