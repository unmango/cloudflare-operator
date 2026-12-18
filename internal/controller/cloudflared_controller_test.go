/*
Copyright 2026 unmango.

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

package controller

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/cloudflare/cloudflare-go/v7"
	"github.com/cloudflare/cloudflare-go/v7/zero_trust"
	"github.com/unmango/cloudflare-operator/internal/testing"
	"go.uber.org/mock/gomock"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	cfv1alpha1 "github.com/unmango/cloudflare-operator/api/v1alpha1"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var _ = Describe("Cloudflared Controller", func() {
	Context("When reconciling a resource", func() {
		const (
			resourceName = "test-resource"
			tunnelId     = "test-tunnel-id"
			accountId    = "test-account-id"
			token        = "test-token"
		)

		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: testNamespace,
		}
		cloudflared := &cfv1alpha1.Cloudflared{}

		expectedLabels := map[string]string{
			"app.kubernetes.io/name":       "cloudflare-operator",
			"app.kubernetes.io/managed-by": "CloudflaredController",
			"app.kubernetes.io/version":    "latest",
		}

		var cfmock *testing.MockClient

		reconcileOnce := func() reconcile.Result {
			GinkgoHelper()
			result, err := (&CloudflaredReconciler{
				Client:     k8sClient,
				Scheme:     k8sClient.Scheme(),
				Cloudflare: cfmock,
			}).Reconcile(ctx, reconcile.Request{NamespacedName: typeNamespacedName})
			Expect(err).NotTo(HaveOccurred())
			return result
		}

		// Fetches the DaemonSet the controller is expected to have created.
		daemonSet := func() *appsv1.DaemonSet {
			GinkgoHelper()
			resource := &appsv1.DaemonSet{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, resource)).To(Succeed())
			return resource
		}

		// Fetches the named container out of a pod template.
		containerNamed := func(template corev1.PodTemplateSpec, name string) *corev1.Container {
			GinkgoHelper()
			container := &corev1.Container{}
			Expect(template.Spec.Containers).To(ContainElement(HaveField("Name", name), container))
			return container
		}

		observed := func() *cfv1alpha1.Cloudflared {
			GinkgoHelper()
			resource := &cfv1alpha1.Cloudflared{}
			Expect(k8sClient.Get(ctx, typeNamespacedName, resource)).To(Succeed())
			return resource
		}

		BeforeEach(func() {
			cfmock = testing.NewMockClient(gomock.NewController(GinkgoT()))

			cloudflared = &cfv1alpha1.Cloudflared{
				ObjectMeta: metav1.ObjectMeta{
					Name:      resourceName,
					Namespace: testNamespace,
				},
			}
		})

		AfterEach(func() {
			for _, obj := range []client.Object{
				&cfv1alpha1.Cloudflared{},
				&cfv1alpha1.CloudflareTunnel{},
				&appsv1.DaemonSet{},
				&appsv1.Deployment{},
			} {
				deleteIfExists(ctx, typeNamespacedName, obj)
			}
		})

		Context("and the resource is created", func() {
			BeforeEach(func() {
				By("Creating the custom resource for the Kind Cloudflared")
				Expect(k8sClient.Create(ctx, cloudflared)).To(Succeed())
				reconcileOnce()
			})

			It("should default to a DaemonSet running the latest tag", func() {
				resource := observed()
				Expect(resource.Spec.Kind).To(Equal(cfv1alpha1.DaemonSetCloudflaredKind))
				Expect(resource.Spec.Version).To(Equal("latest"))
			})

			It("should update the Cloudflared status", func() {
				Expect(observed().Status.Kind).To(Equal(ptr.To(cfv1alpha1.DaemonSetCloudflaredKind)))
			})

			It("should create a selector that matches pod labels", func() {
				resource := daemonSet()
				Expect(resource.Spec.Selector.MatchLabels).To(Equal(expectedLabels))
				Expect(resource.Spec.Template.Labels).To(Equal(expectedLabels))
			})

			It("should add an owner reference", func() {
				owner := &metav1.OwnerReference{}
				Expect(daemonSet().OwnerReferences).To(ContainElement(
					HaveField("Name", resourceName), owner,
				))
				Expect(owner.APIVersion).To(Equal("cloudflare.unmango.dev/v1alpha1"))
				Expect(owner.Kind).To(Equal("Cloudflared"))
				Expect(owner.Controller).To(Equal(new(true)))
				Expect(owner.BlockOwnerDeletion).To(Equal(new(true)))
			})

			It("should run a hello world tunnel by default", func() {
				container := containerNamed(daemonSet().Spec.Template, cloudflaredContainerName)

				Expect(container.Image).To(Equal("docker.io/cloudflare/cloudflared:latest"))
				Expect(container.Command).To(HaveExactElements(
					"cloudflared", "tunnel", "--no-autoupdate", "--metrics", "0.0.0.0:2000",
				))
				Expect(container.Args).To(HaveExactElements("--hello-world"))

				probe := container.LivenessProbe
				Expect(probe.HTTPGet).To(Equal(&corev1.HTTPGetAction{
					Path:   "/ready",
					Port:   intstr.FromInt(2000),
					Scheme: "HTTP",
				}))
				Expect(probe.FailureThreshold).To(Equal(int32(1)))
				Expect(probe.InitialDelaySeconds).To(Equal(int32(10)))
				Expect(probe.PeriodSeconds).To(Equal(int32(10)))
			})

			Context("and the Kind is changed to Deployment", func() {
				var result reconcile.Result

				BeforeEach(func() {
					By("Switching the Kind to Deployment")
					Expect(k8sClient.Get(ctx, typeNamespacedName, cloudflared)).To(Succeed())
					cloudflared.Spec.Kind = cfv1alpha1.DeploymentCloudflaredKind
					Expect(k8sClient.Update(ctx, cloudflared)).To(Succeed())

					// The first pass deletes the DaemonSet and requeues; the
					// second observes it gone and clears the status.
					result = reconcileOnce()
					reconcileOnce()
				})

				It("should delete the DaemonSet", func() {
					err := k8sClient.Get(ctx, typeNamespacedName, &appsv1.DaemonSet{})
					Expect(err).To(MatchError(`daemonsets.apps "test-resource" not found`))
				})

				It("should clear the Kind status", func() {
					Expect(observed().Status.Kind).To(BeNil())
				})

				It("should requeue reconciliation", func() {
					Expect(result.RequeueAfter).To(Equal(5 * time.Second))
				})
			})

			// A status patch that fails after the create leaves the app in place
			// with no Kind recorded.
			Context("and the Kind status was never recorded", func() {
				BeforeEach(func() {
					resource := observed()
					resource.Status.Kind = nil
					Expect(k8sClient.Status().Update(ctx, resource)).To(Succeed())
				})

				It("should adopt the owned DaemonSet and record the Kind", func() {
					reconcileOnce()

					Expect(observed().Status.Kind).To(Equal(ptr.To(cfv1alpha1.DaemonSetCloudflaredKind)))
				})

				It("should refuse a DaemonSet it does not own", func() {
					app := daemonSet()
					app.OwnerReferences = nil
					Expect(k8sClient.Update(ctx, app)).To(Succeed())

					_, err := (&CloudflaredReconciler{
						Client:     k8sClient,
						Scheme:     k8sClient.Scheme(),
						Cloudflare: cfmock,
					}).Reconcile(ctx, reconcile.Request{NamespacedName: typeNamespacedName})
					Expect(err).To(MatchError(ContainSubstring("not owned")))
					Expect(observed().Status.Kind).To(BeNil())
				})
			})
		})

		Context("and a pod template is configured", func() {
			const (
				expectedImage     = "something/not/cloudflared:v0.0.69"
				expectedContainer = "container-name"
			)

			BeforeEach(func() {
				cloudflared.Spec.Template = &corev1.PodTemplateSpec{
					ObjectMeta: metav1.ObjectMeta{Labels: expectedLabels},
					Spec: corev1.PodSpec{
						Containers: []corev1.Container{{
							Name:  expectedContainer,
							Image: expectedImage,
						}},
					},
				}
			})

			Context("and the resource is created", func() {
				BeforeEach(func() {
					Expect(k8sClient.Create(ctx, cloudflared)).To(Succeed())
					reconcileOnce()
				})

				It("should keep the supplied container alongside cloudflared", func() {
					template := daemonSet().Spec.Template

					Expect(template.Labels).To(Equal(expectedLabels))
					Expect(containerNamed(template, cloudflaredContainerName)).NotTo(BeNil())
					Expect(containerNamed(template, expectedContainer).Image).To(Equal(expectedImage))
				})
			})

			Context("and the cloudflared image is overridden", func() {
				BeforeEach(func() {
					cloudflared.Spec.Template.Spec.Containers = []corev1.Container{{
						Name:  cloudflaredContainerName,
						Image: expectedImage,
					}}
					Expect(k8sClient.Create(ctx, cloudflared)).To(Succeed())
					reconcileOnce()
				})

				It("should use the supplied image and keep the command", func() {
					container := containerNamed(daemonSet().Spec.Template, cloudflaredContainerName)
					Expect(container.Image).To(Equal(expectedImage))
					Expect(container.Command).NotTo(BeEmpty())
				})

				It("should take the version label from the image tag", func() {
					Expect(daemonSet().Spec.Selector.MatchLabels).To(SatisfyAll(
						HaveKeyWithValue("app.kubernetes.io/name", "cloudflare-operator"),
						HaveKeyWithValue("app.kubernetes.io/managed-by", "CloudflaredController"),
						HaveKeyWithValue("app.kubernetes.io/version", "0.0.69"),
					))
				})
			})

			Context("and cloudflared's resources are set", func() {
				resources := corev1.ResourceRequirements{
					Requests: corev1.ResourceList{
						corev1.ResourceCPU:    resource.MustParse("10m"),
						corev1.ResourceMemory: resource.MustParse("64Mi"),
					},
					Limits: corev1.ResourceList{
						corev1.ResourceMemory: resource.MustParse("128Mi"),
					},
				}

				BeforeEach(func() {
					cloudflared.Spec.Template.Spec.Containers = []corev1.Container{{
						Name:      cloudflaredContainerName,
						Resources: resources,
					}}
					Expect(k8sClient.Create(ctx, cloudflared)).To(Succeed())
					reconcileOnce()
				})

				It("should give cloudflared those resources", func() {
					container := containerNamed(daemonSet().Spec.Template, cloudflaredContainerName)
					Expect(container.Resources.Requests).To(HaveKeyWithValue(corev1.ResourceCPU, resources.Requests[corev1.ResourceCPU]))
					Expect(container.Resources.Requests).To(HaveKeyWithValue(corev1.ResourceMemory, resources.Requests[corev1.ResourceMemory]))
					Expect(container.Resources.Limits).To(HaveKeyWithValue(corev1.ResourceMemory, resources.Limits[corev1.ResourceMemory]))
				})
			})

			Context("and a volume is mounted into cloudflared", func() {
				caMount := corev1.VolumeMount{Name: "ca", MountPath: "/etc/ca", ReadOnly: true}

				BeforeEach(func() {
					cloudflared.Spec.Template.Spec.Volumes = []corev1.Volume{{
						Name: "ca",
						VolumeSource: corev1.VolumeSource{
							ConfigMap: &corev1.ConfigMapVolumeSource{
								LocalObjectReference: corev1.LocalObjectReference{Name: "kube-root-ca.crt"},
							},
						},
					}}
					cloudflared.Spec.Template.Spec.Containers = []corev1.Container{{
						Name:         cloudflaredContainerName,
						VolumeMounts: []corev1.VolumeMount{caMount},
					}}
					Expect(k8sClient.Create(ctx, cloudflared)).To(Succeed())
					reconcileOnce()
				})

				It("should keep the volume and its mount", func() {
					template := daemonSet().Spec.Template
					Expect(template.Spec.Volumes).To(ContainElement(HaveField("Name", "ca")))

					container := containerNamed(template, cloudflaredContainerName)
					Expect(container.VolumeMounts).To(HaveExactElements(caMount))
				})
			})

			Context("and a volume is mounted over the config from valueFrom", func() {
				configMount := corev1.VolumeMount{Name: configVolumeName, MountPath: "/etc/cloudflared"}

				BeforeEach(func() {
					cloudflared.Spec.Config = &cfv1alpha1.CloudflaredConfig{
						ValueFrom: &cfv1alpha1.CloudflaredConfigReference{
							SecretKeyRef: &corev1.SecretKeySelector{
								LocalObjectReference: corev1.LocalObjectReference{Name: "cloudflared-config"},
								Key:                  "config.yml",
							},
						},
					}
					cloudflared.Spec.Template.Spec.Volumes = []corev1.Volume{{
						Name:         "user-config",
						VolumeSource: corev1.VolumeSource{EmptyDir: &corev1.EmptyDirVolumeSource{}},
					}}
					cloudflared.Spec.Template.Spec.Containers = []corev1.Container{{
						Name: cloudflaredContainerName,
						VolumeMounts: []corev1.VolumeMount{{
							Name:      "user-config",
							MountPath: "/etc/cloudflared",
						}},
					}}
					Expect(k8sClient.Create(ctx, cloudflared)).To(Succeed())
					reconcileOnce()
				})

				It("should keep only the generated config mount", func() {
					container := containerNamed(daemonSet().Spec.Template, cloudflaredContainerName)
					Expect(container.VolumeMounts).To(HaveExactElements(configMount))
				})
			})
		})

		Context("and inline config is provided", func() {
			BeforeEach(func() {
				cloudflared.Spec.Config = &cfv1alpha1.CloudflaredConfig{
					CloudflaredConfigInline: cfv1alpha1.CloudflaredConfigInline{
						TunnelId:  ptr.To(tunnelId),
						AccountId: ptr.To(accountId),
					},
				}
				Expect(k8sClient.Create(ctx, cloudflared)).To(Succeed())

				cfmock.EXPECT().
					GetTunnelToken(gomock.Eq(ctx), gomock.Eq(tunnelId), gomock.Eq(zero_trust.TunnelCloudflaredTokenGetParams{
						AccountID: cloudflare.F(accountId),
					})).
					Return(ptr.To(token), nil)

				reconcileOnce()
			})

			It("should run the given tunnel", func() {
				container := containerNamed(daemonSet().Spec.Template, cloudflaredContainerName)
				Expect(container.Env).To(ConsistOf(
					corev1.EnvVar{Name: "TUNNEL_TOKEN", Value: token},
				))
				Expect(container.Args).To(HaveExactElements("run", tunnelId))
			})

			It("should update the resource status", func() {
				Expect(observed().Status.TunnelId).To(Equal(ptr.To(tunnelId)))
			})
		})

		Context("and a tunnel reference is provided", func() {
			BeforeEach(func() {
				By("Creating a CloudflareTunnel with an observed id")
				tunnel := &cfv1alpha1.CloudflareTunnel{
					ObjectMeta: cloudflared.ObjectMeta,
					Spec: cfv1alpha1.CloudflareTunnelSpec{
						ConfigSource: cfv1alpha1.CloudflareCloudflareTunnelConfigSource,
					},
				}
				Expect(k8sClient.Create(ctx, tunnel)).To(Succeed())

				tunnel.Status = cfv1alpha1.CloudflareTunnelStatus{
					AccountTag: accountId,
					Id:         ptr.To(tunnelId),
				}
				Expect(k8sClient.Status().Update(ctx, tunnel)).To(Succeed())

				cloudflared.Spec.Config = &cfv1alpha1.CloudflaredConfig{
					TunnelRef: &cfv1alpha1.CloudflaredTunnelReference{
						Name: cloudflared.Name,
					},
				}
				Expect(k8sClient.Create(ctx, cloudflared)).To(Succeed())

				cfmock.EXPECT().
					GetTunnelToken(gomock.Eq(ctx), gomock.Eq(tunnelId), gomock.Eq(zero_trust.TunnelCloudflaredTokenGetParams{
						AccountID: cloudflare.F(accountId),
					})).
					Return(ptr.To(token), nil)

				reconcileOnce()
			})

			It("should run the referenced tunnel", func() {
				container := containerNamed(daemonSet().Spec.Template, cloudflaredContainerName)
				Expect(container.Env).To(ConsistOf(
					corev1.EnvVar{Name: "TUNNEL_TOKEN", Value: token},
				))
				Expect(container.Args).To(HaveExactElements("run", tunnelId))
			})

			It("should update the resource status", func() {
				Expect(observed().Status.TunnelId).To(Equal(ptr.To(tunnelId)))
			})
		})

		Context("and kind is Deployment", func() {
			BeforeEach(func() {
				cloudflared.Spec.Kind = cfv1alpha1.DeploymentCloudflaredKind
				By("Creating the custom resource for the Kind Cloudflared")
				Expect(k8sClient.Create(ctx, cloudflared)).To(Succeed())
				reconcileOnce()
			})

			deployment := func() *appsv1.Deployment {
				GinkgoHelper()
				resource := &appsv1.Deployment{}
				Expect(k8sClient.Get(ctx, typeNamespacedName, resource)).To(Succeed())
				return resource
			}

			It("should create a Deployment and record it in the status", func() {
				container := containerNamed(deployment().Spec.Template, cloudflaredContainerName)
				Expect(container.Image).To(Equal("docker.io/cloudflare/cloudflared:latest"))
				Expect(observed().Status.Kind).To(Equal(ptr.To(cfv1alpha1.DeploymentCloudflaredKind)))
			})

			// https://developers.cloudflare.com/cloudflare-one/connections/connect-networks/deployment-guides/kubernetes/#routing-with-cloudflare-tunnel
			It("should configure the pod and container security contexts", func() {
				template := deployment().Spec.Template

				pod := template.Spec.SecurityContext
				Expect(pod.RunAsNonRoot).To(Equal(new(true)))
				Expect(pod.SeccompProfile.Type).To(Equal(corev1.SeccompProfileTypeRuntimeDefault))
				Expect(pod.Sysctls).To(ConsistOf(corev1.Sysctl{
					Name:  "net.ipv4.ping_group_range",
					Value: "65532 65532",
				}))

				container := containerNamed(template, cloudflaredContainerName).SecurityContext
				Expect(container.RunAsNonRoot).To(Equal(new(true)))
				Expect(container.RunAsUser).To(Equal(ptr.To[int64](1001)))
				Expect(container.AllowPrivilegeEscalation).To(Equal(new(false)))
				Expect(container.Capabilities.Drop).To(ConsistOf(corev1.Capability("ALL")))
			})
		})
	})

	// The controller has to observe the referenced tunnel, not just its own
	// object, or a Cloudflared that reconciled before the tunnel had an id keeps
	// running --hello-world until the next resync.
	Context("When the referenced CloudflareTunnel changes", func() {
		const (
			resourceName = "test-watched-resource"
			tunnelId     = "test-watched-tunnel-id"
			accountId    = "test-watched-account-id"
			token        = "test-watched-token"
		)

		key := types.NamespacedName{
			Name:      resourceName,
			Namespace: testNamespace,
		}

		var (
			mgrCtx    context.Context
			mgrCancel context.CancelFunc
			mgrDone   chan struct{}
			tunnel    *cfv1alpha1.CloudflareTunnel
		)

		// Fetches the args of the cloudflared container in the owned DaemonSet.
		args := func() []string {
			resource := &appsv1.DaemonSet{}
			if err := k8sClient.Get(ctx, key, resource); err != nil {
				return nil
			}
			for _, ctr := range resource.Spec.Template.Spec.Containers {
				if ctr.Name == cloudflaredContainerName {
					return ctr.Args
				}
			}
			return nil
		}

		BeforeEach(func() {
			cfmock := testing.NewMockClient(gomock.NewController(GinkgoT()))
			cfmock.EXPECT().
				GetTunnelToken(gomock.Any(), gomock.Eq(tunnelId), gomock.Eq(zero_trust.TunnelCloudflaredTokenGetParams{
					AccountID: cloudflare.F(accountId),
				})).
				Return(ptr.To(token), nil).
				AnyTimes()

			By("Starting a manager running the Cloudflared controller")
			mgr, err := ctrl.NewManager(cfg, ctrl.Options{
				Scheme:  k8sClient.Scheme(),
				Metrics: metricsserver.Options{BindAddress: "0"},
			})
			Expect(err).NotTo(HaveOccurred())
			Expect((&CloudflaredReconciler{
				Client:     mgr.GetClient(),
				Scheme:     mgr.GetScheme(),
				Cloudflare: cfmock,
			}).SetupWithManager(mgr)).To(Succeed())

			mgrCtx, mgrCancel = context.WithCancel(ctx)
			mgrDone = make(chan struct{})
			go func() {
				defer GinkgoRecover()
				defer close(mgrDone)
				Expect(mgr.Start(mgrCtx)).To(Succeed())
			}()
			Expect(mgr.GetCache().WaitForCacheSync(mgrCtx)).To(BeTrue())

			By("Creating a CloudflareTunnel without an observed id")
			tunnel = &cfv1alpha1.CloudflareTunnel{
				ObjectMeta: metav1.ObjectMeta{
					Name:      resourceName,
					Namespace: testNamespace,
				},
				Spec: cfv1alpha1.CloudflareTunnelSpec{
					ConfigSource: cfv1alpha1.CloudflareCloudflareTunnelConfigSource,
				},
			}
			Expect(k8sClient.Create(ctx, tunnel)).To(Succeed())

			By("Creating a Cloudflared referencing it")
			Expect(k8sClient.Create(ctx, &cfv1alpha1.Cloudflared{
				ObjectMeta: metav1.ObjectMeta{
					Name:      resourceName,
					Namespace: testNamespace,
				},
				Spec: cfv1alpha1.CloudflaredSpec{
					Config: &cfv1alpha1.CloudflaredConfig{
						TunnelRef: &cfv1alpha1.CloudflaredTunnelReference{
							Name: resourceName,
						},
					},
				},
			})).To(Succeed())

			Eventually(args, 30*time.Second).Should(HaveExactElements("--hello-world"))
		})

		AfterEach(func() {
			mgrCancel()
			Eventually(mgrDone, 30*time.Second).Should(BeClosed())

			for _, obj := range []client.Object{
				&cfv1alpha1.Cloudflared{},
				&cfv1alpha1.CloudflareTunnel{},
				&appsv1.DaemonSet{},
				&appsv1.Deployment{},
			} {
				deleteIfExists(ctx, key, obj)
			}
		})

		It("should run the tunnel once its status reports an id", func() {
			By("Recording the tunnel id in the CloudflareTunnel status")
			Expect(k8sClient.Get(ctx, key, tunnel)).To(Succeed())
			tunnel.Status = cfv1alpha1.CloudflareTunnelStatus{
				AccountTag: accountId,
				Id:         ptr.To(tunnelId),
			}
			Expect(k8sClient.Status().Update(ctx, tunnel)).To(Succeed())

			Eventually(args, 30*time.Second).Should(HaveExactElements("run", tunnelId))
		})
	})
})
