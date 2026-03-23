package student

import (
	"encoding/json"
	"log/slog"
	"net/http"

	dataSerialise "github.com/pal-aditya/studentdemo/internal/types"
	"github.com/pal-aditya/studentdemo/utils/response"
)

func Getrequest() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var student dataSerialise.Student

		err := json.NewDecoder(r.Body).Decode(&student)
		if err != nil {
			slog.Error("Invalid JSON", slog.String("error", err.Error()))

			if err := response.WriteJson(w, http.StatusBadRequest, map[string]string{
				"error": "Invalid request body",
			}); err != nil {
				slog.Error("failed to write response", slog.String("error", err.Error()))
			}
			return
		}

		// ✅ success response ONLY if decode succeeds
		if err := response.WriteJson(w, http.StatusAccepted, map[string]interface{}{
			"message": "Data Created Successfully",
			"data":    student,
		}); err != nil {
			slog.Error("failed to write response", slog.String("error", err.Error()))
		}
	}
}
