package engine_test

import (
	"errors"
	"strings"
	"testing"

	"intern-flow/internal/engine"
	"intern-flow/internal/models"
)

func TestValidateUserFields(t *testing.T) {
	tests := []struct {
		name          string
		user          models.User
		password      string
		wantErr       bool
		expectedError error
	}{
		// SUCCESS
		{
			name: "Success: Valid intern user data",
			user: models.User{
				Name:    "Ivan",
				Surname: "Ivanov",
				Username: "ivan_ivanov123",
				Email:    "ivan@hse.ru",
			},
			password: "SecurePassword1",
			wantErr:  false,
		},
		{
			name: "Success: Complex capitalization with hyphens",
			user: models.User{
				Name:    "jean-claud",
				Surname: "levis-strauss",
				Username: "jc_levis",
				Email:    "jean@yandex.ru",
			},
			password: "ValidPass123",
			wantErr:  false,
		},

		// NAME, SURNAME
		{
			name: "Fail: Name is empty",
			user: models.User{
				Name:    "   ",
				Surname: "Ivanov",
				Username: "valid_user",
				Email:    "test@test.com",
			},
			password: "Password123",
			wantErr:  true,
			expectedError: engine.EmptyString,
		},
		{
			name: "Fail: Name is too long",
			user: models.User{
				Name:    strings.Repeat("a", 65),
				Surname: "Ivanov",
				Username: "valid_user",
				Email:    "test@test.com",
			},
			password: "Password123",
			wantErr:  true,
			expectedError: engine.TooLongString,
		},
		{
			name: "Fail: Name starts with hyphen",
			user: models.User{
				Name:    "-ivan",
				Surname: "Ivanov",
				Username: "valid_user",
				Email:    "test@test.com",
			},
			password: "Password123",
			wantErr:  true,
			expectedError: engine.InvalidChar,
		},
		{
			name: "Fail: Name ends with hyphen",
			user: models.User{
				Name:    "Ivan-",
				Surname: "Ivanov",
				Username: "valid_user",
				Email:    "test@test.com",
			},
			password: "Password123",
			wantErr:  true,
			expectedError: engine.InvalidChar,
		},
		{
			name: "Fail: Name contains multiple hyphens consecutively",
			user: models.User{
				Name:    "Jean--Claud",
				Surname: "Ivanov",
				Username: "valid_user",
				Email:    "test@test.com",
			},
			password: "Password123",
			wantErr:  true,
			expectedError: engine.InvalidChar,
		},
		{
			name: "Fail: Name contains non-latin chars (digits)",
			user: models.User{
				Name:    "Ivan123",
				Surname: "Ivanov",
				Username: "valid_user",
				Email:    "test@test.com",
			},
			password: "Password123",
			wantErr:  true,
			expectedError: engine.InvalidChar,
		},

		// USERNAME
		{
			name: "Fail: Username is empty",
			user: models.User{
				Name:    "Ivan",
				Surname: "Ivanov",
				Username: "   ",
				Email:    "test@test.com",
			},
			password: "Password123",
			wantErr:  true,
			expectedError: engine.EmptyString,
		},
		{
			name: "Fail: Username is too long",
			user: models.User{
				Name:    "Ivan",
				Surname: "Ivanov",
				Username: strings.Repeat("u", 65),
				Email:    "test@test.com",
			},
			password: "Password123",
			wantErr:  true,
			expectedError: engine.TooLongString,
		},
		{
			name: "Fail: Username contains forbidden char (hyphen instead of underscore)",
			user: models.User{
				Name:    "Ivan",
				Surname: "Ivanov",
				Username: "user-name",
				Email:    "test@test.com",
			},
			password: "Password123",
			wantErr:  true,
			expectedError: engine.InvalidChar,
		},

		// EMAIL
		{
			name: "Fail: Email format invalid (missing @)",
			user: models.User{
				Name:    "Ivan",
				Surname: "Ivanov",
				Username: "valid_username",
				Email:    "ivan.hse.ru",
			},
			password: "Password123",
			wantErr:  true,
		},
		{
			name: "Fail: Email format invalid (empty domain)",
			user: models.User{
				Name:    "Ivan",
				Surname: "Ivanov",
				Username: "valid_username",
				Email:    "ivan@",
			},
			password: "Password123",
			wantErr:  true,
		},

		// PASSWORD
		{
			name: "Fail: Password too short",
			user: models.User{
				Name:    "Ivan",
				Surname: "Ivanov",
				Username: "valid_username",
				Email:    "ivan@hse.ru",
			},
			password: "P1a",
			wantErr:  true,
			expectedError: engine.InvalidLenghttString,
		},
		{
			name: "Fail: Password too long",
			user: models.User{
				Name:    "Ivan",
				Surname: "Ivanov",
				Username: "valid_username",
				Email:    "ivan@hse.ru",
			},
			password: "VeryLongPassword123456789",
			wantErr:  true,
			expectedError: engine.InvalidLenghttString,
		},
		{
			name: "Fail: Password misses numbers",
			user: models.User{
				Name:    "Ivan",
				Surname: "Ivanov",
				Username: "valid_username",
				Email:    "ivan@hse.ru",
			},
			password: "OnlyLettersPass",
			wantErr:  true,
			expectedError: engine.MissingNecessaryChars,
		},
		{
			name: "Fail: Password misses capital letters",
			user: models.User{
				Name:    "Ivan",
				Surname: "Ivanov",
				Username: "valid_username",
				Email:    "ivan@hse.ru",
			},
			password: "only_small_123",
			wantErr:  true,
			expectedError: engine.InvalidChar,
		},
		{
			name: "Fail: Password contains invalid chars",
			user: models.User{
				Name:    "Ivan",
				Surname: "Ivanov",
				Username: "valid_username",
				Email:    "ivan@hse.ru",
			},
			password: "PassWithDot.123",
			wantErr:  true,
			expectedError: engine.InvalidChar,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u := tt.user
			err := engine.ValidateUserFields(&u, tt.password)

			if (err != nil) != tt.wantErr {
				t.Errorf("validateUserFields() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.expectedError != nil {
				if !errors.Is(err, tt.expectedError) {
					t.Errorf("validateUserFields() error = %v, expected wrapped error = %v", err, tt.expectedError)
				}
			}

			if !tt.wantErr && tt.name == "Success: Complex capitalization with hyphens" {
				if u.Name != "Jean-Claud" {
					t.Errorf("Expected capitalized Name 'Jean-Claud', got '%s'", u.Name)
				}
				if u.Surname != "Levis-Strauss" {
					t.Errorf("Expected capitalized Surname 'Levis-Strauss', got '%s'", u.Surname)
				}
			}
		})
	}
}