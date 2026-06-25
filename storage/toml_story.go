package storage

import (
	"errors"
	"math/rand/v2"
	"os"
	"strings"
	"sync"

	"github.com/BurntSushi/toml"
)

type TomlStore struct {
	path  string
	mutex sync.RWMutex
}

type Client struct {
	Username string `toml:"username"`
	Password string `toml:"password"`
}

type Credentials struct {
	Clients []Client `toml:"client"`
}

func NewTomlStore(path string) *TomlStore {
	return &TomlStore{path: path}
}

// Для генерации случайных логина и пароля
const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func generate_random_string(length int) string {
	var random_string strings.Builder
	random_string.Grow(length)
	for i := 0; i < length; i++ {
		randomIndex := rand.IntN(len(charset))
		random_string.WriteByte(charset[randomIndex])
	}
	return random_string.String()
}

// Добавление нового пользователя
func (s *TomlStore) AddClient(username string) (password string, err error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Загрузить текущие данные
	data, err := os.ReadFile(s.path)
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}

	var creds Credentials
	if len(data) > 0 {
		if err := toml.Unmarshal(data, &creds); err != nil {
			return "", err
		}
	}

	// Проверить повторы
	for _, c := range creds.Clients {
		if c.Username == username {
			return "", errors.New("username already exists")
		}
	}

	// Добавить нового клиента
	var pass string = generate_random_string(16)
	creds.Clients = append(creds.Clients, Client{Username: username, Password: pass})

	// Атомарно записать в файл
	tempFile := s.path + ".tmp"
	f, err := os.Create(tempFile)
	if err != nil {
		return "", err
	}
	defer f.Close()

	if err := toml.NewEncoder(f).Encode(&creds); err != nil {
		os.Remove(tempFile)
		return "", errors.New("Не удалось перезаписать файл")
	}
	f.Close()

	if err := os.Rename(tempFile, s.path); err != nil {
		os.Remove(tempFile)
		return "", err
	}

	return pass, nil
}
