package usecase

import (
	"fmt"
	"github.com/xuri/excelize/v2"
)

// 1. Extracting uniq cabang from file
// 2. Creating excel template

type ExtractExcelInfoUseCase struct {
	rc RedisCacheService
}

type CreateExcelTemplateUseCase struct {
	rc        RedisCacheService
	excelPath string
}

type ExcelInfo struct {
	CollumNames []string
	CabangList  []string
}

func (euc *ExtractExcelInfoUseCase) ExeCute(key string) (*ExcelInfo, error) {
	buf, err := euc.rc.GetItem(key)
	if err != nil {
		return nil, err
	}

	xclBuf, err := NewExcelBuffer(nil, &buf)
	if err != nil {
		return nil, err
	}
	defer xclBuf.Close()
	columnNames, err := xclBuf.GetCollumnName()
	if err != nil {
		return nil, err
	}
	cabangList, err := xclBuf.GetCabangList()
	if err != nil {
		return nil, err
	}
	uniqCabang := findUniqCabang(cabangList)
	return &ExcelInfo{
		CollumNames: columnNames,
		CabangList:  uniqCabang,
	}, nil
}

func (cuc *CreateExcelTemplateUseCase) ExeCute(listCabang []string, key string) error {
	f, err := excelize.OpenFile(cuc.excelPath)
	if err != nil {
		return err
	}
	defer f.Close()
	cols := "Q"
	startRow := 3
	sheetName := f.GetSheetName(0)
	textPos := fmt.Sprintf("%s%d", cols, startRow)
	if err := f.SetCellStr(sheetName, textPos, "HANYA MASUKAN CABANG YANG TERSEDIA DIBAWAH INI"); err != nil {
		return err
	}

	for idx, val := range listCabang {
		cabangRow := startRow + 1 + idx
		cabangPos := fmt.Sprintf("%s%d", cols, cabangRow)
		if err := f.SetCellStr(sheetName, cabangPos, val); err != nil {
			return err
		}
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		return err
	}
	if err := cuc.rc.SetItem(key, *buf); err != nil {
		return err
	}
	return nil
}
