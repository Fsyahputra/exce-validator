package main

import (
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/Fsyahputra/exce-validator/src/use_case"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	redisPort, err := strconv.Atoi(os.Getenv("REDIS_PORT"))
	if err != nil {
		panic("gagal mendapatkan port redis")
	}
	rc, err := usecase.NewRedisCacheService(os.Getenv("REDIS_HOST"), redisPort)
	if err != nil {
		panic("gagal menginisialisasi service cache")
	}
	extract := usecase.ExtractExcelInfoUseCase{
		Rc: *rc,
	}
	create := usecase.CreateExcelTemplateUseCase{
		Rc:        *rc,
		ExcelPath: "invalid",
	}
	ehandler := usecase.ExtractHandler{UseCase: extract}
	chandler := usecase.CreateTemplateHandler{UseCase: create}
	http.HandleFunc("/extract", ehandler.ExtractInfo)
	http.HandleFunc("/create", chandler.CreateTemplate)
	fmt.Printf("server berjalan %s:%s", os.Getenv("HOST"), os.Getenv("PORT"))
	http.ListenAndServe(fmt.Sprintf(":%s", os.Getenv("PORT")), nil)
}
