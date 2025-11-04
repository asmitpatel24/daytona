// Copyright 2025 Daytona Platforms Inc.
// SPDX-License-Identifier: AGPL-3.0

package services

import (
	"context"

	apiclient "github.com/daytonaio/apiclient"
	runnerapiclient "github.com/daytonaio/runner/pkg/apiclient"
	"github.com/daytonaio/runner/pkg/cache"

	"github.com/daytonaio/runner/pkg/models/enums"

	log "github.com/sirupsen/logrus"
)

type SandboxStateChangeService struct {
	apiClient   *apiclient.APIClient
	statesCache *cache.StatesCache
}

func NewSandboxStateChangeService(statesCache *cache.StatesCache) *SandboxStateChangeService {
	return &SandboxStateChangeService{
		statesCache: statesCache,
	}
}

func (s *SandboxStateChangeService) OnStartEvent(containerName string) {
	s.statesCache.SetSandboxState(context.Background(), containerName, enums.SandboxStateStarted)
	s.sendStateChangeToApi(context.Background(), containerName, enums.SandboxStateStarted)
}

func (s *SandboxStateChangeService) OnStopEvent(containerName string) {
	s.statesCache.SetSandboxState(context.Background(), containerName, enums.SandboxStateStopped)
	s.sendStateChangeToApi(context.Background(), containerName, enums.SandboxStateStopped)
}

func (s *SandboxStateChangeService) OnDestroyEvent(containerName string) {
	s.statesCache.SetSandboxState(context.Background(), containerName, enums.SandboxStateDestroyed)
}

func (s *SandboxStateChangeService) sendStateChangeToApi(ctx context.Context, sandboxId string, localState enums.SandboxState) {
	if s.apiClient == nil {
		apiClient, err := runnerapiclient.GetApiClient()
		if err != nil {
			log.Warnf("failed to get API client on sandbox state update event to API: %v", err)
			return
		}
		s.apiClient = apiClient
	}

	_, err := s.apiClient.SandboxAPI.UpdateSandboxState(ctx, sandboxId).UpdateSandboxStateDto(*apiclient.NewUpdateSandboxStateDto(
		string(s.convertToApiState(localState)),
	)).Execute()
	if err != nil {
		log.Warnf("failed to update sandbox %s state to %s: %v", sandboxId, localState, err)
	}
}

func (s *SandboxStateChangeService) convertToApiState(localState enums.SandboxState) apiclient.SandboxState {
	switch localState {
	case enums.SandboxStateCreating:
		return apiclient.SANDBOXSTATE_CREATING
	case enums.SandboxStateRestoring:
		return apiclient.SANDBOXSTATE_RESTORING
	case enums.SandboxStateDestroyed:
		return apiclient.SANDBOXSTATE_DESTROYED
	case enums.SandboxStateDestroying:
		return apiclient.SANDBOXSTATE_DESTROYING
	case enums.SandboxStateStarted:
		return apiclient.SANDBOXSTATE_STARTED
	case enums.SandboxStateStopped:
		return apiclient.SANDBOXSTATE_STOPPED
	case enums.SandboxStateStarting:
		return apiclient.SANDBOXSTATE_STARTING
	case enums.SandboxStateStopping:
		return apiclient.SANDBOXSTATE_STOPPING
	case enums.SandboxStateError:
		return apiclient.SANDBOXSTATE_ERROR
	case enums.SandboxStatePullingSnapshot:
		return apiclient.SANDBOXSTATE_PULLING_SNAPSHOT
	default:
		return apiclient.SANDBOXSTATE_UNKNOWN
	}
}
