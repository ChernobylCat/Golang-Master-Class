package services

import (
	"fira.itohgero.com/app/auth/request"
	"fira.itohgero.com/constant"
	"fira.itohgero.com/database"
	"fira.itohgero.com/entities"
	"fira.itohgero.com/usecase"
	"fira.itohgero.com/utils"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func ValidateUniqueEmailAndPhone(email string, phone string) (bool, error) {
	var existingUser entities.User
	err := database.DB.Where("email = ? OR phone = ?", email, phone).First(&existingUser).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return false, err
	}

	if existingUser.ID != 0 {
		return false, nil
	}

	return true, nil
}

func CreateNewUser(c *gin.Context, req request.RegisterRequest) (string, error, string) {
	password, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	user := entities.User{
		Name:     req.Name,
		Email:    req.Email,
		Phone:    req.Phone,
		Password: password,
		Role:     "member",
		Uniq:     usecase.AlphaNumGenerate(),
	}

	status, errCheck := ValidateUniqueEmailAndPhone(req.Email, req.Phone)
	if errCheck != nil {
		return errCheck.Error(), nil, "error"
	}

	if !status {
		return "", nil, "duplicate"
	}

	err := database.DB.Create(&user).Error
	if err != nil {
		return err.Error(), nil, constant.NotSave
	}

	tokenString := utils.CreateToken(c, user.ID, user.Email, user.Role, user.Uniq)

	return tokenString, nil, constant.Save

}

func Authenticated(c *gin.Context, req request.LoginRequest) (string, error, string) {
	/* check user in database */
	var user entities.User
	err := database.DB.Where("email = ? OR phone = ?", req.EmailPhone, req.EmailPhone).First(&user)

	/* if data not found */
	if user.ID == 0 {
		return "", err.Error, constant.NotFound + " (email or phone incorrect)"
	}

	/* check is valid password */
	if err := bcrypt.CompareHashAndPassword(user.Password, []byte(req.Password)); err != nil {
		return "", err, "Password incorrect"
	}

	tokenString := utils.CreateToken(c, user.ID, user.Email, user.Role, user.Uniq)
	return tokenString, nil, "success"
}
