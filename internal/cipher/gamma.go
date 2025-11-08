package cipher

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"

	"errors"
	"hash"
)

type GammaGenerator struct {
	h       hash.Hash // HMAC для генерации псевдослучайных байт
	counter uint64    // Счетчик блоков
}

func newGammaGenerator(salt []byte) *GammaGenerator {
	return &GammaGenerator{
		h:       hmac.New(sha256.New, salt),
		counter: 0,
	}
}

func (g *GammaGenerator) generateBlock() ([]byte, error) {
	g.h.Reset()

	counterBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(counterBytes, g.counter)

	_, err := g.h.Write(counterBytes)
	if err != nil {
		return nil, err
	}
	block := g.h.Sum(nil)

	g.counter++
	return block, nil
}

func (g *GammaGenerator) generateGamma(length int) ([]byte, error) {
	gamma := make([]byte, 0, length)

	fullBlocks := length / 32
	remainder := length % 32

	for range fullBlocks {
		block, err := g.generateBlock()
		if err != nil {
			return nil, err
		}
		gamma = append(gamma, block...)
	}

	if remainder > 0 {
		block, err := g.generateBlock()
		if err != nil {
			return nil, err
		}
		gamma = append(gamma, block[:remainder]...)
	}

	return gamma, nil
}

func Encrypt(data []byte, salt []byte) ([]byte, error) {
	if len(data) <= 0 && len(salt) <= 0 {
		return nil, errors.New("empty data")
	}

	gen := newGammaGenerator([]byte(salt))
	gamma, err := gen.generateGamma(len(data))
	if err != nil {
		return nil, err
	}

	encrypted := make([]byte, len(data))
	for i := range len(data) {
		encrypted[i] = data[i] ^ gamma[i]
	}

	return encrypted, nil
}

func Decrypt(data []byte, salt []byte) ([]byte, error) {
	return Encrypt(data, salt)
}
