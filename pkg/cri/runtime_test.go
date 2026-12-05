package cri_test

import (
	"context"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	crioruntime "k8s.io/cri-api/pkg/apis/runtime/v1"

	"github.com/k8snetworkplumbingwg/multus-dynamic-networks-controller/pkg/cri"
	"github.com/k8snetworkplumbingwg/multus-dynamic-networks-controller/pkg/cri/fake"
)

func TestController(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Dynamic network attachment controller suite")
}

var _ = Describe("CRI runtime", func() {
	var runtime *cri.Runtime

	When("the runtime *does not* feature any pod", func() {
		const (
			podUID = "abc-def"
		)

		BeforeEach(func() {
			runtime = newDummyCrioRuntime()
		})

		It("cannot extract the network namespace of a pod", func() {
			_, err := runtime.NetworkNamespace(context.Background(), podUID)
			Expect(err).To(HaveOccurred())
		})

		It("cannot extract the PodSandboxID of a pod", func() {
			_, err := runtime.PodSandboxID(context.Background(), podUID)
			Expect(err).To(HaveOccurred())
		})
	})

	When("a live container is provisioned in the runtime", func() {
		const (
			podUID       = "abc-def"
			podSandboxID = "1234"
			netnsPath    = "bottom-drawer"
		)
		BeforeEach(func() {
			runtime = newDummyCrioRuntime(fake.WithCachedContainer(podUID, podSandboxID, netnsPath))
		})

		It("cannot extract the network namespace of a pod", func() {
			Expect(runtime.NetworkNamespace(context.Background(), podUID)).To(Equal(netnsPath))
		})

		It("cannot extract the PodSandboxID of a pod", func() {
			Expect(runtime.PodSandboxID(context.Background(), podUID)).To(Equal(podSandboxID))
		})
	})

	When("the runtime features more than one sandbox for the pod", func() {
		const (
			podUID          = "abc-def"
			oldPodSandboxID = "1234"
			oldNetnsPath    = "bottom-drawer"
			podSandboxID    = "5678"
			netnsPath       = "top-drawer"
		)

		DescribeTable("extracts the network namespace and the PodSandboxID of the current sandbox",
			func(opts ...fake.ClientOpt) {
				runtime = newDummyCrioRuntime(opts...)

				Expect(runtime.NetworkNamespace(context.Background(), podUID)).To(Equal(netnsPath))
				Expect(runtime.PodSandboxID(context.Background(), podUID)).To(Equal(podSandboxID))
			},
			Entry("the ready one, when the old sandbox is not ready",
				fake.WithCachedSandbox(podUID, oldPodSandboxID, oldNetnsPath, crioruntime.PodSandboxState_SANDBOX_NOTREADY, 1),
				fake.WithCachedSandbox(podUID, podSandboxID, netnsPath, crioruntime.PodSandboxState_SANDBOX_READY, 2),
			),
			Entry("the most recently created one, when both sandboxes are ready",
				fake.WithCachedSandbox(podUID, podSandboxID, netnsPath, crioruntime.PodSandboxState_SANDBOX_READY, 2),
				fake.WithCachedSandbox(podUID, oldPodSandboxID, oldNetnsPath, crioruntime.PodSandboxState_SANDBOX_READY, 1),
			),
			Entry("the most recently created one, when both sandboxes are ready and the older one is listed first",
				fake.WithCachedSandbox(podUID, oldPodSandboxID, oldNetnsPath, crioruntime.PodSandboxState_SANDBOX_READY, 1),
				fake.WithCachedSandbox(podUID, podSandboxID, netnsPath, crioruntime.PodSandboxState_SANDBOX_READY, 2),
			),
		)
	})

	When("the runtime only features a sandbox that is not ready for the pod", func() {
		const (
			podUID       = "abc-def"
			podSandboxID = "1234"
			netnsPath    = "bottom-drawer"
		)
		BeforeEach(func() {
			runtime = newDummyCrioRuntime(
				fake.WithCachedSandbox(podUID, podSandboxID, netnsPath, crioruntime.PodSandboxState_SANDBOX_NOTREADY, 1),
			)
		})

		It("cannot extract the network namespace of a pod", func() {
			_, err := runtime.NetworkNamespace(context.Background(), podUID)
			Expect(err).To(HaveOccurred())
		})

		It("cannot extract the PodSandboxID of a pod", func() {
			_, err := runtime.PodSandboxID(context.Background(), podUID)
			Expect(err).To(HaveOccurred())
		})
	})
})

func newDummyCrioRuntime(opts ...fake.ClientOpt) *cri.Runtime {
	runtimeClient := fake.NewFakeClient()

	for _, opt := range opts {
		opt(runtimeClient)
	}

	return &cri.Runtime{
		Client: runtimeClient,
	}
}
