package engine

import (
	"intern-flow/internal/models"
	"net/mail"
	"strings"
)

func isSmalLatinChar(ch byte) bool {
	return 'a' <= ch && ch <= 'z'
}

func isCapLatinChar(ch byte) bool {
	return 'A' <= ch && ch <= 'Z'
}

func isLatinChar(ch byte) bool {
	return isSmalLatinChar(ch) || isCapLatinChar(ch)
}

func isNumChar(ch byte) bool {
	return '0' <= ch && ch <= '9'
}

func validateCapitalizeUserName(name *string) error {
	s := []byte(*name)
	if len(s) == 0 {
		return models.ErrEmptyString
	}
	if len(s) > 64 {
		return models.ErrTooLongString
	}
	if !isLatinChar((s[0])) || !isLatinChar((s[len(s)-1])) {
		return models.ErrInvalidChar
	}
	for i := 0; i < len(s)-1; i++ {
		ch1, ch2 := s[i], s[i+1]
		if !((ch1 == '-' && isLatinChar(ch2)) ||
			(ch2 == '-' && isLatinChar(ch1)) || (isLatinChar(ch1) && isLatinChar(ch2))) {
			return models.ErrInvalidChar
		}
		if ch1 == '-' && ('a' <= ch2 && ch2 <= 'z') {
			s[i+1] = (ch2 - 'a' + 'A')
		} else if ch1 != '-' && ('A' <= ch2 && ch2 <= 'Z') {
			s[i+1] = (ch2 - 'A' + 'a')
		}
	}
	if 'a' <= s[0] && s[0] <= 'z' {
		s[0] = (s[0] - 'a' + 'A')
	}
	*name = string(s)
	return nil
}

func validateUserUsername(username *string) error {
	s := *username
	if len(s) == 0 {
		return models.ErrEmptyString
	}
	if len(s) > 64 {
		return models.ErrTooLongString
	}
	for i := 0; i < len(s); i++ {
		if ch := s[i]; !isLatinChar(ch) && !isNumChar(ch) && ch != '_' {
			return models.ErrInvalidChar
		}
	}
	return nil
}

func validateUserEmail(email *string) error {
	if _, err := mail.ParseAddress(*email); err != nil {
		return err
	}
	return nil
}

func validateUserPassword(password *string) error {
	s := *password
	if len(s) < 4 || 16 < len(s) {
		return models.ErrInvalidLengthString
	}
	hasCapLatinChars, hasSmalLatinChars, hasNumChars := false, false, false
	for i := 0; i < len(s); i++ {
		if ch := s[i]; isSmalLatinChar(ch) {
			hasSmalLatinChars = true
		} else if isCapLatinChar(ch) {
			hasCapLatinChars = true
		} else if isNumChar(ch) {
			hasNumChars = true
		} else {
			return models.ErrInvalidChar
		}
	}
	if hasCapLatinChars && hasSmalLatinChars && hasNumChars {
		return nil
	}
	return models.ErrMissingNecessaryChars
}

func ValidateUserFields(user *models.User, password string) error {
	user.Name = strings.TrimSpace(user.Name)
	user.Surname = strings.TrimSpace(user.Surname)
	user.Username = strings.TrimSpace(user.Username)
	user.Email = strings.TrimSpace(strings.ToLower(user.Email))

	if err := validateCapitalizeUserName(&user.Name); err != nil {
		return models.ErrInvalidName.Wrap(err)
	}
	if err := validateCapitalizeUserName(&user.Surname); err != nil {
		return models.ErrInvalidName.Wrap(err)
	}
	if err := validateUserUsername(&user.Username); err != nil {
		return models.ErrInvalidUsername.Wrap(err)
	}
	if err := validateUserEmail(&user.Email); err != nil {
		return models.ErrInvalidEmail.Wrap(err)
	}
	if err := validateUserPassword(&password); err != nil {
		return models.ErrInvalidPassword.Wrap(err)
	}

	return nil
}

func ValidateUserFieldsWithoutPassword(user *models.User) error {
	user.Name = strings.TrimSpace(user.Name)
	user.Surname = strings.TrimSpace(user.Surname)
	user.Username = strings.TrimSpace(user.Username)
	user.Email = strings.TrimSpace(strings.ToLower(user.Email))

	if err := validateCapitalizeUserName(&user.Name); err != nil {
		return models.ErrInvalidName.Wrap(err)
	}
	if err := validateCapitalizeUserName(&user.Surname); err != nil {
		return models.ErrInvalidName.Wrap(err)
	}
	if err := validateUserUsername(&user.Username); err != nil {
		return models.ErrInvalidUsername.Wrap(err)
	}
	if err := validateUserEmail(&user.Email); err != nil {
		return models.ErrInvalidEmail.Wrap(err)
	}

	return nil
}

func ValidateUserPassword(password string) error {

	if err := validateUserPassword(&password); err != nil {
		return models.ErrInvalidPassword.Wrap(err)
	}

	return nil
}
