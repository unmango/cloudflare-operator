package xds_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"google.golang.org/protobuf/encoding/protojson"

	bootstrapv3 "github.com/envoyproxy/go-control-plane/envoy/config/bootstrap/v3"
	clusterv3 "github.com/envoyproxy/go-control-plane/envoy/config/cluster/v3"
	httpv3 "github.com/envoyproxy/go-control-plane/envoy/extensions/upstreams/http/v3"

	"github.com/unmango/cloudflare-operator/internal/xds"
)

var _ = Describe("Bootstrap", func() {
	var bootstrap *bootstrapv3.Bootstrap

	BeforeEach(func() {
		out, err := xds.Bootstrap("default/web", "xds.example.svc", 18000)
		Expect(err).NotTo(HaveOccurred())

		bootstrap = &bootstrapv3.Bootstrap{}
		Expect(protojson.Unmarshal([]byte(out), bootstrap)).To(Succeed())
	})

	xdsCluster := func() *clusterv3.Cluster {
		GinkgoHelper()
		for _, c := range bootstrap.GetStaticResources().GetClusters() {
			if c.GetName() == "xds" {
				return c
			}
		}
		Fail("no xds cluster")

		return nil
	}

	It("should point Envoy at the xDS server under its node id", func() {
		Expect(bootstrap.GetNode().GetId()).To(Equal("default/web"))

		addr := xdsCluster().GetLoadAssignment().GetEndpoints()[0].GetLbEndpoints()[0].GetEndpoint().GetAddress().GetSocketAddress()
		Expect(addr.GetAddress()).To(Equal("xds.example.svc"))
		Expect(addr.GetPortValue()).To(Equal(uint32(18000)))
	})

	It("should probe the xDS connection so Envoy notices a dead server", func() {
		tcp := xdsCluster().GetUpstreamConnectionOptions().GetTcpKeepalive()
		Expect(tcp.GetKeepaliveTime().GetValue()).To(BeNumerically(">", 0))
		Expect(tcp.GetKeepaliveInterval().GetValue()).To(BeNumerically(">", 0))
		Expect(tcp.GetKeepaliveProbes().GetValue()).To(BeNumerically(">", 0))

		options := &httpv3.HttpProtocolOptions{}
		Expect(xdsCluster().GetTypedExtensionProtocolOptions()["envoy.extensions.upstreams.http.v3.HttpProtocolOptions"].UnmarshalTo(options)).To(Succeed())
		ping := options.GetExplicitHttpConfig().GetHttp2ProtocolOptions().GetConnectionKeepalive()
		Expect(ping.GetTimeout().AsDuration()).To(BeNumerically(">", 0))
		// A shorter interval would earn a GOAWAY too_many_pings from the server.
		Expect(ping.GetInterval().AsDuration()).To(BeNumerically(">=", xds.KeepaliveMinTime))
	})
})

var _ = Describe("ParseAddress", func() {
	It("should split host and port", func() {
		addr, err := xds.ParseAddress("xds.example.svc:18000")
		Expect(err).NotTo(HaveOccurred())
		Expect(addr).To(Equal(xds.Address{Host: "xds.example.svc", Port: 18000}))
		Expect(addr.String()).To(Equal("xds.example.svc:18000"))
	})

	It("should reject a missing port", func() {
		_, err := xds.ParseAddress("xds.example.svc")
		Expect(err).To(HaveOccurred())
	})
})
