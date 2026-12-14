// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	artifactorygroup "github.com/myorg/provider-jfrogartifactory/internal/controller/group/artifactorygroup"
	providerconfig "github.com/myorg/provider-jfrogartifactory/internal/controller/providerconfig"
	genericrepository "github.com/myorg/provider-jfrogartifactory/internal/controller/repository/genericrepository"
	localmavenrepository "github.com/myorg/provider-jfrogartifactory/internal/controller/repository/localmavenrepository"
	localnpmrepository "github.com/myorg/provider-jfrogartifactory/internal/controller/repository/localnpmrepository"
	remotemavenrepository "github.com/myorg/provider-jfrogartifactory/internal/controller/repository/remotemavenrepository"
	remotenpmrepository "github.com/myorg/provider-jfrogartifactory/internal/controller/repository/remotenpmrepository"
	virtualmavenrepository "github.com/myorg/provider-jfrogartifactory/internal/controller/repository/virtualmavenrepository"
	virtualnpmrepository "github.com/myorg/provider-jfrogartifactory/internal/controller/repository/virtualnpmrepository"
	artifactoryuser "github.com/myorg/provider-jfrogartifactory/internal/controller/user/artifactoryuser"
)

// Setup creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		artifactorygroup.Setup,
		providerconfig.Setup,
		genericrepository.Setup,
		localmavenrepository.Setup,
		localnpmrepository.Setup,
		remotemavenrepository.Setup,
		remotenpmrepository.Setup,
		virtualmavenrepository.Setup,
		virtualnpmrepository.Setup,
		artifactoryuser.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		artifactorygroup.SetupGated,
		providerconfig.SetupGated,
		genericrepository.SetupGated,
		localmavenrepository.SetupGated,
		localnpmrepository.SetupGated,
		remotemavenrepository.SetupGated,
		remotenpmrepository.SetupGated,
		virtualmavenrepository.SetupGated,
		virtualnpmrepository.SetupGated,
		artifactoryuser.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		artifactorygroup.SetupWebhookWithManager,
		providerconfig.SetupWebhookWithManager,
		genericrepository.SetupWebhookWithManager,
		localmavenrepository.SetupWebhookWithManager,
		localnpmrepository.SetupWebhookWithManager,
		remotemavenrepository.SetupWebhookWithManager,
		remotenpmrepository.SetupWebhookWithManager,
		virtualmavenrepository.SetupWebhookWithManager,
		virtualnpmrepository.SetupWebhookWithManager,
		artifactoryuser.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
