package crypto_test

import (
	"intern-flow/internal/crypto"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

// Тестирование генерации токенов безопасности
func TestGenerateSecureToken(t *testing.T) {
	t.Run("Default length restriction", func(t *testing.T) {
		token, err := crypto.GenerateSecureToken(10)
		if err != nil {
			t.Fatalf("Failed generating secure token: %v", err)
		}
		// Так как мы передали 10, функция должна принудительно использовать SecureTokenLength (32).
		// В шестнадцатеричном формате (hex) длина строки совпадает с переданным количеством символов.
		if len(token) != crypto.MinSecureTokenLength {
			t.Errorf("Ожидали длину токена %d, получили %d", crypto.MinSecureTokenLength, len(token))
		}
	})

	t.Run("Custom valid length", func(t *testing.T) {
		requestedLength := 64
		token, err := crypto.GenerateSecureToken(requestedLength)
		if err != nil {
			t.Fatalf("Не ожидали ошибку при генерации токена: %v", err)
		}
		if len(token) != requestedLength {
			t.Errorf("Ожидали длину токена %d, получили %d", requestedLength, len(token))
		}
	})
}

// Тестирование генерации уникальных ID
func TestGenerateUniqueID(t *testing.T) {
	// Генерируем два ID подряд, чтобы проверить их уникальность
	id1, err := crypto.GenerateUniqueID()
	if err != nil {
		t.Fatalf("Ошибка при генерации ID 1: %v", err)
	}

	id2, err := crypto.GenerateUniqueID()
	if err != nil {
		t.Fatalf("Ошибка при генерации ID 2: %v", err)
	}

	if id1 == id2 {
		t.Errorf("Сгенерированные ID не уникальны! Оба равны %d", id1)
	}

	if id1 <= 0 || id2 <= 0 {
		t.Errorf("ID должны быть строго положительными числами. Получили: %d, %d", id1, id2)
	}
}

// Тестирование хеширования и проверки паролей через bcrypt
func TestPasswordHashing(t *testing.T) {
	password := "Secret123"

	hash, err := crypto.HashPassword(password, bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("Ошибка при хешировании пароля: %v", err)
	}

	if hash == password {
		t.Error("Хеш не должен совпадать с исходным паролем!")
	}

	// Проверяем корректный пароль
	if !crypto.CheckPasswordHash(password, hash) {
		t.Error("Валидация корректного пароля провалилась")
	}

	// Проверяем некорректный пароль
	if crypto.CheckPasswordHash("WrongPassword123", hash) {
		t.Error("Система одобрила неверный пароль!")
	}
}

// Табличный тест для проверки валидации Имени/Фамилии
func TestValidateNameOrSurname(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"Valid simple name", "Ilya", true},
		{"Valid double name", "Anka-Mariya", true},
		{"Invalid empty string", "", false},
		{"Invalid with spaces", "Ilya Ant", false},
		{"Invalid with digits", "Ilya123", false},
		{"Invalid Cyrillic", "Илья", false}, // По ТЗ строго латиница
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := crypto.ValidateNameOrSurname(tt.input); got != tt.want {
				t.Errorf("ValidateNameOrSurname(%q) = %v; ожидали %v", tt.input, got, tt.want)
			}
		})
	}
}

// Табличный тест для проверки валидации Username
func TestValidateUsername(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"Valid simple username", "ilya_99", true},
		{"Valid uppercase", "ADMIN", true},
		{"Invalid empty", "", false},
		{"Invalid with space", "ilya 99", false},
		{"Invalid with hyphen", "ilya-99", false}, // Разрешен только «_», дефис запрещен
		{"Invalid special characters", "user!", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := crypto.ValidateUsername(tt.input); got != tt.want {
				t.Errorf("ValidateUsername(%q) = %v; ожидали %v", tt.input, got, tt.want)
			}
		})
	}
}

// Табличный тест для проверки валидации Email
func TestValidateEmail(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"Valid corporate email", "ioantyshev@edu.hse.ru", true},
		{"Valid standard email", "test@gmail.com", true},
		{"Invalid empty", "", false},
		{"Invalid missing @", "gmail.com", false},
		{"Invalid missing domain", "test@", false},
		{"Invalid double @", "test@@gmail.com", false},
		{"Invalid spaces", "test @gmail.com", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := crypto.ValidateEmail(tt.input); got != tt.want {
				t.Errorf("ValidateEmail(%q) = %v; ожидали %v", tt.input, got, tt.want)
			}
		})
	}
}

// Табличный тест для проверки валидации пароля по жестким правилам ТЗ
func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"Valid password 1", "Ab12", true},               // Минимальная граница (4 символа, есть все группы)
		{"Valid password 2", "Password12345678", true},   // Максимальная граница (16 символов, есть все группы)
		{"Invalid too short", "Ab1", false},              // 3 символа
		{"Invalid too long", "Ab123456789012345", false}, // 17 символов
		{"Invalid no digits", "Password", false},
		{"Invalid no uppercase", "password123", false},
		{"Invalid no lowercase", "PASSWORD123", false},
		{"Invalid forbidden symbols", "Pass123!", false}, // Восклицательный знак запрещен по ТЗ
		{"Invalid spaces", "Pass 123", false},
		{"Invalid Cyrillic", "Пароль1", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := crypto.ValidatePassword(tt.input); got != tt.want {
				t.Errorf("ValidatePassword(%q) = %v; ожидали %v", tt.input, got, tt.want)
			}
		})
	}
}
