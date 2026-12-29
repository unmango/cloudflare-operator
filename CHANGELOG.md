# Changelog

## [0.10.1](https://github.com/unmango/cloudflare-operator/compare/v0.10.0...v0.10.1) (2026-12-29)


### Bug Fixes

* **xds:** probe the xDS stream so Envoy reconnects to a live manager ([#311](https://github.com/unmango/cloudflare-operator/issues/311)) ([4d0ad42](https://github.com/unmango/cloudflare-operator/commit/4d0ad425f725b6f64c50f252354e980a457803fe))

## [0.10.0](https://github.com/unmango/cloudflare-operator/compare/v0.9.0...v0.10.0) (2026-12-25)


### Features

* **cloudflared:** apply resources from the cloudflared container template ([#306](https://github.com/unmango/cloudflare-operator/issues/306)) ([fe3a40d](https://github.com/unmango/cloudflare-operator/commit/fe3a40d257c5d8e159df4dd2b3f59da11b458c5c))

## [0.9.0](https://github.com/unmango/cloudflare-operator/compare/v0.8.0...v0.9.0) (2026-10-23)


### Features

* **gateway:** carry TLS and TCP listeners through the tunnel ([#274](https://github.com/unmango/cloudflare-operator/issues/274)) ([5db408f](https://github.com/unmango/cloudflare-operator/commit/5db408fba4c5f799e3819baafc3ce6384c2aa4b1))
* **gateway:** reject what never reaches Envoy through Cloudflare ([#280](https://github.com/unmango/cloudflare-operator/issues/280)) ([c937eea](https://github.com/unmango/cloudflare-operator/commit/c937eea3f34755739a28e74aaf1c8fec27f5e516))
* **tunnel:** route WARP clients to a Gateway's Envoy ([#276](https://github.com/unmango/cloudflare-operator/issues/276)) ([86d1d90](https://github.com/unmango/cloudflare-operator/commit/86d1d9031b7f2de8a2cd480c2328276a8d366a3a))

## [0.8.0](https://github.com/unmango/cloudflare-operator/compare/v0.7.0...v0.8.0) (2026-10-17)


### Features

* **gateway:** grant TLS Secret access per namespace through ReferenceGrants ([#271](https://github.com/unmango/cloudflare-operator/issues/271)) ([b23b732](https://github.com/unmango/cloudflare-operator/commit/b23b732ab73354376e5b5db560986f03899290c5))

## [0.7.0](https://github.com/unmango/cloudflare-operator/compare/v0.6.0...v0.7.0) (2026-10-11)


### Features

* **dns:** create a tunnel's DNS records and let DnsRecord name a tunnel ([#266](https://github.com/unmango/cloudflare-operator/issues/266)) ([ebfd2b9](https://github.com/unmango/cloudflare-operator/commit/ebfd2b9c36eb76e3728e8954d77d6abbdb283ecd))
* **gateway:** route TLSRoute, TCPRoute and UDPRoute through Envoy ([#263](https://github.com/unmango/cloudflare-operator/issues/263)) ([665a95f](https://github.com/unmango/cloudflare-operator/commit/665a95fb6bcc86426011bd071896bff4fe025995))

## [0.6.0](https://github.com/unmango/cloudflare-operator/compare/v0.5.0...v0.6.0) (2026-10-10)


### Features

* **gateway:** route HTTPRoute and GRPCRoute through Envoy and run HTTP conformance ([#259](https://github.com/unmango/cloudflare-operator/issues/259)) ([8d75813](https://github.com/unmango/cloudflare-operator/commit/8d75813a935efc84fee92e9c7c3ce1a721d105b5))


### Bug Fixes

* **gateway:** pass the remaining HTTP conformance tests ([#261](https://github.com/unmango/cloudflare-operator/issues/261)) ([ff99aa1](https://github.com/unmango/cloudflare-operator/commit/ff99aa15fa407f3b3588288f8d71d4b3c56f853e))

## [0.5.0](https://github.com/unmango/cloudflare-operator/compare/v0.4.0...v0.5.0) (2026-10-10)


### Features

* **gateway:** provision an Envoy proxy per Gateway and program it over xDS ([#254](https://github.com/unmango/cloudflare-operator/issues/254)) ([bf084f1](https://github.com/unmango/cloudflare-operator/commit/bf084f1ca2130093de25a76b8d837129a993f52a))


### Bug Fixes

* **renovate:** reference shared presets by name ([#242](https://github.com/unmango/cloudflare-operator/issues/242)) ([3503499](https://github.com/unmango/cloudflare-operator/commit/3503499bdf38dee55fcca82e8af7b09aa9f5e39b)), closes [#241](https://github.com/unmango/cloudflare-operator/issues/241)

## [0.4.0](https://github.com/unmango/cloudflare-operator/compare/v0.3.1...v0.4.0) (2026-09-20)


### Features

* **tunnel:** add DNS settings at the tunnel and per ingress entry ([#234](https://github.com/unmango/cloudflare-operator/issues/234)) ([2c68954](https://github.com/unmango/cloudflare-operator/commit/2c68954778d7da8857b4a2325637081ac2c41515))

## [0.3.1](https://github.com/unmango/cloudflare-operator/compare/v0.3.0...v0.3.1) (2026-09-19)


### Bug Fixes

* reject an ingress rule that is not the catch-all from anywhere but the end ([#232](https://github.com/unmango/cloudflare-operator/issues/232)) ([ba8de3b](https://github.com/unmango/cloudflare-operator/commit/ba8de3bc4ec03c94299e58e47e99d861c3c29ac1)), closes [#227](https://github.com/unmango/cloudflare-operator/issues/227)

## [0.3.0](https://github.com/unmango/cloudflare-operator/compare/v0.2.0...v0.3.0) (2026-09-19)


### Features

* **gateway:** add CloudflareGatewayConfig and a GatewayClass controller ([#229](https://github.com/unmango/cloudflare-operator/issues/229)) ([14d58d0](https://github.com/unmango/cloudflare-operator/commit/14d58d0560c890160d0f8b29f90502aba8c61661))

## [0.2.0](https://github.com/unmango/cloudflare-operator/compare/v0.1.1...v0.2.0) (2026-09-19)


### ⚠ BREAKING CHANGES

* the originRequest field diableChunkedEncoding is renamed to disableChunkedEncoding. Stored objects that set the misspelled key lose the value on the next apply, and manifests using it must be updated.

### Bug Fixes

* allow an ingress rule without a hostname ([#224](https://github.com/unmango/cloudflare-operator/issues/224)) ([893ca22](https://github.com/unmango/cloudflare-operator/commit/893ca22b8e1e637bafe627f4c99a4d4d81eb34a1)), closes [#218](https://github.com/unmango/cloudflare-operator/issues/218)
* correct DisableChunkedEncoding json tag spelling ([#226](https://github.com/unmango/cloudflare-operator/issues/226)) ([66fced3](https://github.com/unmango/cloudflare-operator/commit/66fced3018beff99ab3bfc0f25b8bc5c72e7b524)), closes [#207](https://github.com/unmango/cloudflare-operator/issues/207)
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.33.0 ([#220](https://github.com/unmango/cloudflare-operator/issues/220)) ([e62a5fd](https://github.com/unmango/cloudflare-operator/commit/e62a5fd6fe0c9d4f1270780f1742daa632bb885f))
* **deps:** update module github.com/onsi/gomega to v1.43.1 ([#219](https://github.com/unmango/cloudflare-operator/issues/219)) ([d34d42e](https://github.com/unmango/cloudflare-operator/commit/d34d42ef35e378b7224dcbaffd8fd8b223f53bc2))
* reconcile Cloudflared when its referenced tunnel changes ([#225](https://github.com/unmango/cloudflare-operator/issues/225)) ([f5537ec](https://github.com/unmango/cloudflare-operator/commit/f5537ecb85929fd1aa3ede74ba32271e793920f8))

## [0.1.1](https://github.com/unmango/cloudflare-operator/compare/v0.1.0...v0.1.1) (2026-09-14)


### Bug Fixes

* adopt an existing DNS record instead of creating a duplicate ([#212](https://github.com/unmango/cloudflare-operator/issues/212)) ([22a5a98](https://github.com/unmango/cloudflare-operator/commit/22a5a98deff8158d257bd11a1a114b6104885428)), closes [#195](https://github.com/unmango/cloudflare-operator/issues/195)
* adopt an owned cloudflared app when its Kind was never recorded ([#210](https://github.com/unmango/cloudflare-operator/issues/210)) ([c79eaf5](https://github.com/unmango/cloudflare-operator/commit/c79eaf56dd35eb73f90a2fe9b9ae6d250f507a3d)), closes [#194](https://github.com/unmango/cloudflare-operator/issues/194)
* make originRequest.caPool optional ([#208](https://github.com/unmango/cloudflare-operator/issues/208)) ([8063897](https://github.com/unmango/cloudflare-operator/commit/80638976cde7d1e550fc2dacaa27d918ce39571d)), closes [#198](https://github.com/unmango/cloudflare-operator/issues/198)
* mount user volumes into the cloudflared container ([#209](https://github.com/unmango/cloudflare-operator/issues/209)) ([37b6ba3](https://github.com/unmango/cloudflare-operator/commit/37b6ba3e10c60e4ee967cfb7f9dfd48269f32637))
* recreate a DnsRecord whose record was deleted upstream ([#211](https://github.com/unmango/cloudflare-operator/issues/211)) ([4b768ec](https://github.com/unmango/cloudflare-operator/commit/4b768ecb11ddeaaa54479dd989170207a8be5fbe)), closes [#196](https://github.com/unmango/cloudflare-operator/issues/196)

## [0.1.0](https://github.com/unmango/cloudflare-operator/compare/v0.0.4...v0.1.0) (2026-09-13)


### Features

* housekeeping ([#166](https://github.com/unmango/cloudflare-operator/issues/166)) ([35873a8](https://github.com/unmango/cloudflare-operator/commit/35873a8701e9c3f0e64b54e09a3fca048c0fc351))
* publish the image again on tag ([#179](https://github.com/unmango/cloudflare-operator/issues/179)) ([8542bc9](https://github.com/unmango/cloudflare-operator/commit/8542bc99b5c62f9cac6554c57a573a1d6e99a538))
* ship a Helm chart again ([#168](https://github.com/unmango/cloudflare-operator/issues/168)) ([bfbceb7](https://github.com/unmango/cloudflare-operator/commit/bfbceb7ee37dc5fc483c6921739f66670130d992))


### Bug Fixes

* adopt existing tunnel when create returns 409 ([#204](https://github.com/unmango/cloudflare-operator/issues/204)) ([1abc7f0](https://github.com/unmango/cloudflare-operator/commit/1abc7f0f89728c6b276f8ff47d0fb7cf46ed6152)), closes [#203](https://github.com/unmango/cloudflare-operator/issues/203)
* **controller:** add nil check for reader before resolving tunnel secret ([a554820](https://github.com/unmango/cloudflare-operator/commit/a554820de22ebb2d9860bcbc563d52243aa9743e))
* only push tunnel config to remotely managed tunnels ([#192](https://github.com/unmango/cloudflare-operator/issues/192)) ([1748fde](https://github.com/unmango/cloudflare-operator/commit/1748fde882511acc191a8786ede376c77dedcf89))
* rename binary from cmd to manager to match config/manager expectation ([35873a8](https://github.com/unmango/cloudflare-operator/commit/35873a8701e9c3f0e64b54e09a3fca048c0fc351))
* send spec.tunnelSecret to the Cloudflare API ([#191](https://github.com/unmango/cloudflare-operator/issues/191)) ([a554820](https://github.com/unmango/cloudflare-operator/commit/a554820de22ebb2d9860bcbc563d52243aa9743e))
* surface reconcile failures instead of reporting success ([#193](https://github.com/unmango/cloudflare-operator/issues/193)) ([7b2c34e](https://github.com/unmango/cloudflare-operator/commit/7b2c34e582533ebe47d4998f95e013ab0d17cfbc))
* use the resource name consistently for unnamed tunnels ([#190](https://github.com/unmango/cloudflare-operator/issues/190)) ([f60ef57](https://github.com/unmango/cloudflare-operator/commit/f60ef571b672c91ece3cd7ae02654571e8faff43))
