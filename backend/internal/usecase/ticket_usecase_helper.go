package usecase

func getAssignedAgentID(convAgentID *string, agentID string) *string {
	if convAgentID != nil {
		return convAgentID
	}
	if agentID != "" {
		return &agentID
	}
	return nil
}
