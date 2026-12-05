package fake

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/k8snetworkplumbingwg/multus-dynamic-networks-controller/pkg/cri"
	"github.com/opencontainers/runtime-spec/specs-go"
	"google.golang.org/grpc"

	crioruntime "k8s.io/cri-api/pkg/apis/runtime/v1"
	"k8s.io/kubelet/pkg/types"
)

type CrioClient struct {
	cachePodSandboxes map[string][]*crioruntime.PodSandbox // Key: podUID, value: the pod's sandboxes
	cacheNetNs        map[string]string                    // Key: podSandboxID, value: netns
}

type ClientOpt func(client *CrioClient)

func NewFakeClient(opts ...ClientOpt) *CrioClient {
	client := &CrioClient{
		cachePodSandboxes: map[string][]*crioruntime.PodSandbox{},
		cacheNetNs:        map[string]string{},
	}
	for _, opt := range opts {
		opt(client)
	}
	return client
}

func WithCachedContainer(podUID, podSandboxID string, netnsPath string) ClientOpt {
	return WithCachedSandbox(podUID, podSandboxID, netnsPath, crioruntime.PodSandboxState_SANDBOX_READY, 0)
}

// WithCachedSandbox can be used multiple times for the same pod
func WithCachedSandbox(
	podUID, podSandboxID, netnsPath string,
	state crioruntime.PodSandboxState,
	createdAt int64,
) ClientOpt {
	return func(client *CrioClient) {
		client.cachePodSandboxes[podUID] = append(client.cachePodSandboxes[podUID], &crioruntime.PodSandbox{
			Id:        podSandboxID,
			State:     state,
			CreatedAt: createdAt,
		})
		client.cacheNetNs[podSandboxID] = netnsPath
	}
}

func (CrioClient) Version(context.Context, *crioruntime.VersionRequest, ...grpc.CallOption) (*crioruntime.VersionResponse, error) {
	return nil, nil
}

func (CrioClient) RunPodSandbox(
	context.Context,
	*crioruntime.RunPodSandboxRequest,
	...grpc.CallOption,
) (*crioruntime.RunPodSandboxResponse, error) {
	return nil, nil
}

func (CrioClient) StopPodSandbox(
	context.Context,
	*crioruntime.StopPodSandboxRequest,
	...grpc.CallOption,
) (*crioruntime.StopPodSandboxResponse, error) {
	return nil, nil
}

func (CrioClient) RemovePodSandbox(
	context.Context,
	*crioruntime.RemovePodSandboxRequest,
	...grpc.CallOption,
) (*crioruntime.RemovePodSandboxResponse, error) {
	return nil, nil
}

func (cc CrioClient) PodSandboxStatus(
	_ context.Context,
	podSandboxStatusRequest *crioruntime.PodSandboxStatusRequest,
	_ ...grpc.CallOption,
) (*crioruntime.PodSandboxStatusResponse, error) {
	netnsPath, exists := cc.cacheNetNs[podSandboxStatusRequest.PodSandboxId]
	if !exists {
		return nil, nil
	}

	containerStatus := newContainerStatusResponseWithLinuxNetworkNamespaceInfo(netnsPath)
	marshalledContainerStatus, err := json.Marshal(&containerStatus)
	if err != nil {
		return nil, fmt.Errorf("error marshaling the container status: %v", err)
	}

	return &crioruntime.PodSandboxStatusResponse{
		Info: map[string]string{"info": string(marshalledContainerStatus)},
	}, nil
}

func (cc CrioClient) ListPodSandbox(
	_ context.Context,
	listPodSandboxRequest *crioruntime.ListPodSandboxRequest,
	_ ...grpc.CallOption,
) (*crioruntime.ListPodSandboxResponse, error) {
	res := &crioruntime.ListPodSandboxResponse{
		Items: []*crioruntime.PodSandbox{},
	}
	podUID, exists := listPodSandboxRequest.Filter.LabelSelector[types.KubernetesPodUIDLabel]
	if !exists {
		return res, nil
	}

	stateFilter := listPodSandboxRequest.Filter.State
	for _, sandbox := range cc.cachePodSandboxes[podUID] {
		if stateFilter != nil && sandbox.State != stateFilter.State {
			continue
		}
		res.Items = append(res.Items, sandbox)
	}
	return res, nil
}

