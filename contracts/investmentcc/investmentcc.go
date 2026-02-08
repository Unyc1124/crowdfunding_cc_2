package main

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)


// ================================
// Contract Structure
// ================================

type InvestmentContract struct {
	contractapi.Contract
}


// ================================
// Investment Asset Structure
// ================================

type Investment struct {
	InvestmentID string `json:"investmentID"`
	CampaignID   string `json:"campaignID"`
	InvestorID   string `json:"investorID"`
	Amount       int    `json:"amount"`
	Status       string `json:"status"` // INVESTED / RELEASED / REFUNDED
}


// ================================
// Invest Funds
// ================================

func (ic *InvestmentContract) InvestFunds(
	ctx contractapi.TransactionContextInterface,
	investmentID string,
	campaignID string,
	investorID string,
	amount int,
) error {

	exists, err := ic.InvestmentExists(ctx, investmentID)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("investment %s already exists", investmentID)
	}

	investment := Investment{
		InvestmentID: investmentID,
		CampaignID:   campaignID,
		InvestorID:   investorID,
		Amount:       amount,
		Status:       "INVESTED",
	}

	jsonData, err := json.Marshal(investment)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState(investmentID, jsonData)
}


// ================================
// Release Funds
// ================================

func (ic *InvestmentContract) ReleaseFunds(
	ctx contractapi.TransactionContextInterface,
	investmentID string,
) error {

	investment, err := ic.ReadInvestment(ctx, investmentID)
	if err != nil {
		return err
	}

	investment.Status = "RELEASED"

	updatedJSON, err := json.Marshal(investment)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState(investmentID, updatedJSON)
}


// ================================
// Refund Investor
// ================================

func (ic *InvestmentContract) RefundInvestor(
	ctx contractapi.TransactionContextInterface,
	investmentID string,
) error {

	investment, err := ic.ReadInvestment(ctx, investmentID)
	if err != nil {
		return err
	}

	investment.Status = "REFUNDED"

	updatedJSON, err := json.Marshal(investment)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState(investmentID, updatedJSON)
}


// ================================
// Read Investment
// ================================

func (ic *InvestmentContract) ReadInvestment(
	ctx contractapi.TransactionContextInterface,
	investmentID string,
) (*Investment, error) {

	data, err := ctx.GetStub().GetState(investmentID)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, fmt.Errorf("investment %s does not exist", investmentID)
	}

	var investment Investment
	err = json.Unmarshal(data, &investment)
	if err != nil {
		return nil, err
	}

	return &investment, nil
}


// ================================
// Exists Check
// ================================

func (ic *InvestmentContract) InvestmentExists(
	ctx contractapi.TransactionContextInterface,
	investmentID string,
) (bool, error) {

	data, err := ctx.GetStub().GetState(investmentID)
	if err != nil {
		return false, err
	}

	return data != nil, nil
}


// ================================
// Main
// ================================

func main() {

	chaincode, err := contractapi.NewChaincode(&InvestmentContract{})
	if err != nil {
		panic(fmt.Sprintf("Error creating investment chaincode: %v", err))
	}

	if err := chaincode.Start(); err != nil {
		panic(fmt.Sprintf("Error starting investment chaincode: %v", err))
	}
}
