package test

import (
	"bytes"
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/Fsyahputra/exce-validator/src/use_case"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
	"github.com/xuri/excelize/v2"
)

func TestCreateTemplateUsecase(t *testing.T) {
	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatalf("dotenv %s", err.Error())
	}
	redisPort, err := strconv.Atoi(os.Getenv("REDIS_PORT"))
	if err != nil {
		t.Fatal("redisPort")
	}

	rc, err := usecase.NewRedisCacheService(os.Getenv("REDIS_HOST"), redisPort)
	if err != nil {
		t.Fatal("rc")
	}

	useCase := usecase.CreateExcelTemplateUseCase{
		Rc:        *rc,
		ExcelPath: "./template.xlsx",
	}

	listCabang := []string{"TEST_CABANG_1", "TEST_CABANG_2"}
	key := "testKey"
	if err := useCase.ExeCute(listCabang, key); err != nil {
		t.Fatal()
	}

	buf, err := rc.GetItem(key)
	if err != nil {
		t.Fatal()
	}

	f, err := excelize.OpenReader(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal()
	}
	defer f.Close()
	sheetName := f.GetSheetName(0)
	cols := "Q"
	startingRow := 4
	for idx, val := range listCabang {
		valPos := startingRow + idx
		pos := fmt.Sprintf("%s%d", cols, valPos)
		cab, err := f.GetCellValue(sheetName, pos)
		if err != nil {
			t.Fatal()
		}
		assert.Equal(t, val, cab)
	}
	rc.RedisClient.Del(rc.Ctx, key)
}

func convertToMap(arr []string) map[string]struct{} {
	mapped := make(map[string]struct{})
	for _, val := range arr {
		if _, exist := mapped[val]; !exist {
			mapped[val] = struct{}{}
		}
	}
	return mapped
}

func TestExtractInfoUseCase(t *testing.T) {
	if err := godotenv.Load("../../.env"); err != nil {
		t.Fatalf("dotenv %s", err.Error())
	}
	redisPort, err := strconv.Atoi(os.Getenv("REDIS_PORT"))
	if err != nil {
		t.Fatal("redisPort")
	}

	buf, err := os.ReadFile("./dummy_data_10000.xlsx")
	if err != nil {
		t.Fatal(err.Error())
	}

	var buffer bytes.Buffer
	buffer.Write(buf)

	rc, err := usecase.NewRedisCacheService(os.Getenv("REDIS_HOST"), redisPort)
	key := "test2key"
	if err := rc.SetItem(key, buffer); err != nil {
		t.Fatal(err.Error())
	}
	if err != nil {
		t.Fatal("rc")
	}

	useCase := usecase.ExtractExcelInfoUseCase{
		Rc: *rc,
	}

	xclInfo, err := useCase.ExeCute(key)
	if err != nil {
		t.Fatal(err.Error())
	}

	columns := []string{
		"nopol",
		"nosin",
		"noka",
		"nokontrak",
		"tipe",
		"warna",
		"tahun",
		"cabang",
		"ovd",
		"nasabah",
		"sipok",
		"product",
		"keterangan",
	}
	cabangOptions := []string{
		"Jakarta Pusat",
		"Jakarta Selatan",
		"Bandung",
		"Surabaya",
		"Medan",
		"Makassar",
		"Semarang",
	}

	cabangMap := convertToMap(cabangOptions)
	columnMap := convertToMap(columns)
	gettedColumnMap := convertToMap(xclInfo.CollumNames)
	gettedCabangMap := convertToMap(xclInfo.CabangList)

	for key := range gettedColumnMap {
		if _, exist := columnMap[key]; !exist {
			t.Fatalf("column %s should not exist", key)
		}
	}

	for key := range gettedCabangMap {
		if _, exist := cabangMap[key]; !exist {
			t.Fatalf("cabang %s should not exist", key)
		}
	}

	rc.RedisClient.Del(rc.Ctx, key)
}
