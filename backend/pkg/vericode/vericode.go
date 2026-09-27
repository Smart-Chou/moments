package vericode

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"sync"
	"time"
)

const (
	codeTTL       = 5 * time.Minute  // 验证码有效期
	sendCooldown  = 60 * time.Second // 同一邮箱同一场景的发送冷却
	maxFailCount  = 5                // 最大校验失败次数，超过后验证码失效
	codeMaxLength = 1000000          // 6位数字码
)

// entry 验证码条目
type entry struct {
	code      string
	expiresAt time.Time
	sentAt    time.Time
	failCount int
}

// Store 进程内验证码存储（key = email|scene，注册/重置场景互不干扰）
type Store struct {
	mu sync.Mutex
	m  map[string]entry
}

func NewStore() *Store {
	return &Store{m: make(map[string]entry)}
}

func key(email, scene string) string {
	return email + "|" + scene
}

// CanSend 检查是否满足再次发送条件（冷却期内返回错误）
func (s *Store) CanSend(email, scene string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if e, ok := s.m[key(email, scene)]; ok {
		if time.Since(e.sentAt) < sendCooldown {
			return fmt.Errorf("发送过于频繁，请稍后再试")
		}
	}
	return nil
}

// Set 生成并存储 6 位数字验证码，返回验证码；顺手清理过期项防 map 膨胀
func (s *Store) Set(email, scene string) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for k, e := range s.m {
		if now.After(e.expiresAt) {
			delete(s.m, k)
		}
	}

	n, err := rand.Int(rand.Reader, big.NewInt(codeMaxLength))
	code := "000000"
	if err == nil {
		code = fmt.Sprintf("%06d", n.Int64())
	}

	s.m[key(email, scene)] = entry{
		code:      code,
		expiresAt: now.Add(codeTTL),
		sentAt:    now,
	}
	return code
}

// Remove 删除验证码（发送失败时调用，允许立即重发）
func (s *Store) Remove(email, scene string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, key(email, scene))
}

// Verify 校验验证码：不存在/过期→提示过期；失败次数达上限→失效；错误则计数+1；成功即删除（一次性）
func (s *Store) Verify(email, scene, code string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	k := key(email, scene)
	e, ok := s.m[k]
	if !ok || time.Now().After(e.expiresAt) {
		delete(s.m, k)
		return fmt.Errorf("验证码已过期，请重新获取")
	}
	if e.failCount >= maxFailCount {
		delete(s.m, k)
		return fmt.Errorf("错误次数过多，请重新获取验证码")
	}
	if e.code != code {
		e.failCount++
		s.m[k] = e
		return fmt.Errorf("验证码不正确")
	}
	delete(s.m, k)
	return nil
}
