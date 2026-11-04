package service

import (
	"context"
	"errors"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/repository"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/utils"
)

// checkStudentAccess lets staff open any student's information,
// but a student can only open their own.
func checkStudentAccess(ctx context.Context, students *repository.StudentRepository, callerID int, role string, studentID int) error {
	if role != models.RoleStudent {
		return nil
	}

	message := "you can only view your own information"

	ownerID, err := students.OwnerUserID(ctx, studentID)
	if err != nil {
		if errors.Is(err, utils.ErrNotFound) {
			return utils.Forbidden(message)
		}
		return err
	}
	if ownerID != callerID {
		return utils.Forbidden(message)
	}
	return nil
}
