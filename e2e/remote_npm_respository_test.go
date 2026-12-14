package e2e_test

import (
	"fmt"
	"net/url"
	"os"
	"path"
	"strings"

	v1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	rtServices "github.com/jfrog/jfrog-client-go/artifactory/services"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/myorg/provider-jfrogartifactory/apis/repository/v1alpha1"
)

var _ = Describe("RemoteNpmRepository", func() {
	var localRepoName string
	var localRepoURL string
	BeforeEach(func(ctx SpecContext) {
		localRepoName = fmt.Sprintf("test-local-npm-repo-%d-%d", GinkgoRandomSeed(), GinkgoParallelProcess())
		By("Creating a local Npm repository resource in Kubernetes")
		err := k8sClient.Create(ctx, &v1alpha1.LocalNpmRepository{
			ObjectMeta: metav1.ObjectMeta{
				Name: localRepoName,
			},
			Spec: v1alpha1.LocalNpmRepositorySpec{
				ForProvider: v1alpha1.LocalNpmRepositoryParameters{
					Description: ptr.To("Test Local Npm Repository"),
				},
				ClusterManagedResourceSpec: v1.ClusterManagedResourceSpec{
					ProviderConfigReference: &v1.Reference{
						Name: "my-artifactory-providerconfig-write",
					},
				},
			},
		})
		Expect(err).NotTo(HaveOccurred())

		u, err := url.Parse(os.Getenv("WRITE_URL"))
		Expect(err).NotTo(HaveOccurred())
		u.Path = path.Join(u.Path, "artifactory", localRepoName)
		localRepoURL = u.String()

		By("Waiting for the local repository to be ready in Kubernetes")
		Eventually(func() bool {
			repo := &v1alpha1.LocalNpmRepository{}
			err := k8sClient.Get(ctx, client.ObjectKey{Name: localRepoName}, repo)
			Expect(err).NotTo(HaveOccurred())
			return repo.Status.GetCondition(v1.TypeReady).Status == corev1.ConditionTrue &&
				repo.Status.GetCondition(v1.TypeSynced).Status == corev1.ConditionTrue
		}, "2m", "5s").Should(BeTrue())

		// Test for actual resource existence
		By("Verifying the repository exists in Artifactory")
		repoDetails := rtServices.RepositoryDetails{}
		err = rtWriteClient.GetRepository(localRepoName, &repoDetails)
		Expect(err).NotTo(HaveOccurred())
		Expect(repoDetails.Key).To(Equal(localRepoName))
		Expect(repoDetails.Description).To(Equal("Test Local Npm Repository"))
		Expect(repoDetails.GetRepoType()).To(Equal("local"))
		Expect(repoDetails.PackageType).To(Equal("npm"))

	})

	AfterEach(func(ctx SpecContext) {
		By("Deleting the local repository resource from Kubernetes")
		err := k8sClient.Delete(ctx, &v1alpha1.LocalNpmRepository{
			ObjectMeta: metav1.ObjectMeta{
				Name: localRepoName,
			},
		})
		Expect(err).NotTo(HaveOccurred())

		By("Waiting for the local repository resource to be deleted")
		Eventually(func() bool {
			repo := &v1alpha1.LocalNpmRepository{}
			err := k8sClient.Get(ctx, client.ObjectKey{Name: localRepoName}, repo)
			return errors.IsNotFound(err)
		}, "2m", "5s").Should(BeTrue())

		// Test actual repository to be deleted
		By("Verifying the repository does not exist in Artifactory")
		repoDetails := rtServices.RepositoryDetails{}
		err = rtWriteClient.GetRepository(localRepoName, &repoDetails)
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("400"))
		Expect(err.Error()).To(ContainSubstring("Bad Request"))
	})

	When("a new npm remote repository is created with valid remote artifactory instance creds and pointing to a valid local repo in remote instance", func() {
		It("should exist in Artifactory", func(ctx SpecContext) {
			By("Creating a remote repository resource in Kubernetes")
			repoName := fmt.Sprintf("test-remote-npm-repo-%d-%d", GinkgoRandomSeed(), GinkgoParallelProcess())
			err := k8sClient.Create(ctx, &v1alpha1.RemoteNpmRepository{
				ObjectMeta: metav1.ObjectMeta{
					Name: repoName,
				},
				Spec: v1alpha1.RemoteNpmRepositorySpec{
					ForProvider: v1alpha1.RemoteNpmRepositoryParameters{
						Description: ptr.To("Test Remote Npm Repository"),
						URL:         ptr.To(localRepoURL),
						ContentSynchronisation: []v1alpha1.RemoteNpmRepositoryContentSynchronisationParameters{
							{
								Enabled:                      ptr.To(true),
								PropertiesEnabled:            ptr.To(true),
								SourceOriginAbsenceDetection: ptr.To(true),
								StatisticsEnabled:            ptr.To(true),
							},
						},
						Username: ptr.To(os.Getenv("WRITE_CREDENTIAL_USER")),
						PasswordSecretRef: &v1.SecretKeySelector{
							Key: "passwords",
							SecretReference: v1.SecretReference{
								Name:      "secretremote",
								Namespace: "default",
							},
						},
					},
					ClusterManagedResourceSpec: v1.ClusterManagedResourceSpec{
						ProviderConfigReference: &v1.Reference{
							Name: "my-artifactory-providerconfig-read",
						},
					},
				},
			})
			Expect(err).NotTo(HaveOccurred())

			DeferCleanup(func(ctx SpecContext) {
				By("Deleting the remote repository resource from Kubernetes")
				err := k8sClient.Delete(ctx, &v1alpha1.RemoteNpmRepository{
					ObjectMeta: metav1.ObjectMeta{
						Name: repoName,
					},
				})
				Expect(err).NotTo(HaveOccurred())

				By("Waiting for the remote repository resource to be deleted")
				Eventually(func() bool {
					repo := &v1alpha1.RemoteNpmRepository{}
					err := k8sClient.Get(ctx, client.ObjectKey{Name: repoName}, repo)
					return errors.IsNotFound(err)
				}, "2m", "5s").Should(BeTrue())

				By("Verifying remote repository does not exist in Artifactory")
				repoDetails := rtServices.RepositoryDetails{}
				err = rtReadClient.GetRepository(repoName, &repoDetails)
				Expect(err).To(HaveOccurred())
				Expect(err.Error()).To(ContainSubstring("400"))
				Expect(err.Error()).To(ContainSubstring("Bad Request"))
			})

			By("Waiting for the remote repository to be ready in Kubernetes")
			Eventually(func() bool {
				repo := &v1alpha1.RemoteNpmRepository{}
				err := k8sClient.Get(ctx, client.ObjectKey{Name: repoName}, repo)
				Expect(err).NotTo(HaveOccurred())
				return repo.Status.GetCondition(v1.TypeReady).Status == corev1.ConditionTrue &&
					repo.Status.GetCondition(v1.TypeSynced).Status == corev1.ConditionTrue
			}, "2m", "5s").Should(BeTrue())

			By("Verifying the repository exists in Artifactory")
			repoDetails := rtServices.RepositoryDetails{}
			err = rtReadClient.GetRepository(repoName, &repoDetails)
			Expect(err).NotTo(HaveOccurred())
			Expect(repoDetails.Key).To(Equal(repoName))
			Expect(repoDetails.Description).To(Equal("Test Remote Npm Repository"))
			Expect(repoDetails.GetRepoType()).To(Equal("remote"))
			Expect(repoDetails.PackageType).To(Equal("npm"))
		})
	})

	When("a new npm remote repository is created with invalid creds for remote artifactory instance", func() {
		It("should not exist in Artifactory", func(ctx SpecContext) {
			By("Creating a remote repository resource with read ProviderConfig in Kubernetes")
			repoName := fmt.Sprintf("test-remote-npm-repo-%d-%d", GinkgoRandomSeed(), GinkgoParallelProcess())
			err := k8sClient.Create(ctx, &v1alpha1.RemoteNpmRepository{
				ObjectMeta: metav1.ObjectMeta{
					Name: repoName,
				},
				Spec: v1alpha1.RemoteNpmRepositorySpec{
					ForProvider: v1alpha1.RemoteNpmRepositoryParameters{
						Description: ptr.To("Test Remote Npm Repository"),
						URL:         ptr.To(localRepoURL),
						ContentSynchronisation: []v1alpha1.RemoteNpmRepositoryContentSynchronisationParameters{
							{
								Enabled:                      ptr.To(true),
								PropertiesEnabled:            ptr.To(true),
								SourceOriginAbsenceDetection: ptr.To(true),
								StatisticsEnabled:            ptr.To(true),
							},
						},
						Username: ptr.To(os.Getenv("WRITE_CREDENTIAL_USER")),
						PasswordSecretRef: &v1.SecretKeySelector{
							Key: "invalid-passwords",
							SecretReference: v1.SecretReference{
								Name:      "secretremote",
								Namespace: "default",
							},
						},
					},
					ClusterManagedResourceSpec: v1.ClusterManagedResourceSpec{
						ProviderConfigReference: &v1.Reference{
							Name: "my-artifactory-providerconfig-read",
						},
					},
				},
			})
			Expect(err).NotTo(HaveOccurred())

			DeferCleanup(func(ctx SpecContext) {
				By("Deleting the remote repository resource from Kubernetes")
				err := k8sClient.Delete(ctx, &v1alpha1.RemoteNpmRepository{
					ObjectMeta: metav1.ObjectMeta{
						Name: repoName,
					},
				})
				Expect(err).NotTo(HaveOccurred())

				By("Waiting for the remote repository resource to be deleted")
				Eventually(func() bool {
					repo := &v1alpha1.RemoteNpmRepository{}
					err := k8sClient.Get(ctx, client.ObjectKey{Name: repoName}, repo)
					return errors.IsNotFound(err)
				}, "2m", "5s").Should(BeTrue())

				By("Verifying remote repository does not exist in Artifactory")
				repoDetails := rtServices.RepositoryDetails{}
				err = rtReadClient.GetRepository(repoName, &repoDetails)
				Expect(err).To(HaveOccurred())
				Expect(err.Error()).To(ContainSubstring("400"))
				Expect(err.Error()).To(ContainSubstring("Bad Request"))
			})

			By("Waiting for the remote repository to fail in Kubernetes")
			Eventually(func() bool {
				repo := &v1alpha1.RemoteNpmRepository{}
				err := k8sClient.Get(ctx, client.ObjectKey{Name: repoName}, repo)
				Expect(err).NotTo(HaveOccurred())
				return repo.Status.GetCondition(v1.TypeReady).Status == corev1.ConditionFalse &&
					repo.Status.GetCondition(v1.TypeSynced).Status == corev1.ConditionFalse &&
					strings.Contains(repo.Status.GetCondition(v1.TypeSynced).Message,
						"Upstream repository credentials or user permissions insufficient")
			}, "2m", "5s").Should(BeTrue())

			By("Verifying the repository does not exist in Artifactory")
			repoDetails := rtServices.RepositoryDetails{}
			err = rtReadClient.GetRepository(repoName, &repoDetails)
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("400"))
			Expect(err.Error()).To(ContainSubstring("Bad Request"))
		})
	})

	When("a new npm remote repository is created pointing to an invalid local repo in the remote instance", func() {
		It("should not exist in Artifactory", func(ctx SpecContext) {
			By("Creating a remote repository resource in Kubernetes")
			repoName := fmt.Sprintf("test-remote-npm-repo-%d-%d", GinkgoRandomSeed(), GinkgoParallelProcess())
			err := k8sClient.Create(ctx, &v1alpha1.RemoteNpmRepository{
				ObjectMeta: metav1.ObjectMeta{
					Name: repoName,
				},
				Spec: v1alpha1.RemoteNpmRepositorySpec{
					ForProvider: v1alpha1.RemoteNpmRepositoryParameters{
						Description: ptr.To("Test Remote Npm Repository"),
						URL:         ptr.To(localRepoURL + "-invalid"),
						ContentSynchronisation: []v1alpha1.RemoteNpmRepositoryContentSynchronisationParameters{
							{
								Enabled:                      ptr.To(true),
								PropertiesEnabled:            ptr.To(true),
								SourceOriginAbsenceDetection: ptr.To(true),
								StatisticsEnabled:            ptr.To(true),
							},
						},
						Username: ptr.To(os.Getenv("WRITE_CREDENTIAL_USER")),
						PasswordSecretRef: &v1.SecretKeySelector{
							Key: "passwords",
							SecretReference: v1.SecretReference{
								Name:      "secretremote",
								Namespace: "default",
							},
						},
					},
					ClusterManagedResourceSpec: v1.ClusterManagedResourceSpec{
						ProviderConfigReference: &v1.Reference{
							Name: "my-artifactory-providerconfig-read",
						},
					},
				},
			})
			Expect(err).NotTo(HaveOccurred())

			DeferCleanup(func(ctx SpecContext) {
				By("Deleting the remote repository resource from Kubernetes")
				err := k8sClient.Delete(ctx, &v1alpha1.RemoteNpmRepository{
					ObjectMeta: metav1.ObjectMeta{
						Name: repoName,
					},
				})
				Expect(err).NotTo(HaveOccurred())

				By("Waiting for the remote repository resource to be deleted")
				Eventually(func() bool {
					repo := &v1alpha1.RemoteNpmRepository{}
					err := k8sClient.Get(ctx, client.ObjectKey{Name: repoName}, repo)
					return errors.IsNotFound(err)
				}, "2m", "5s").Should(BeTrue())

				By("Verifying remote repository does not exist in Artifactory")
				repoDetails := rtServices.RepositoryDetails{}
				err = rtReadClient.GetRepository(repoName, &repoDetails)
				Expect(err).To(HaveOccurred())
				Expect(err.Error()).To(ContainSubstring("400"))
				Expect(err.Error()).To(ContainSubstring("Bad Request"))
			})

			By("Waiting for the remote repository to fail in Kubernetes")
			Eventually(func() bool {
				repo := &v1alpha1.RemoteNpmRepository{}
				err := k8sClient.Get(ctx, client.ObjectKey{Name: repoName}, repo)
				Expect(err).NotTo(HaveOccurred())
				return repo.Status.GetCondition(v1.TypeReady).Status == corev1.ConditionFalse &&
					repo.Status.GetCondition(v1.TypeSynced).Status == corev1.ConditionFalse &&
					strings.Contains(repo.Status.GetCondition(v1.TypeSynced).Message,
						"Upstream repository not found or not accessible")
			}, "2m", "5s").Should(BeTrue())

			By("Verifying the repository does not exist in Artifactory")
			repoDetails := rtServices.RepositoryDetails{}
			err = rtReadClient.GetRepository(repoName, &repoDetails)
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("400"))
			Expect(err.Error()).To(ContainSubstring("Bad Request"))
		})
	})

})
