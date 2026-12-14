// FORK-OWNED(DS-006): regression tests ensuring FolderService rejects external URI and traversal paths.
package service

import (
	"context"
	"testing"

	"github.com/haierkeys/fast-note-sync-service/internal/domain"
	domainmocks "github.com/haierkeys/fast-note-sync-service/internal/domain/mocks"
	"github.com/haierkeys/fast-note-sync-service/internal/dto"
	"github.com/haierkeys/fast-note-sync-service/pkg/code"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

func TestFolderService_RejectsExternalAndUnsafePaths(t *testing.T) {
	ctx := context.Background()
	uid := int64(1)
	vaultID := int64(7)
	vaultName := "HermesDoc"

	vaultRepo := new(domainmocks.MockVaultRepository)
	vaultRepo.On("GetByName", mock.Anything, vaultName, uid).Return(&domain.Vault{ID: vaultID, Name: vaultName}, nil)

	svc := &folderService{
		vaultService: NewVaultService(vaultRepo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, zap.NewNop()),
	}

	for _, bad := range []string{
		"file:C:/Users/27301/AppData/Local/Temp",
		"file:E:/毕设",
		"obsidian://open?vault=HermesDoc",
		"../escape",
	} {
		_, err := svc.UpdateOrCreate(ctx, uid, &dto.FolderCreateRequest{
			Vault: vaultName,
			Path:  bad,
		})
		assert.ErrorIs(t, err, code.ErrorInvalidPath, "UpdateOrCreate should reject %q", bad)

		_, _, err = svc.Rename(ctx, uid, &dto.FolderRenameRequest{
			Vault:   vaultName,
			Path:    bad,
			OldPath: "safe",
		})
		assert.ErrorIs(t, err, code.ErrorInvalidPath, "Rename new path should reject %q", bad)

		_, _, err = svc.Rename(ctx, uid, &dto.FolderRenameRequest{
			Vault:   vaultName,
			Path:    "safe",
			OldPath: bad,
		})
		assert.ErrorIs(t, err, code.ErrorInvalidPath, "Rename old path should reject %q", bad)
	}
}