func (cc CrioClient) StreamPodSandboxes(
	context.Context,
	*crioruntime.StreamPodSandboxesRequest,
	...grpc.CallOption,
) (crioruntime.RuntimeService_StreamPodSandboxesClient, error) {
	return nil, nil
}

func (CrioClient) UpdatePodSandboxResources(
	ctx context.Context,
	in *crioruntime.UpdatePodSandboxResourcesRequest,
	opts ...grpc.CallOption,
) (*crioruntime.UpdatePodSandboxResourcesResponse, error) {
	return &crioruntime.UpdatePodSandboxResourcesResponse{}, nil
}

func (CrioClient) CreateContainer(
	context.Context,
	*crioruntime.CreateContainerRequest,
	...grpc.CallOption,
) (*crioruntime.CreateContainerResponse, error) {
	return nil, nil
}

func (CrioClient) StartContainer(
	context.Context,
	*crioruntime.StartContainerRequest,
	...grpc.CallOption,
) (*crioruntime.StartContainerResponse, error) {
	return nil, nil
}

func (CrioClient) StopContainer(
	context.Context,
	*crioruntime.StopContainerRequest,
	...grpc.CallOption,
) (*crioruntime.StopContainerResponse, error) {
	return nil, nil
}

func (CrioClient) RemoveContainer(
	context.Context,
	*crioruntime.RemoveContainerRequest,
	...grpc.CallOption,
) (*crioruntime.RemoveContainerResponse, error) {
	return nil, nil
}

func (CrioClient) ListContainers(
	context.Context,
	*crioruntime.ListContainersRequest,
	...grpc.CallOption,
) (*crioruntime.ListContainersResponse, error) {
	return nil, nil
}

func (CrioClient) StreamContainers(
	context.Context,
	*crioruntime.StreamContainersRequest,
	...grpc.CallOption,
) (crioruntime.RuntimeService_StreamContainersClient, error) {
	return nil, nil
}

func (cc CrioClient) ContainerStatus(
	_ context.Context,
	in *crioruntime.ContainerStatusRequest,
	_ ...grpc.CallOption,
) (*crioruntime.ContainerStatusResponse, error) {
	return nil, nil
}

func (CrioClient) UpdateContainerResources(
	context.Context,
	*crioruntime.UpdateContainerResourcesRequest,
	...grpc.CallOption,
) (*crioruntime.UpdateContainerResourcesResponse, error) {
	return nil, nil
}

func (CrioClient) ReopenContainerLog(
	context.Context,
	*crioruntime.ReopenContainerLogRequest,
	...grpc.CallOption,
) (*crioruntime.ReopenContainerLogResponse, error) {
	return nil, nil
}

func (CrioClient) ExecSync(
	context.Context,
	*crioruntime.ExecSyncRequest,
	...grpc.CallOption,
) (*crioruntime.ExecSyncResponse, error) {
	return nil, nil
}

func (CrioClient) Exec(
	context.Context,
	*crioruntime.ExecRequest,
	...grpc.CallOption,
) (*crioruntime.ExecResponse, error) {
	return nil, nil
}

func (CrioClient) Attach(
	context.Context,
	*crioruntime.AttachRequest,
	...grpc.CallOption,
) (*crioruntime.AttachResponse, error) {
	return nil, nil
}

func (CrioClient) PortForward(
	context.Context,
	*crioruntime.PortForwardRequest,
	...grpc.CallOption,
) (*crioruntime.PortForwardResponse, error) {
	return nil, nil
}

