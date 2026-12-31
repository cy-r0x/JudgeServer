package problem

import (
	"log/slog"
	"net/http"

	"github.com/judgenot0/judge-backend/middlewares"
	"github.com/judgenot0/judge-backend/models"
	"github.com/judgenot0/judge-backend/utils"
)

// canEditProblem reports whether the signed-in user may change the problem:
// admins may change every problem, setters only their own. If not, it has
// already sent the error response.
func (h *Handler) canEditProblem(w http.ResponseWriter, r *http.Request, problemId string) bool {
	payload, ok := r.Context().Value("user").(*middlewares.Payload)
	if !ok {
		utils.SendResponse(w, http.StatusUnauthorized, "User information not found", nil)
		return false
	}

	var authors []string
	err := h.db.Model(&models.Problem{}).Where("id = ?", problemId).Pluck("author", &authors).Error
	if err != nil {
		slog.Error("Error checking problem author", "error", err)
		utils.SendResponse(w, http.StatusInternalServerError, "Failed to verify problem author", nil)
		return false
	}

	if len(authors) == 0 {
		utils.SendResponse(w, http.StatusNotFound, "Problem not found", nil)
		return false
	}

	if payload.Role != "admin" && authors[0] != payload.Sub {
		utils.SendResponse(w, http.StatusForbidden, "You can only change testcases of problems you've created", nil)
		return false
	}

	return true
}

// canEditTestcase is canEditProblem for the problem that the testcase belongs to.
func (h *Handler) canEditTestcase(w http.ResponseWriter, r *http.Request, testcaseId string) bool {
	var problemIds []string
	err := h.db.Model(&models.Testcase{}).Where("id = ?", testcaseId).Pluck("problem_id", &problemIds).Error
	if err != nil {
		slog.Error("Error fetching testcase", "error", err)
		utils.SendResponse(w, http.StatusInternalServerError, "Failed to fetch testcase", nil)
		return false
	}

	if len(problemIds) == 0 {
		utils.SendResponse(w, http.StatusNotFound, "Testcase not found", nil)
		return false
	}

	return h.canEditProblem(w, r, problemIds[0])
}
