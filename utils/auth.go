package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtKey []byte

func InitJWT(){
	jwtKey=[]byte(AppConfig.JWT.Secret)
}

func GenerateJWT() (string,error) {
	claims:=jwt.MapClaims{
		"exp":time.Now().Add(time.Hour).Unix(),
	}
	token:=jwt.NewWithClaims(jwt.SigningMethodHS256,claims)
	return token.SignedString(jwtKey)
}

func VerifyJWT(tokenString string) bool {
	token,err:=jwt.Parse(tokenString,func(t *jwt.Token)(interface{},error){
		return jwtKey,nil
	})
	return err==nil && token.Valid
}