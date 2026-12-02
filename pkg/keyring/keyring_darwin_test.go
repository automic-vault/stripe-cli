//go:build darwin && cgo

package keyring

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVaultKey(t *testing.T) {
	require.Equal(t, "STRIPE_CLI_64656661756C742E746573745F6D6F64655F6170695F6B6579", vaultKey("default.test_mode_api_key"))
	require.NotEqual(t, vaultKey("a-b"), vaultKey("a b"))
}

func TestCredentialRequestDetail(t *testing.T) {
	require.Equal(t, "stripe needs credential account.acct_123.test_mode_api_key", credentialRequestDetail("account.acct_123.test_mode_api_key"))
}

func TestApprovalServiceRequirement(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "approval-requirement")
	if output, err := exec.Command("cc", "-fblocks", "-I.", "testdata/approval_requirement.c", "-o", binary).CombinedOutput(); err != nil {
		t.Fatalf("build requirement test: %v: %s", err, output)
	}
	if err := exec.Command(binary).Run(); err != nil {
		t.Fatal(err)
	}
}

func TestApprovalEventNotice(t *testing.T) {
	require.Equal(t, humanApprovalRequiredNotice, approvalEventNotice(humanApprovalRequiredEvent))
	require.Empty(t, approvalEventNotice("other-event"))
}

func TestApprovalDecisionNotice(t *testing.T) {
	require.Equal(t, "automic vault: approved\n", approvalDecisionNotice("approved"))
	require.Equal(t, "automic vault: denied\n", approvalDecisionNotice("denied"))
	require.Empty(t, approvalDecisionNotice("other-decision"))
}

func TestApprovalServiceUnavailableMessage(t *testing.T) {
	require.Equal(t,
		"Automic Vault approval service is blocked by this process's sandbox; retry with elevated permissions",
		approvalServiceUnavailableMessage(true))
	require.Equal(t,
		"Automic Vault approval service is not running; open the menu bar app",
		approvalServiceUnavailableMessage(false))
}

func TestVaultMutationsIncludeWorkingDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	cwd, err := os.Getwd()
	require.NoError(t, err)
	for _, op := range []string{"stripe-save", "stripe-delete"} {
		t.Run(op, func(t *testing.T) {
			reachedBroker := errors.New("request inspected")
			called := false
			store := &vaultStore{sendRequest: func(message xpcObject) (xpcObject, error) {
				called = true
				require.Equal(t, op, requestString(message, "op"))
				require.Equal(t, vaultKey("uat"), requestString(message, "key"))
				require.Equal(t, cwd, requestString(message, "cwd"), "secret mutation is missing its working directory")
				return nil, reachedBroker
			}}
			if op == "stripe-save" {
				err = store.Set("uat", []byte("test-credential"), "")
			} else {
				err = store.Remove("uat")
			}
			require.ErrorIs(t, err, reachedBroker)
			require.True(t, called)
		})
	}
}
