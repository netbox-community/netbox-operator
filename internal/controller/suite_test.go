/*
Copyright 2026 The Kubernetes authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Modified by Swisscom (Schweiz) AG.
// Copyright 2024 Swisscom (Schweiz) AG

package controller

import (
	"context"
	"fmt"
	"path/filepath"
	"runtime"
	"testing"

	ctrl "sigs.k8s.io/controller-runtime"

	"go.uber.org/mock/gomock"

	netboxv1 "github.com/netbox-community/netbox-operator/api/v1"

	"github.com/netbox-community/netbox-operator/gen/mock_interfaces"
	"github.com/netbox-community/netbox-operator/pkg/netbox/api"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	"sigs.k8s.io/controller-runtime/pkg/metrics/server"
	//+kubebuilder:scaffold:imports
)

// These tests use Ginkgo (BDD-style Go testing framework). Refer to
// http://onsi.github.io/ginkgo/ to learn more about Ginkgo.

var cfg *rest.Config
var k8sClient client.Client
var k8sManagerOptions ctrl.Options
var testEnv *envtest.Environment
var mockCtrl *gomock.Controller
var mockIpamAPI *mock_interfaces.MockIpamAPI
var mockIpamPrefixesListRequest *mock_interfaces.MockIpamPrefixesListRequest
var ipamMockIpAddress *mock_interfaces.MockIpamInterface
var ipamMockIpAddressClaim *mock_interfaces.MockIpamInterface
var tenancyMock *mock_interfaces.MockTenancyInterface
var dcimMock *mock_interfaces.MockDcimInterface
var mockVlanIpamAPI *mock_interfaces.MockIpamAPI
var mockVlanListRequest *mock_interfaces.MockIpamVlansListRequest
var mockVlanCreateRequest *mock_interfaces.MockIpamVlansCreateRequest
var mockVlanUpdateRequest *mock_interfaces.MockIpamVlansUpdateRequest
var mockVlanDestroyRequest *mock_interfaces.MockIpamVlansDestroyRequest
var mockVlanClaimIpamAPI *mock_interfaces.MockIpamAPI
var mockVlanClaimListRequest *mock_interfaces.MockIpamVlansListRequest
var mockVlanGroupIpamAPI *mock_interfaces.MockIpamAPI
var mockVlanGroupListRequest *mock_interfaces.MockIpamVlanGroupsListRequest
var mockVlanGroupCreateRequest *mock_interfaces.MockIpamVlanGroupsCreateRequest
var mockVlanGroupUpdateRequest *mock_interfaces.MockIpamVlanGroupsUpdateRequest
var mockVlanGroupDestroyRequest *mock_interfaces.MockIpamVlanGroupsDestroyRequest
var mockVlanClaimIpam *mock_interfaces.MockIpamInterface

// Separate MockVpnAPI instances per reconciler, mirroring the ipamMockIpAddress/
// ipamMockIpAddressClaim split above: both L2VPNReconciler and L2VPNClaimReconciler
// call VpnAPI.VpnL2vpnsList independently, so sharing one mock would make it
// ambiguous which reconciler's call a given expectation belongs to.
var mockVpnAPI *mock_interfaces.MockVpnAPI
var mockVpnListRequest *mock_interfaces.MockVpnL2vpnsListRequest
var mockVpnCreateRequest *mock_interfaces.MockVpnL2vpnsCreateRequest
var mockVpnUpdateRequest *mock_interfaces.MockVpnL2vpnsUpdateRequest
var mockVpnDestroyRequest *mock_interfaces.MockVpnL2vpnsDestroyRequest
var mockVpnAPIClaim *mock_interfaces.MockVpnAPI
var mockVpnClaimListRequest *mock_interfaces.MockVpnL2vpnsListRequest
var ctx context.Context
var cancel context.CancelFunc

func TestControllers(t *testing.T) {
	RegisterFailHandler(Fail)

	RunSpecs(t, "Controller Suite")
}

var _ = BeforeSuite(func() {
	logf.SetLogger(zap.New(zap.WriteTo(GinkgoWriter), zap.UseDevMode(true)))

	By("bootstrapping test environment")
	testEnv = &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "config", "crd", "bases")},
		ErrorIfCRDPathMissing: true,

		// The BinaryAssetsDirectory is only required if you want to run the tests directly
		// without call the makefile target test. If not informed it will look for the
		// default path defined in controller-runtime which is /usr/local/kubebuilder/.
		// Note that you must have the required binaries setup under the bin directory to perform
		// the tests directly. When we run make test it will be setup and used automatically.
		BinaryAssetsDirectory: filepath.Join("..", "..", "bin", "k8s",
			fmt.Sprintf("1.33.0-%s-%s", runtime.GOOS, runtime.GOARCH)),
	}

	var err error
	cfg, err = testEnv.Start()
	Expect(err).NotTo(HaveOccurred())
	Expect(cfg).NotTo(BeNil())

	err = netboxv1.AddToScheme(scheme.Scheme)
	Expect(err).NotTo(HaveOccurred())

	By("defining k8sManager option to disable metrics server")
	k8sManagerOptions = ctrl.Options{
		Scheme: scheme.Scheme,
		Metrics: server.Options{
			BindAddress: "0", // Disable the metrics server
		},
	}

	//+kubebuilder:scaffold:scheme

	k8sClient, err = client.New(cfg, client.Options{Scheme: scheme.Scheme})
	Expect(err).NotTo(HaveOccurred())
	Expect(k8sClient).NotTo(BeNil())

	mockCtrl = gomock.NewController(GinkgoT(), gomock.WithOverridableExpectations())

	ipamMockIpAddress = mock_interfaces.NewMockIpamInterface(mockCtrl)
	ipamMockIpAddressClaim = mock_interfaces.NewMockIpamInterface(mockCtrl)
	tenancyMock = mock_interfaces.NewMockTenancyInterface(mockCtrl)
	dcimMock = mock_interfaces.NewMockDcimInterface(mockCtrl)
	mockIpamAPI = mock_interfaces.NewMockIpamAPI(mockCtrl)
	mockIpamPrefixesListRequest = mock_interfaces.NewMockIpamPrefixesListRequest(mockCtrl)

	mockVlanIpamAPI = mock_interfaces.NewMockIpamAPI(mockCtrl)
	mockVlanListRequest = mock_interfaces.NewMockIpamVlansListRequest(mockCtrl)
	mockVlanCreateRequest = mock_interfaces.NewMockIpamVlansCreateRequest(mockCtrl)
	mockVlanUpdateRequest = mock_interfaces.NewMockIpamVlansUpdateRequest(mockCtrl)
	mockVlanDestroyRequest = mock_interfaces.NewMockIpamVlansDestroyRequest(mockCtrl)
	mockVlanClaimIpamAPI = mock_interfaces.NewMockIpamAPI(mockCtrl)
	mockVlanClaimListRequest = mock_interfaces.NewMockIpamVlansListRequest(mockCtrl)

	mockVlanGroupIpamAPI = mock_interfaces.NewMockIpamAPI(mockCtrl)
	mockVlanGroupListRequest = mock_interfaces.NewMockIpamVlanGroupsListRequest(mockCtrl)
	mockVlanGroupCreateRequest = mock_interfaces.NewMockIpamVlanGroupsCreateRequest(mockCtrl)
	mockVlanGroupUpdateRequest = mock_interfaces.NewMockIpamVlanGroupsUpdateRequest(mockCtrl)
	mockVlanGroupDestroyRequest = mock_interfaces.NewMockIpamVlanGroupsDestroyRequest(mockCtrl)
	mockVlanClaimIpam = mock_interfaces.NewMockIpamInterface(mockCtrl)
	mockVpnAPI = mock_interfaces.NewMockVpnAPI(mockCtrl)
	mockVpnListRequest = mock_interfaces.NewMockVpnL2vpnsListRequest(mockCtrl)
	mockVpnCreateRequest = mock_interfaces.NewMockVpnL2vpnsCreateRequest(mockCtrl)
	mockVpnUpdateRequest = mock_interfaces.NewMockVpnL2vpnsUpdateRequest(mockCtrl)
	mockVpnDestroyRequest = mock_interfaces.NewMockVpnL2vpnsDestroyRequest(mockCtrl)
	mockVpnAPIClaim = mock_interfaces.NewMockVpnAPI(mockCtrl)
	mockVpnClaimListRequest = mock_interfaces.NewMockVpnL2vpnsListRequest(mockCtrl)

	k8sManager, err := ctrl.NewManager(cfg, k8sManagerOptions)
	Expect(k8sManager.GetConfig()).NotTo(BeNil())
	Expect(err).ToNot(HaveOccurred())

	err = (&IpAddressReconciler{
		Client:              k8sManager.GetClient(),
		Scheme:              k8sManager.GetScheme(),
		EventStatusRecorder: NewEventStatusRecorder(k8sManager.GetEventRecorderFor("ip-address-controller")), //nolint:staticcheck // using deprecated API until controller-runtime migration is complete
		NetboxClient: api.NewNetboxCompositeClient(
			&api.NetboxClientV3{
				Ipam:    ipamMockIpAddress,
				Tenancy: tenancyMock,
				Dcim:    dcimMock,
			},
			&api.NetboxClientV4{IpamAPI: mockIpamAPI},
		),
		OperatorNamespace: OperatorNamespace,
		RestConfig:        k8sManager.GetConfig(),
	}).SetupWithManager(k8sManager)
	Expect(err).ToNot(HaveOccurred())

	err = (&IpAddressClaimReconciler{
		Client:              k8sManager.GetClient(),
		Scheme:              k8sManager.GetScheme(),
		EventStatusRecorder: NewEventStatusRecorder(k8sManager.GetEventRecorderFor("ip-address-claim-controller")), //nolint:staticcheck // using deprecated API until controller-runtime migration is complete
		NetboxClient: api.NewNetboxCompositeClient(
			&api.NetboxClientV3{
				Ipam:    ipamMockIpAddressClaim,
				Tenancy: tenancyMock,
				Dcim:    dcimMock,
			},
			&api.NetboxClientV4{IpamAPI: mockIpamAPI},
		),
		OperatorNamespace: OperatorNamespace,
		RestConfig:        k8sManager.GetConfig(),
	}).SetupWithManager(k8sManager)
	Expect(err).ToNot(HaveOccurred())

	err = (&VlanReconciler{
		Client:              k8sManager.GetClient(),
		Scheme:              k8sManager.GetScheme(),
		EventStatusRecorder: NewEventStatusRecorder(k8sManager.GetEventRecorderFor("vlan-controller")), //nolint:staticcheck // using deprecated API until controller-runtime migration is complete
		NetboxClient: api.NewNetboxCompositeClient(
			&api.NetboxClientV3{
				Tenancy: tenancyMock,
				Dcim:    dcimMock,
			},
			&api.NetboxClientV4{IpamAPI: mockVlanIpamAPI},
		),
		OperatorNamespace: OperatorNamespace,
		RestConfig:        k8sManager.GetConfig(),
	}).SetupWithManager(k8sManager)
	Expect(err).ToNot(HaveOccurred())

	err = (&VlanClaimReconciler{
		Client:              k8sManager.GetClient(),
		Scheme:              k8sManager.GetScheme(),
		EventStatusRecorder: NewEventStatusRecorder(k8sManager.GetEventRecorderFor("vlan-claim-controller")), //nolint:staticcheck // using deprecated API until controller-runtime migration is complete
		NetboxClient: api.NewNetboxCompositeClient(
			&api.NetboxClientV3{
				Ipam:    mockVlanClaimIpam,
				Tenancy: tenancyMock,
				Dcim:    dcimMock,
			},
			&api.NetboxClientV4{IpamAPI: mockVlanClaimIpamAPI},
		),
		OperatorNamespace: OperatorNamespace,
		RestConfig:        k8sManager.GetConfig(),
	}).SetupWithManager(k8sManager)
	Expect(err).ToNot(HaveOccurred())

	err = (&VlanGroupReconciler{
		Client:              k8sManager.GetClient(),
		Scheme:              k8sManager.GetScheme(),
		EventStatusRecorder: NewEventStatusRecorder(k8sManager.GetEventRecorderFor("vlan-group-controller")), //nolint:staticcheck // using deprecated API until controller-runtime migration is complete
		NetboxClient: api.NewNetboxCompositeClient(
			&api.NetboxClientV3{
				Tenancy: tenancyMock,
				Dcim:    dcimMock,
			},
			&api.NetboxClientV4{IpamAPI: mockVlanGroupIpamAPI},
		),
		OperatorNamespace: OperatorNamespace,
		RestConfig:        k8sManager.GetConfig(),
	}).SetupWithManager(k8sManager)
	Expect(err).ToNot(HaveOccurred())

	err = (&AsnReconciler{
		Client:              k8sManager.GetClient(),
		Scheme:              k8sManager.GetScheme(),
		EventStatusRecorder: NewEventStatusRecorder(k8sManager.GetEventRecorderFor("asn-controller")), //nolint:staticcheck // using deprecated API until controller-runtime migration is complete
		NetboxClient: api.NewNetboxCompositeClient(
			&api.NetboxClientV3{
				Ipam:    ipamMockIpAddress,
				Tenancy: tenancyMock,
				Dcim:    dcimMock,
			},
			&api.NetboxClientV4{IpamAPI: mockIpamAPI},
		),
	}).SetupWithManager(k8sManager)
	Expect(err).ToNot(HaveOccurred())

	err = (&AsnClaimReconciler{
		Client:              k8sManager.GetClient(),
		Scheme:              k8sManager.GetScheme(),
		EventStatusRecorder: NewEventStatusRecorder(k8sManager.GetEventRecorderFor("asn-claim-controller")), //nolint:staticcheck // using deprecated API until controller-runtime migration is complete
		NetboxClient: api.NewNetboxCompositeClient(
			&api.NetboxClientV3{
				Ipam:    ipamMockIpAddressClaim,
				Tenancy: tenancyMock,
				Dcim:    dcimMock,
			},
			&api.NetboxClientV4{IpamAPI: mockIpamAPI},
		),
	}).SetupWithManager(k8sManager)
	Expect(err).ToNot(HaveOccurred())

	err = (&L2VPNReconciler{
		Client:              k8sManager.GetClient(),
		Scheme:              k8sManager.GetScheme(),
		EventStatusRecorder: NewEventStatusRecorder(k8sManager.GetEventRecorderFor("l2vpn-controller")), //nolint:staticcheck // using deprecated API until controller-runtime migration is complete
		NetboxClient: api.NewNetboxCompositeClient(
			&api.NetboxClientV3{},
			&api.NetboxClientV4{VpnAPI: mockVpnAPI},
		),
		OperatorNamespace: OperatorNamespace,
		RestConfig:        k8sManager.GetConfig(),
	}).SetupWithManager(k8sManager)
	Expect(err).ToNot(HaveOccurred())

	err = (&L2VPNClaimReconciler{
		Client:              k8sManager.GetClient(),
		Scheme:              k8sManager.GetScheme(),
		EventStatusRecorder: NewEventStatusRecorder(k8sManager.GetEventRecorderFor("l2vpn-claim-controller")), //nolint:staticcheck // using deprecated API until controller-runtime migration is complete
		NetboxClient: api.NewNetboxCompositeClient(
			&api.NetboxClientV3{},
			&api.NetboxClientV4{VpnAPI: mockVpnAPIClaim},
		),
		OperatorNamespace: OperatorNamespace,
		RestConfig:        k8sManager.GetConfig(),
	}).SetupWithManager(k8sManager)
	Expect(err).ToNot(HaveOccurred())

	ctx, cancel = context.WithCancel(context.TODO())
	go func() {
		defer GinkgoRecover()
		Expect(k8sManager.Start(ctx)).To(Succeed())
	}()
})

var _ = AfterSuite(func() {
	if cancel != nil {
		cancel()
	}
	if mockCtrl != nil {
		mockCtrl.Finish()
	}

	By("tearing down the test environment")
	err := testEnv.Stop()
	Expect(err).NotTo(HaveOccurred())
})
