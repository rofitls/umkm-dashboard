package controllers

import (
	"fmt"
	"go-fin-dashboard/config"
	"go-fin-dashboard/constant"
	"go-fin-dashboard/models"
	"go-fin-dashboard/utils"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"github.com/xuri/excelize/v2"
)

func UploadExcel(c *gin.Context) {
	// c.FormFile hanya mengembalikan 2 nilai: *multipart.FileHeader, error
	fileHeader, err := c.FormFile("file")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, constant.ErrorUploadFile, nil)
		return
	}

	// Validasi ekstensi
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	if ext != ".xlsx" && ext != ".xls" {
		utils.Error(c, http.StatusBadRequest, constant.ErrorInvalidFileType, nil)
		return
	}

	// Simpan file ke folder uploads
	if err := os.MkdirAll("uploads", os.ModePerm); err != nil {
		utils.Error(c, http.StatusInternalServerError, constant.ErrorCreateDir, nil)
		return
	}

	dstPath := filepath.Join("uploads", fileHeader.Filename)
	dst, err := os.Create(dstPath)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, constant.ErrorSaveFile, nil)
		return
	}
	defer dst.Close()

	// Buka file dari FileHeader
	src, err := fileHeader.Open()
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, constant.ErrorOpenFile, nil)
		return
	}
	defer src.Close()

	_, err = io.Copy(dst, src)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, constant.ErrorCopyFile, nil)
		return
	}

	summaries, details := readExcelShopee(dstPath)

	summary, err := ConvertSummaryFromRow(summaries, 1)
	if err != nil {
		utils.Error(c, 400, "Format data tidak valid: "+err.Error(), nil)
		return
	}

	if err := config.DB.Create(&summary).Error; err != nil {
		utils.Error(c, 500, "Gagal simpan summary", nil)
		return
	}

	response := map[string]interface{}{
		"summaries": summaries,
		"details":   details,
	}

	utils.Success(c, constant.SuccessUploadFile, response)
}

func readExcelShopee(path string) ([]string, [][]string) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		fmt.Println("Error baca excel:", err)
		return nil, nil
	}

	sheet := "Pesanan Siap Dikirim"

	// Cek apakah sheet ada
	sheets := f.GetSheetList()
	found := false
	for _, s := range sheets {
		if s == sheet {
			found = true
			break
		}
	}

	if !found {
		fmt.Println("Sheet", sheet, "tidak ditemukan")
		return nil, nil
	}

	rows, err := f.GetRows(sheet)
	if err != nil {
		fmt.Println("Gagal baca rows:", err)
		return nil, nil
	}

	var summaries []string
	var details [][]string

	for i := range rows {
		if i == 0 || i == 2 || i == 3 {
			continue
		} else if i == 1 {
			summaries = rows[i]
		} else {
			details = append(details, rows[i])
		}
	}

	return summaries, details

}

func ConvertSummaryFromRow(row []string, tenantID int64) (*models.ShopeeDataUploadSummary, error) {
	// pastikan minimal ada kolom
	if len(row) < 15 {
		return nil, fmt.Errorf("jumlah kolom summary tidak sesuai")
	}

	// // Parse tanggal
	// tanggal, err := time.Parse("02/01/2006", row[0]) // contoh format Shopee dd/mm/yyyy
	// if err != nil {
	// 	return nil, err
	// }

	return &models.ShopeeDataUploadSummary{
		TenantID:                 1,
		TotalPenjualan:           decimal.RequireFromString(CleanNumber(row[1])),
		TotalPesanan:             toInt(row[2]),
		PenjualanPerPesanan:      decimal.RequireFromString(CleanNumber(row[3])),
		ProdukKlik:               toInt(row[4]),
		TotalPengunjung:          toInt(row[5]),
		TingkatKonversiHarian:    decimal.RequireFromString(CleanNumber(row[6])),
		PesananDibatalkan:        toInt(row[7]),
		PenjualanDibatalkan:      toInt(row[8]),
		PesananDikembalikan:      toInt(row[9]),
		PenjualanDikembalikan:    toInt(row[10]),
		Pembeli:                  toInt(row[11]),
		TotalPembeliBaru:         toInt(row[12]),
		TotalPembeliSaatIni:      toInt(row[13]),
		TotalPotensiPembeli:      toInt(row[14]),
		TingkatPembelianBerulang: decimal.RequireFromString(CleanNumber(row[15])),
	}, nil
}

func toInt(s string) int {
	i, _ := strconv.Atoi(strings.ReplaceAll(s, ",", ""))
	return i
}

func CleanNumber(s string) string {
	s = strings.TrimSpace(s)

	if strings.Contains(s, "%") {
		s = strings.ReplaceAll(s, "%", "")
		s = strings.ReplaceAll(s, ",", ".")
		return s
	}

	// normal number
	s = strings.ReplaceAll(s, ".", "") // ribuan
	s = strings.ReplaceAll(s, ",", ".")
	return s
}
