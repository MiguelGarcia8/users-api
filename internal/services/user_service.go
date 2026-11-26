package services

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"

	"users-api/internal/models"
	"users-api/internal/repositories"

	"gorm.io/gorm"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrEmailTaken   = errors.New("email already in use")
	ErrInvalidInput = errors.New("invalid input")
)

const maxNameLength = 100

// UserService contains the business rules for users.
type UserService interface {
	GetAll() ([]models.User, error)
	GetByID(id uint) (*models.User, error)
	Create(input models.UserInput) (*models.User, error)
	Update(id uint, input models.UserInput) (*models.User, error)
	Delete(id uint) error
}

type userService struct {
	repo repositories.UserRepository
}

// NewUserService creates a service that uses the given repository.
func NewUserService(repo repositories.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) GetAll() ([]models.User, error) {
	return s.repo.FindAll()
}

func (s *userService) GetByID(id uint) (*models.User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, translateError(err)
	}
	return user, nil
}

func (s *userService) Create(input models.UserInput) (*models.User, error) {
	clean, err := validate(input)
	if err != nil {
		return nil, err
	}

	user := &models.User{Name: clean.Name, Surname: clean.Surname, Email: clean.Email}
	if err := s.repo.Create(user); err != nil {
		return nil, translateError(err)
	}
	return user, nil
}

func (s *userService) Update(id uint, input models.UserInput) (*models.User, error) {
	clean, err := validate(input)
	if err != nil {
		return nil, err
	}

	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, translateError(err)
	}

	user.Name = clean.Name
	user.Surname = clean.Surname
	user.Email = clean.Email
	if err := s.repo.Update(user); err != nil {
		return nil, translateError(err)
	}
	return user, nil
}

func (s *userService) Delete(id uint) error {
	return translateError(s.repo.Delete(id))
}

// validate trims and checks the input, returning a cleaned copy.
func validate(input models.UserInput) (models.UserInput, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Surname = strings.TrimSpace(input.Surname)
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))

	if input.Name == "" || input.Surname == "" || input.Email == "" {
		return input, fmt.Errorf("%w: name, surname and email are required", ErrInvalidInput)
	}
	if utf8.RuneCountInString(input.Name) > maxNameLength ||
		utf8.RuneCountInString(input.Surname) > maxNameLength {
		return input, fmt.Errorf("%w: name and surname must have at most %d characters", ErrInvalidInput, maxNameLength)
	}

	address, err := mail.ParseAddress(input.Email)
	if err != nil || address.Address != input.Email {
		return input, fmt.Errorf("%w: email format is not valid", ErrInvalidInput)
	}
	return input, nil
}

// translateError converts database errors into business errors.
func translateError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ErrUserNotFound
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return ErrEmailTaken
	default:
		return err
	}
}
