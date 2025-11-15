package usecase

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type ExtractHandler struct {
	UseCase ExtractExcelInfoUseCase
}

type ExtractPayload struct {
	Key string `json:"key"`
}

type ExtractResponse struct {
	Message string    `json:"message"`
	Status  string    `json:"status"`
	Data    ExcelInfo `json:"data"`
}

func (h *ExtractHandler) ExtractInfo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
	var p ExtractPayload
	w.Header().Set("Content-Type", "application/json")
	err := json.NewDecoder(r.Body).Decode(&p)
	if err != nil {
		resp := ExtractResponse{
			Message: fmt.Sprintf("Gagal mendapatkan info %s", err.Error()),
			Status:  "fail",
			Data:    ExcelInfo{},
		}
		w.WriteHeader(500)
		json.NewEncoder(w).Encode(resp)
		return
	}
	info, err := h.UseCase.ExeCute(p.Key)
	if err != nil {
		resp := ExtractResponse{
			Message: fmt.Sprintf("Gagal mendapatkan info %s", err.Error()),
			Status:  "fail",
			Data:    ExcelInfo{},
		}
		w.WriteHeader(500)
		json.NewEncoder(w).Encode(resp)
		return
	}
	resp := ExtractResponse{
		Message: "Berhasil Mendapatkan info",
		Status:  "success",
		Data: ExcelInfo{
			CollumNames: info.CollumNames,
			CabangList:  info.CabangList,
		},
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)

}

type CreateTemplateHandler struct {
	UseCase CreateExcelTemplateUseCase
}

type CreateTemplatePayload struct {
	Key        string   `json:"key"`
	ListCabang []string `json:"listCabang"`
}

type CreateTemplateResp struct {
	Message string `json:"message"`
	Status  string `json:"status"`
}

func (h *CreateTemplateHandler) CreateTemplate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
	w.Header().Set("Content-Type", "application/json")
	var p CreateTemplatePayload
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		resp := CreateTemplateResp{
			Message: fmt.Sprintf("gagal membuat template %s", err.Error()),
			Status:  "fail",
		}
		json.NewEncoder(w).Encode(resp)
		return
	}

	if err := h.UseCase.ExeCute(p.ListCabang, p.Key); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		resp := CreateTemplateResp{
			Message: fmt.Sprintf("gagal membuat template %s", err.Error()),
			Status:  "fail",
		}
		json.NewEncoder(w).Encode(resp)
		return
	}

	w.WriteHeader(http.StatusOK)
	resp := CreateTemplateResp{
		Message: fmt.Sprintf("Berhasil Membuat template buffer disimpan dengan key %s", p.Key),
		Status:  "success",
	}
	json.NewEncoder(w).Encode(resp)
}
