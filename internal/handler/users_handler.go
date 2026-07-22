package handler

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/fatawaimamalmuftin/koda-b8-backend/internal/lib"
	"github.com/fatawaimamalmuftin/koda-b8-backend/internal/model"
	"github.com/fatawaimamalmuftin/koda-b8-backend/internal/svc"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	svc *svc.UserService
}

func NewUserHandler(svc *svc.UserService) *UserHandler {
	return &UserHandler{
		svc: svc,
	}
}

func (h *UserHandler) Create(ctx *gin.Context) {

	email := ctx.PostForm("email")
	pass := ctx.PostForm("pass")

	newUser, err := h.svc.Create(&model.CreateUserRequest{
		Email: email,
		Pass:  pass,
	})

	if err != nil {
		ctx.JSON(http.StatusBadRequest, lib.Response{
			Succsess: false,
			Massage:  err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, lib.Response{
		Succsess: true,
		Massage:  fmt.Sprintf("User %s Created", newUser.Email),
		Results:  newUser,
	})
}

func (h *UserHandler) Login(ctx *gin.Context) {
	email := ctx.PostForm("email")
	pass := ctx.PostForm("pass")

	user, err := h.svc.Login(email, pass)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, lib.Response{
			Succsess: false,
			Massage:  err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, lib.Response{
		Succsess: true,
		Massage:  "Login berhasil . . .",
		Results:  user,
	})
}

func (h *UserHandler) FindAll(ctx *gin.Context) {

	users, err := h.svc.FindAll()

	if err != nil {
		ctx.JSON(http.StatusBadRequest, lib.Response{
			Succsess: false,
			Massage:  err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, lib.Response{
		Succsess: true,
		Massage:  "Berhasil ambil isi tabel . . .",
		Results:  users,
	})
}

func (h *UserHandler) FindByID(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, lib.Response{
			Succsess: false,
			Massage:  "id harus berupa angka . . .",
		})
		return
	}

	user, err := h.svc.FindByID(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, lib.Response{
			Succsess: false,
			Massage:  err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, lib.Response{
		Succsess: true,
		Massage:  "Sukses Get By id",
		Results:  user,
	})
}

func (h *UserHandler) Update(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))

	if err != nil {
		ctx.JSON(http.StatusBadRequest, lib.Response{
			Succsess: false,
			Massage:  "id harus berupa angka . . .",
		})
		return
	}

	email := ctx.PostForm("email")
	pass := ctx.PostForm("pass")

	user, err := h.svc.Update(id, &model.CreateUserRequest{
		Email: email,
		Pass:  pass,
	})

	if err != nil {
		ctx.JSON(http.StatusBadRequest, lib.Response{
			Succsess: false,
			Massage:  err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, lib.Response{
		Succsess: true,
		Massage:  "user telah di update . . .",
		Results:  user,
	})
}

func (h *UserHandler) Delete(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, lib.Response{
			Succsess: false,
			Massage:  "id harus berupa angka . . .",
		})
		return
	}

	err = h.svc.Delete(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, lib.Response{
			Succsess: false,
			Massage:  err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, lib.Response{
		Succsess: true,
		Massage:  "user telah di hapus",
	})
}

func (h *UserHandler) UploadProfile(ctx *gin.Context) {

	id, _ := strconv.Atoi(ctx.Param("id"))
	file, err := ctx.FormFile("picture")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, lib.Response{
			Succsess: false,
			Massage:  "id harus berupa angka",
		})
		return
	}

	fileName := fmt.Sprintf("id_user-picture-%d%s", id, filepath.Ext(file.Filename))

	path := filepath.Join("uploads", fileName)

	err = ctx.SaveUploadedFile(file, path)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, lib.Response{
			Succsess: false,
			Massage:  err.Error(),
		})
		return
	}

	err = h.svc.UpdateProfile(id, &path)
	if err != nil {
		os.Remove(path)

		ctx.JSON(http.StatusBadRequest, lib.Response{
			Succsess: false,
			Massage:  err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, lib.Response{
		Succsess: true,
		Massage:  "Profile berhasil di upload . . .",
	})
}
