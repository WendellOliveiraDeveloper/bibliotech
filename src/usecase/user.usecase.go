package usecase

import (
	"513-back-service/src/models"
	"513-back-service/src/repository"
	"fmt"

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

func (uc *UserUseCase) GetAllUsers() ([]models.Usuario, error) {
	return uc.repository.GetAllUsers()
}

func (uc *UserUseCase) GetUserByID(id string) (*models.Usuario, error) {
	return uc.repository.GetUserByID(id)
}
