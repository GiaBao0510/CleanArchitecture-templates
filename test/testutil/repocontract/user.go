package repocontract

import (
	"testing"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/user"
)

func RunUserRepository(t *testing.T, newRepo func(t *testing.T) user.Repository){
	 t.Run("Create giữ nguyên ID của entity", func(t *testing.T) { /* C4 */ })
    t.Run("List không trả phần tử nil", func(t *testing.T) { /* C3 */ })
    t.Run("Email trùng trả ErrAlreadyExists", func(t *testing.T) { /* C1 */ })
}