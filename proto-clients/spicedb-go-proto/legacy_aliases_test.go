package spicedbgoproto

import (
	"testing"

	legacyMaterialize "github.com/authzed/authzed-go/proto/authzed/api/materialize/v0"
	legacy "github.com/authzed/authzed-go/proto/authzed/api/v1"
	materialize "github.com/authzed/spicedb-clients/proto-clients/spicedb-go-proto/gen/authzed/api/materialize/v0"
	v1 "github.com/authzed/spicedb-clients/proto-clients/spicedb-go-proto/gen/authzed/api/v1"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/reflect/protoregistry"
)

func TestAuthzedGoAliasesShareDescriptors(t *testing.T) {
	t.Parallel()

	var request *legacy.LookupResourcesRequest = &v1.LookupResourcesRequest{}
	require.Equal(t, legacy.File_authzed_api_v1_permission_service_proto,
		request.ProtoReflect().Descriptor().ParentFile())
	require.Equal(t, legacyMaterialize.File_authzed_api_materialize_v0_relationships_proto,
		materialize.File_authzed_api_materialize_v0_relationships_proto)

	for _, descriptor := range []string{
		"authzed/api/v1/permission_service.proto",
		"authzed/api/materialize/v0/relationships.proto",
	} {
		_, err := protoregistry.GlobalFiles.FindFileByPath(descriptor)
		require.NoError(t, err)
	}
}
