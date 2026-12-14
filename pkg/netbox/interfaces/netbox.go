/*
Copyright 2026 Swisscom (Schweiz) AG.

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

package interfaces

import (
	"context"
	"net/http"

	"github.com/go-openapi/runtime"
	"github.com/netbox-community/go-netbox/v3/netbox/client/dcim"
	"github.com/netbox-community/go-netbox/v3/netbox/client/extras"
	"github.com/netbox-community/go-netbox/v3/netbox/client/ipam"
	"github.com/netbox-community/go-netbox/v3/netbox/client/tenancy"
	v4client "github.com/netbox-community/go-netbox/v4"
)

type IpamInterface interface {
	IpamIPAddressesList(params *ipam.IpamIPAddressesListParams, authInfo runtime.ClientAuthInfoWriter, opts ...ipam.ClientOption) (*ipam.IpamIPAddressesListOK, error)
	IpamIPAddressesCreate(params *ipam.IpamIPAddressesCreateParams, authInfo runtime.ClientAuthInfoWriter, opts ...ipam.ClientOption) (*ipam.IpamIPAddressesCreateCreated, error)
	IpamIPAddressesUpdate(params *ipam.IpamIPAddressesUpdateParams, authInfo runtime.ClientAuthInfoWriter, opts ...ipam.ClientOption) (*ipam.IpamIPAddressesUpdateOK, error)
	IpamIPAddressesDelete(params *ipam.IpamIPAddressesDeleteParams, authInfo runtime.ClientAuthInfoWriter, opts ...ipam.ClientOption) (*ipam.IpamIPAddressesDeleteNoContent, error)
	IpamPrefixesAvailableIpsList(params *ipam.IpamPrefixesAvailableIpsListParams, authInfo runtime.ClientAuthInfoWriter, opts ...ipam.ClientOption) (*ipam.IpamPrefixesAvailableIpsListOK, error)

	IpamPrefixesList(params *ipam.IpamPrefixesListParams, authInfo runtime.ClientAuthInfoWriter, opts ...ipam.ClientOption) (*ipam.IpamPrefixesListOK, error)
	IpamPrefixesCreate(params *ipam.IpamPrefixesCreateParams, authInfo runtime.ClientAuthInfoWriter, opts ...ipam.ClientOption) (*ipam.IpamPrefixesCreateCreated, error)
	IpamPrefixesUpdate(params *ipam.IpamPrefixesUpdateParams, authInfo runtime.ClientAuthInfoWriter, opts ...ipam.ClientOption) (*ipam.IpamPrefixesUpdateOK, error)
	IpamPrefixesDelete(params *ipam.IpamPrefixesDeleteParams, authInfo runtime.ClientAuthInfoWriter, opts ...ipam.ClientOption) (*ipam.IpamPrefixesDeleteNoContent, error)
	IpamPrefixesAvailablePrefixesList(params *ipam.IpamPrefixesAvailablePrefixesListParams, authInfo runtime.ClientAuthInfoWriter, opts ...ipam.ClientOption) (*ipam.IpamPrefixesAvailablePrefixesListOK, error)

	IpamIPRangesList(params *ipam.IpamIPRangesListParams, authInfo runtime.ClientAuthInfoWriter, opts ...ipam.ClientOption) (*ipam.IpamIPRangesListOK, error)
	IpamIPRangesCreate(params *ipam.IpamIPRangesCreateParams, authInfo runtime.ClientAuthInfoWriter, opts ...ipam.ClientOption) (*ipam.IpamIPRangesCreateCreated, error)
	IpamIPRangesUpdate(params *ipam.IpamIPRangesUpdateParams, authInfo runtime.ClientAuthInfoWriter, opts ...ipam.ClientOption) (*ipam.IpamIPRangesUpdateOK, error)
	IpamIPRangesDelete(params *ipam.IpamIPRangesDeleteParams, authInfo runtime.ClientAuthInfoWriter, opts ...ipam.ClientOption) (*ipam.IpamIPRangesDeleteNoContent, error)
	IpamIPRangesAvailableIpsList(params *ipam.IpamIPRangesAvailableIpsListParams, authInfo runtime.ClientAuthInfoWriter, opts ...ipam.ClientOption) (*ipam.IpamIPRangesAvailableIpsListOK, error)

	IpamAsnsList(params *ipam.IpamAsnsListParams, authInfo runtime.ClientAuthInfoWriter, opts ...ipam.ClientOption) (*ipam.IpamAsnsListOK, error)

	IpamVlansList(params *ipam.IpamVlansListParams, authInfo runtime.ClientAuthInfoWriter, opts ...ipam.ClientOption) (*ipam.IpamVlansListOK, error)
}

type TenancyInterface interface {
	TenancyTenantsList(params *tenancy.TenancyTenantsListParams, authInfo runtime.ClientAuthInfoWriter, opts ...tenancy.ClientOption) (*tenancy.TenancyTenantsListOK, error)
}

type ExtrasInterface interface {
	ExtrasCustomFieldsList(params *extras.ExtrasCustomFieldsListParams, authInfo runtime.ClientAuthInfoWriter, opts ...extras.ClientOption) (*extras.ExtrasCustomFieldsListOK, error)
}

type DcimInterface interface {
	DcimSitesList(params *dcim.DcimSitesListParams, authInfo runtime.ClientAuthInfoWriter, opts ...dcim.ClientOption) (*dcim.DcimSitesListOK, error)
}

// V4 API Interfaces - Request Objects

type IpamIpRangesListRequest interface {
	StartAddress(startAddress []string) IpamIpRangesListRequest
	EndAddress(endAddress []string) IpamIpRangesListRequest
	Execute() (*v4client.PaginatedIPRangeList, *http.Response, error)
}

type IpamIpRangesCreateRequest interface {
	WritableIPRangeRequest(writableIPRangeRequest v4client.WritableIPRangeRequest) IpamIpRangesCreateRequest
	Execute() (*v4client.IPRange, *http.Response, error)
}

type IpamIpRangesUpdateRequest interface {
	WritableIPRangeRequest(writableIPRangeRequest v4client.WritableIPRangeRequest) IpamIpRangesUpdateRequest
	Execute() (*v4client.IPRange, *http.Response, error)
}

type IpamIpRangesDestroyRequest interface {
	Execute() (*http.Response, error)
}

type IpamPrefixesListRequest interface {
	Prefix(prefix []string) IpamPrefixesListRequest
	Execute() (*v4client.PaginatedPrefixList, *http.Response, error)
}

type IpamPrefixesCreateRequest interface {
	WritablePrefixRequest(writablePrefixRequest v4client.WritablePrefixRequest) IpamPrefixesCreateRequest
	Execute() (*v4client.Prefix, *http.Response, error)
}

type IpamPrefixesUpdateRequest interface {
	WritablePrefixRequest(writablePrefixRequest v4client.WritablePrefixRequest) IpamPrefixesUpdateRequest
	Execute() (*v4client.Prefix, *http.Response, error)
}

type IpamPrefixesDestroyRequest interface {
	Execute() (*http.Response, error)
}

type IpamVlansListRequest interface {
	Name(name []string) IpamVlansListRequest
	Site(site []string) IpamVlansListRequest
	Vid(vid []int32) IpamVlansListRequest
	VidGte(vidGte []int32) IpamVlansListRequest
	VidLte(vidLte []int32) IpamVlansListRequest
	Limit(limit int32) IpamVlansListRequest
	Offset(offset int32) IpamVlansListRequest
	Execute() (*v4client.PaginatedVLANList, *http.Response, error)
}

type IpamVlansCreateRequest interface {
	WritableVLANRequest(writableVLANRequest v4client.WritableVLANRequest) IpamVlansCreateRequest
	Execute() (*v4client.VLAN, *http.Response, error)
}

type IpamVlansUpdateRequest interface {
	WritableVLANRequest(writableVLANRequest v4client.WritableVLANRequest) IpamVlansUpdateRequest
	Execute() (*v4client.VLAN, *http.Response, error)
}

type IpamVlansDestroyRequest interface {
	Execute() (*http.Response, error)
}

type IpamVlanGroupsListRequest interface {
	Id(id []int32) IpamVlanGroupsListRequest
	Name(name []string) IpamVlanGroupsListRequest
	Site(site int32) IpamVlanGroupsListRequest
	Execute() (*v4client.PaginatedVLANGroupList, *http.Response, error)
}

type IpamVlanGroupsCreateRequest interface {
	VLANGroupRequest(vLANGroupRequest v4client.VLANGroupRequest) IpamVlanGroupsCreateRequest
	Execute() (*v4client.VLANGroup, *http.Response, error)
}

type IpamVlanGroupsUpdateRequest interface {
	VLANGroupRequest(vLANGroupRequest v4client.VLANGroupRequest) IpamVlanGroupsUpdateRequest
	Execute() (*v4client.VLANGroup, *http.Response, error)
}

type IpamVlanGroupsDestroyRequest interface {
	Execute() (*http.Response, error)
}

type IpamAPI interface {
	IpamIpRangesList(ctx context.Context) IpamIpRangesListRequest
	IpamIpRangesCreate(ctx context.Context) IpamIpRangesCreateRequest
	IpamIpRangesUpdate(ctx context.Context, id int32) IpamIpRangesUpdateRequest
	IpamIpRangesDestroy(ctx context.Context, id int32) IpamIpRangesDestroyRequest
	IpamPrefixesList(ctx context.Context) IpamPrefixesListRequest
	IpamPrefixesCreate(ctx context.Context) IpamPrefixesCreateRequest
	IpamPrefixesUpdate(ctx context.Context, id int32) IpamPrefixesUpdateRequest
	IpamPrefixesDestroy(ctx context.Context, id int32) IpamPrefixesDestroyRequest
	IpamVlansList(ctx context.Context) IpamVlansListRequest
	IpamVlansCreate(ctx context.Context) IpamVlansCreateRequest
	IpamVlansUpdate(ctx context.Context, id int32) IpamVlansUpdateRequest
	IpamVlansDestroy(ctx context.Context, id int32) IpamVlansDestroyRequest
	IpamVlanGroupsList(ctx context.Context) IpamVlanGroupsListRequest
	IpamVlanGroupsCreate(ctx context.Context) IpamVlanGroupsCreateRequest
	IpamVlanGroupsUpdate(ctx context.Context, id int32) IpamVlanGroupsUpdateRequest
	IpamVlanGroupsDestroy(ctx context.Context, id int32) IpamVlanGroupsDestroyRequest
	IpamAsnsRetrieve(ctx context.Context, id int32) IpamAsnsRetrieveRequest
	IpamAsnsCreate(ctx context.Context) IpamAsnsCreateRequest
	IpamAsnsUpdate(ctx context.Context, id int32) IpamAsnsUpdateRequest
	IpamAsnsDestroy(ctx context.Context, id int32) IpamAsnsDestroyRequest
	IpamAsnRangesList(ctx context.Context) IpamAsnRangesListRequest
	IpamAsnRangesAvailableAsnsCreate(ctx context.Context, id int32) IpamAsnRangesAvailableAsnsCreateRequest
	IpamRirsList(ctx context.Context) IpamRirsListRequest
}

type VpnL2vpnsListRequest interface {
	Name(name []string) VpnL2vpnsListRequest
	Type_(type_ []string) VpnL2vpnsListRequest
	Identifier(identifier []int32) VpnL2vpnsListRequest
	IdentifierGte(identifierGte []int32) VpnL2vpnsListRequest
	IdentifierLte(identifierLte []int32) VpnL2vpnsListRequest
	Limit(limit int32) VpnL2vpnsListRequest
	Offset(offset int32) VpnL2vpnsListRequest
	Execute() (*v4client.PaginatedL2VPNList, *http.Response, error)
}

type VpnL2vpnsCreateRequest interface {
	WritableL2VPNRequest(writableL2VPNRequest v4client.WritableL2VPNRequest) VpnL2vpnsCreateRequest
	Execute() (*v4client.L2VPN, *http.Response, error)
}

type VpnL2vpnsUpdateRequest interface {
	WritableL2VPNRequest(writableL2VPNRequest v4client.WritableL2VPNRequest) VpnL2vpnsUpdateRequest
	Execute() (*v4client.L2VPN, *http.Response, error)
}

type VpnL2vpnsDestroyRequest interface {
	Execute() (*http.Response, error)
}

type VpnAPI interface {
	VpnL2vpnsList(ctx context.Context) VpnL2vpnsListRequest
	VpnL2vpnsCreate(ctx context.Context) VpnL2vpnsCreateRequest
	VpnL2vpnsUpdate(ctx context.Context, id int32) VpnL2vpnsUpdateRequest
	VpnL2vpnsDestroy(ctx context.Context, id int32) VpnL2vpnsDestroyRequest
}

type APIStatusRetrieveRequest interface {
	Execute() (map[string]interface{}, *http.Response, error)
}

type StatusAPI interface {
	StatusRetrieve(ctx context.Context) APIStatusRetrieveRequest
}

// V4 ASN API Interfaces

type IpamAsnsRetrieveRequest interface {
	Execute() (*v4client.ASN, *http.Response, error)
}

type IpamAsnsCreateRequest interface {
	ASNRequest(aSNRequest v4client.ASNRequest) IpamAsnsCreateRequest
	Execute() (*v4client.ASN, *http.Response, error)
}

type IpamAsnsUpdateRequest interface {
	ASNRequest(aSNRequest v4client.ASNRequest) IpamAsnsUpdateRequest
	Execute() (*v4client.ASN, *http.Response, error)
}

type IpamAsnsDestroyRequest interface {
	Execute() (*http.Response, error)
}

type IpamAsnRangesListRequest interface {
	Name(name []string) IpamAsnRangesListRequest
	Limit(limit int32) IpamAsnRangesListRequest
	Offset(offset int32) IpamAsnRangesListRequest
	Execute() (*v4client.PaginatedASNRangeList, *http.Response, error)
}

type IpamAsnRangesAvailableAsnsCreateRequest interface {
	ASNRequest(aSNRequest []v4client.ASNRequest) IpamAsnRangesAvailableAsnsCreateRequest
	Execute() ([]v4client.ASN, *http.Response, error)
}

type IpamRirsListRequest interface {
	Name(name []string) IpamRirsListRequest
	Limit(limit int32) IpamRirsListRequest
	Offset(offset int32) IpamRirsListRequest
	Execute() (*v4client.PaginatedRIRList, *http.Response, error)
}
