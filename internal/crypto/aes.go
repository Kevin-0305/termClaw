package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"io"

	"golang.org/x/crypto/pbkdf2"
)

const (
	saltSize   = 16
	iterations = 100_000
	keySize    = 32 // AES-256
)

// DeriveKey 从 passphrase + salt 派生 AES-256 密钥（PBKDF2-SHA256）
func DeriveKey(passphrase string, salt []byte) []byte {
	return pbkdf2.Key([]byte(passphrase), salt, iterations, keySize, sha256.New)
}

// Encrypt 使用 AES-256-GCM 加密明文，返回 [salt(16) | nonce(12) | ciphertext+tag]
func Encrypt(plaintext []byte, passphrase string) ([]byte, error) {
	salt := make([]byte, saltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, err
	}

	key := DeriveKey(passphrase, salt)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	ciphertext := gcm.Seal(nil, nonce, plaintext, nil)

	// 拼接：salt | nonce | ciphertext
	result := make([]byte, 0, saltSize+len(nonce)+len(ciphertext))
	result = append(result, salt...)
	result = append(result, nonce...)
	result = append(result, ciphertext...)
	return result, nil
}

// Decrypt 解密 Encrypt 产生的密文
func Decrypt(data []byte, passphrase string) ([]byte, error) {
	if len(data) < saltSize+12 {
		return nil, errors.New("crypto: ciphertext too short")
	}

	salt := data[:saltSize]
	key := DeriveKey(passphrase, salt)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < saltSize+nonceSize {
		return nil, errors.New("crypto: ciphertext too short")
	}

	nonce := data[saltSize : saltSize+nonceSize]
	ciphertext := data[saltSize+nonceSize:]

	return gcm.Open(nil, nonce, ciphertext, nil)
}

// EncryptString / DecryptString 字符串便捷包装
func EncryptString(plaintext, passphrase string) ([]byte, error) {
	return Encrypt([]byte(plaintext), passphrase)
}

func DecryptString(data []byte, passphrase string) (string, error) {
	b, err := Decrypt(data, passphrase)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
