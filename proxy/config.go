package config

import (
	"bytes"
	"encoding/base64"
	"errors"
)

type EndpointConfig struct {
	Version            int
	Hostname           string
	Addresses          []string
	CustomSNI          string
	HasIPv6            bool
	Username           string
	Password           string
	SkipVerification   bool
	Certificate        []byte
	UpstreamProtocol   int
	AntiDPI            bool
	ClientRandomPrefix string
	Name               string
	DNSUpstreams       []string
}

func encodeVarint(value uint64) []byte {
	if value < 64 {
		return []byte{byte(value & 0x3F)}
	}

	panic("Value too large for byte")
}

func serialize(cfg EndpointConfig) ([]byte, error) {
	var buffer bytes.Buffer

	// Для адреса
	for _, addr := range cfg.Addresses {
		addrBytes := []byte(addr)
		buffer.Write(encodeVarint(0x02))
		buffer.Write(encodeVarint(uint64(len(addrBytes))))
		buffer.Write(addrBytes)
	}

	// Для днс
	if len(cfg.DNSUpstreams) != 0 {
		for _, dns := range cfg.DNSUpstreams {
			dnsBytes := []byte(dns)
			buffer.Write(encodeVarint(0x0D))
			buffer.Write(encodeVarint(uint64(len(dnsBytes))))
			buffer.Write(dnsBytes)
		}
	}

	// Для логина
	buffer.Write(encodeVarint(0x05))
	buffer.Write(encodeVarint(uint64(len(cfg.Username))))
	buffer.WriteString(cfg.Username)

	// Для пароля
	buffer.Write(encodeVarint(0x06))
	buffer.Write(encodeVarint(uint64(len(cfg.Password))))
	buffer.WriteString(cfg.Password)

	// Для имени хоста
	buffer.Write(encodeVarint(0x01))
	buffer.Write(encodeVarint(uint64(len(cfg.Hostname))))
	buffer.WriteString(cfg.Hostname)

	// Для протокола
	if cfg.UpstreamProtocol != 0 {
		buffer.Write(encodeVarint(0x09))
		buffer.Write(encodeVarint(uint64(1)))
		buffer.WriteByte(byte(cfg.UpstreamProtocol))
	} else {
		buffer.Write(encodeVarint(0x09))
		buffer.Write(encodeVarint(uint64(1)))
		buffer.WriteByte(byte(0x01))
	}

	// Для IPv6
	buffer.Write(encodeVarint(0x04))
	buffer.Write(encodeVarint(uint64(1)))
	if cfg.HasIPv6 {
		buffer.WriteByte(byte(0x01))
	} else {
		buffer.WriteByte(byte(0x00))
	}

	// Для пропуска верефикации
	buffer.Write(encodeVarint(0x07))
	buffer.Write(encodeVarint(uint64(1)))
	if cfg.SkipVerification {
		buffer.WriteByte(byte(0x01))
	} else {
		buffer.WriteByte(byte(0x00))
	}

	// Для Anti-DPI
	buffer.Write(encodeVarint(0x0A))
	buffer.Write(encodeVarint(uint64(1)))
	if cfg.AntiDPI {
		buffer.WriteByte(byte(0x01))
	} else {
		buffer.WriteByte(byte(0x00))
	}

	// Для версии
	if cfg.Version != 0 {
		buffer.Write(encodeVarint(0x00))
		buffer.Write(encodeVarint(uint64(1)))
		buffer.WriteByte(byte(cfg.Version))
	}

	// Для сертификата
	if len(cfg.Certificate) != 0 {
		buffer.Write(encodeVarint(0x08))
		buffer.Write(encodeVarint(uint64(len(cfg.Certificate))))
		buffer.Write(cfg.Certificate)
	}

	// Для кастомного имени сервера
	if cfg.CustomSNI != "" {
		buffer.Write(encodeVarint(0x03))
		buffer.Write(encodeVarint(uint64(len(cfg.CustomSNI))))
		buffer.WriteString(cfg.CustomSNI)
	}

	// Для префикса клиента
	if cfg.ClientRandomPrefix != "" {
		buffer.Write(encodeVarint(0x0B))
		buffer.Write(encodeVarint(uint64(len(cfg.ClientRandomPrefix))))
		buffer.WriteString(cfg.ClientRandomPrefix)
	}

	// Для имени сервера
	if cfg.Name != "" {
		buffer.Write(encodeVarint(0x0C))
		buffer.Write(encodeVarint(uint64(len(cfg.Name))))
		buffer.WriteString(cfg.Name)
	}

	result_data := buffer.Bytes()
	return result_data, nil

}

func cfg_validator(cfg EndpointConfig) error {

	if cfg.Hostname == "" || cfg.Username == "" || len(cfg.Addresses) <= 0 || cfg.Password == "" {
		return errors.New("Отсутствует один из обязательных параметров")
	}

	return nil
}

func NewDeepLink(data *EndpointConfig) (string, error) {

	if cfg_validator(*data) != nil {
		return "", errors.New("Ошибка в конфиге")
	} else {
		ser_data, error := serialize(*data)

		if error == nil {
			encoded := base64.RawURLEncoding.EncodeToString(ser_data)
			deepLink := "tt://?" + encoded
			return deepLink, nil
		}
	}

	return "", errors.New("Ошибка передачи аргумента")
}
