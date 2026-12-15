package useCase

import (
	"library-back-service/src/models"
	"library-back-service/src/repository"
	_ "errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type UserUseCase struct {
	repository *repository.UserRepository
}

func NewUserUseCase(repo *repository.UserRepository) *UserUseCase {
	return &UserUseCase{
		repository: repo,
	}
}

func (uc *UserUseCase) CreateUser(user *models.Usuario) error {
	userExisting, err := uc.repository.GetUserByEmail(user.Email)

	if err == nil && userExisting != nil {
		fmt.Println("User already exists")
		return fmt.Errorf("user with email %s already exists", user.Email)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(user.Senha),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return err
	}

	user.Senha = string(hashedPassword)

	return uc.repository.CreateUser(user)
}

func (uc *UserUseCase) UpdateUserByID(id string, user *models.Usuario) (*models.Usuario, error) {
	userExist, err := uc.repository.GetUserByID(id)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar usuário %s: %w", id, err)
	}
	if userExist == nil {
		return nil, fmt.Errorf("usuário %s não existe na base", id)
	}

	// Update parcial: só sobrescreve o que veio preenchido
	if user.Nome != "" {
		userExist.Nome = user.Nome
	}

	if user.Username != "" {
		userExist.Username = user.Username
	}

	if user.Email != "" && user.Email != userExist.Email {
		other, err := uc.repository.GetUserByEmail(user.Email)
		if err == nil && other != nil && other.ID != userExist.ID {
			return nil, fmt.Errorf("email %s já está em uso", user.Email)
		}
		userExist.Email = user.Email
	}

	userExist.UpdatedAt = time.Now()

	if err := uc.repository.UpdateUser(userExist); err != nil {
		return nil, err
	}

	return userExist, nil
}

func (uc *UserUseCase) UpdateUserPassword(id string, user *models.Usuario) error {
	userExist, err := uc.repository.GetUserByID(id)

	if err != nil {
		return fmt.Errorf("Erro ao cadastrar %w", err)
	}

	if userExist == nil {
		return fmt.Errorf("Usuário não encontrado %s: %w", id, err)
	}

	// Update parcial: só sobrescreve o que veio preenchido
	if user.Nome != "" {
		userExist.Nome = user.Nome
	}

	if user.Username != "" {
		userExist.Username = user.Username
	}

	if user.Email != "" && user.Email != userExist.Email {
		other, err := uc.repository.GetUserByEmail(user.Email)
		if err == nil && other != nil && other.ID != userExist.ID {
			return fmt.Errorf("email %s já está em uso", user.Email)
		}
		userExist.Email = user.Email
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(user.Senha),
		bcrypt.DefaultCost,
	)

	userExist.UpdatedAt = time.Now()

	if err != nil {
		return err
	}

	user.Senha = string(hashedPassword)

	if err := uc.repository.UpdateUser(userExist); err != nil {
		return err
	}

	return nil
}

func (uc *UserUseCase) GetAllUsers() ([]models.Usuario, error) {
	return uc.repository.GetAllUsers()
}

func (uc *UserUseCase) GetUserByID(id string) (*models.Usuario, error) {
	return uc.repository.GetUserByID(id)
}

func (uc *UserUseCase) DeleteUserByID(id string) error {
	return uc.repository.DeleteUserByID(id)
}
