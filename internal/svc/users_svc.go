package svc

import (
	"errors"

	"github.com/fatawaimamalmuftin/koda-b8-backend/internal/model"
	"github.com/fatawaimamalmuftin/koda-b8-backend/internal/repo"
)

type UserService struct {
	repo *repo.UserRepo
}

func NewUserService(repo repo.UserRepo) *UserService {
	return &UserService{
		repo: &repo,
	}
}

func (s *UserService) Create(data *model.CreateUserRequest) (*model.User, error) {
	if data.Email == "" {
		return nil, errors.New("Email wajib diisi . . .")
	}

	if data.Pass == "" {
		return nil, errors.New("Password wajib diisi . . .")
	}

	if len(data.Pass) < 6 {
		return nil, errors.New("Password mininal 6 karakter . . .")
	}

	return s.repo.Create(data)
}

func (s *UserService) Login(email, pass string) (*model.User, error) {
	user, err := s.repo.FindByEmail(email)
	if err != nil {
		return nil, err
	}

	if user.Pass != pass {
		return nil, errors.New("password salah . . .")
	}
	return user, nil
}

func (s *UserService) FindAll() ([]model.User, error) {
	return s.repo.FindAll()
}

func (s *UserService) FindByID(id int) (*model.User, error) {
	return s.repo.FindByID(id)
}

func (s *UserService) Update(id int, data *model.CreateUserRequest) (*model.User, error) {
	//validasi input manual
	if data.Email == "" {
		return nil, errors.New("email wajib diisi . . .")
	}

	if data.Pass == "" {
		return nil, errors.New("password wajib diisi . . .")
	}

	if len(data.Pass) < 4 {
		return nil, errors.New("password minimal 4 char . . .")
	}
	return s.repo.Update(id, data)
}

func (s *UserService) Delete(id int) error {
	return s.repo.Delete(id)
}

func (s *UserService) UpdateProfile(id int, profile *string) error {
	return s.repo.UpdateProfile(id, profile)
}
