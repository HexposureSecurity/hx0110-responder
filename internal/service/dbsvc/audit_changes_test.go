package dbsvc_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nt0xa/sonar/internal/service"
)

func TestAuditChanges(t *testing.T) {
	setup(t)
	in := service.AuditChangesInput{Limit: 2}
	_, err := svc.AuditChanges(t.Context(), in)
	require.Equal(t, service.Unauthorized(), err)
	_, err = svc.AuditChanges(service.WithCaller(t.Context(), service.Caller{UserID: 1}), in)
	require.ErrorContains(t, err, "audit access required")
	ctx := service.WithCaller(t.Context(), service.Caller{AuditReader: true})
	_, err = svc.AuditRecordsList(ctx, service.AuditRecordsListInput{})
	require.ErrorContains(t, err, "admin only")
	first, err := svc.AuditChanges(ctx, in)
	require.NoError(t, err)
	require.Len(t, first.Items, 2)
	require.EqualValues(t, 1, first.Items[0].ID)
	require.Empty(t, first.Items[0].UserName)
	require.Equal(t, service.AuditSourceTelegram, first.Items[1].Source)
	require.True(t, first.HasMore)
	require.EqualValues(t, 2, first.NextAfter)
	in.After = first.NextAfter
	admin := service.WithCaller(t.Context(), service.Caller{UserID: 3, IsAdmin: true})
	second, err := svc.AuditChanges(admin, in)
	require.NoError(t, err)
	require.Len(t, second.Items, 1)
	require.Equal(t, "user2", second.Items[0].UserName)
	require.EqualValues(t, 3, second.NextAfter)
	require.False(t, second.HasMore)
	in.After = second.NextAfter
	empty, err := svc.AuditChanges(ctx, in)
	require.NoError(t, err)
	require.Equal(t, &service.AuditChangesOutput{Items: []service.AuditChange{}, NextAfter: 3}, empty)
}
