package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)


// ================================
// Contract Structure
// ================================

type GovernanceContract struct {
	contractapi.Contract
}


// ================================
// Campaign Asset Structure
// ================================

type Campaign struct {
	CampaignID   string `json:"campaignID"`
	StartupID    string `json:"startupID"`
	Title        string `json:"title"`
	Status       string `json:"status"`        // SUBMITTED / APPROVED / REJECTED
	ApprovalHash string `json:"approvalHash"` // Generated on approval
}


// ================================
// Submit Campaign (Create)
// ================================

func (gc *GovernanceContract) SubmitCampaign(
	ctx contractapi.TransactionContextInterface,
	campaignID string,
	startupID string,
	title string,
) error {

	exists, err := gc.CampaignExists(ctx, campaignID)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("campaign %s already exists", campaignID)
	}

	campaign := Campaign{
		CampaignID:   campaignID,
		StartupID:    startupID,
		Title:        title,
		Status:       "SUBMITTED",
		ApprovalHash: "",
	}

	campaignJSON, err := json.Marshal(campaign)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState(campaignID, campaignJSON)
}


// ================================
// Approve Campaign
// ================================

func (gc *GovernanceContract) ApproveCampaign(
	ctx contractapi.TransactionContextInterface,
	campaignID string,
) error {

	campaign, err := gc.ReadCampaign(ctx, campaignID)
	if err != nil {
		return err
	}

	if campaign.Status != "SUBMITTED" {
		return fmt.Errorf("campaign not in SUBMITTED state")
	}

	// Generate approval hash
	hash := sha256.Sum256([]byte(campaignID + "APPROVED"))
	approvalHash := hex.EncodeToString(hash[:])

	campaign.Status = "APPROVED"
	campaign.ApprovalHash = approvalHash

	updatedJSON, err := json.Marshal(campaign)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState(campaignID, updatedJSON)
}


// ================================
// Reject Campaign
// ================================

func (gc *GovernanceContract) RejectCampaign(
	ctx contractapi.TransactionContextInterface,
	campaignID string,
) error {

	campaign, err := gc.ReadCampaign(ctx, campaignID)
	if err != nil {
		return err
	}

	campaign.Status = "REJECTED"

	updatedJSON, err := json.Marshal(campaign)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState(campaignID, updatedJSON)
}


// ================================
// Read Campaign
// ================================

func (gc *GovernanceContract) ReadCampaign(
	ctx contractapi.TransactionContextInterface,
	campaignID string,
) (*Campaign, error) {

	data, err := ctx.GetStub().GetState(campaignID)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, fmt.Errorf("campaign %s does not exist", campaignID)
	}

	var campaign Campaign
	err = json.Unmarshal(data, &campaign)
	if err != nil {
		return nil, err
	}

	return &campaign, nil
}


// ================================
// Campaign Exists Check
// ================================

func (gc *GovernanceContract) CampaignExists(
	ctx contractapi.TransactionContextInterface,
	campaignID string,
) (bool, error) {

	data, err := ctx.GetStub().GetState(campaignID)
	if err != nil {
		return false, err
	}

	return data != nil, nil
}


// ================================
// Main Function
// ================================

func main() {

	chaincode, err := contractapi.NewChaincode(&GovernanceContract{})
	if err != nil {
		panic(fmt.Sprintf("Error creating governance chaincode: %v", err))
	}

	if err := chaincode.Start(); err != nil {
		panic(fmt.Sprintf("Error starting governance chaincode: %v", err))
	}
}