func (CrioClient) ContainerStats(
	context.Context,
	*crioruntime.ContainerStatsRequest,
	...grpc.CallOption,
) (*crioruntime.ContainerStatsResponse, error) {
	return nil, nil
}

func (CrioClient) ListContainerStats(
	context.Context,
	*crioruntime.ListContainerStatsRequest,
	...grpc.CallOption,
) (*crioruntime.ListContainerStatsResponse, error) {
	return nil, nil
}

func (CrioClient) StreamContainerStats(
	context.Context,
	*crioruntime.StreamContainerStatsRequest,
	...grpc.CallOption,
) (crioruntime.RuntimeService_StreamContainerStatsClient, error) {
	return nil, nil
}

func (CrioClient) StreamPodSandboxStats(
	context.Context,
	*crioruntime.StreamPodSandboxStatsRequest,
	...grpc.CallOption,
) (crioruntime.RuntimeService_StreamPodSandboxStatsClient, error) {
	return nil, nil
}

func (CrioClient) UpdateRuntimeConfig(
	context.Context,
	*crioruntime.UpdateRuntimeConfigRequest,
	...grpc.CallOption,
) (*crioruntime.UpdateRuntimeConfigResponse, error) {
	return nil, nil
}

func (CrioClient) Status(
	context.Context,
	*crioruntime.StatusRequest,
	...grpc.CallOption,
) (*crioruntime.StatusResponse, error) {
	return nil, nil
}

func (cc CrioClient) PodSandboxStats(
	context.Context,
	*crioruntime.PodSandboxStatsRequest,
	...grpc.CallOption,
) (*crioruntime.PodSandboxStatsResponse, error) {
	return nil, nil
}

func (cc CrioClient) ListPodSandboxStats(
	context.Context,
	*crioruntime.ListPodSandboxStatsRequest,
	...grpc.CallOption,
) (*crioruntime.ListPodSandboxStatsResponse, error) {
	return nil, nil
}

func (cc CrioClient) CheckpointContainer(
	context.Context,
	*crioruntime.CheckpointContainerRequest,
	...grpc.CallOption,
) (*crioruntime.CheckpointContainerResponse, error) {
	return nil, nil
}

func (cc CrioClient) GetContainerEvents(
	context.Context,
	*crioruntime.GetEventsRequest,
	...grpc.CallOption,
) (crioruntime.RuntimeService_GetContainerEventsClient, error) {
	return nil, nil
}

func (cc CrioClient) ListMetricDescriptors(
	context.Context,
	*crioruntime.ListMetricDescriptorsRequest,
	...grpc.CallOption,
) (*crioruntime.ListMetricDescriptorsResponse, error) {
	return nil, nil
}

func (cc CrioClient) ListPodSandboxMetrics(
	context.Context,
	*crioruntime.ListPodSandboxMetricsRequest,
	...grpc.CallOption,
) (*crioruntime.ListPodSandboxMetricsResponse, error) {
	return nil, nil
}

func (cc CrioClient) StreamPodSandboxMetrics(
	context.Context,
	*crioruntime.StreamPodSandboxMetricsRequest,
	...grpc.CallOption,
) (crioruntime.RuntimeService_StreamPodSandboxMetricsClient, error) {
	return nil, nil
}

func (cc CrioClient) RuntimeConfig(
	ctx context.Context,
	in *crioruntime.RuntimeConfigRequest,
	opts ...grpc.CallOption,
) (*crioruntime.RuntimeConfigResponse, error) {
	return nil, nil
}

func newContainerStatusResponseWithLinuxNetworkNamespaceInfo(netnsPath string) cri.PodSandboxStatusInfo {
	return cri.PodSandboxStatusInfo{
		RuntimeSpec: &specs.Spec{
			Linux: &specs.Linux{
				Namespaces: []specs.LinuxNamespace{
					{
						Type: specs.NetworkNamespace,
						Path: netnsPath,
					},
				},
			},
		},
	}
}
