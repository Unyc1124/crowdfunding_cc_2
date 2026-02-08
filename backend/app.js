const express = require('express');
const bodyParser = require('body-parser');
const cors = require('cors');

const { getContract } = require('./fabric');

const app = express();
app.use(bodyParser.json());
app.use(cors());




/* ---------------- Governance APIs ---------------- */

/* Submit Campaign (Startup Org) */
app.post('/campaign', async (req, res) => {

    const { id, title } = req.body;

    try {
        const contract = await getContract(
            'gov-validation-channel',
            'governancecc',
            'StartupOrg',
            'startuporgadmin'
        );

        await contract.submitTransaction(
            'SubmitCampaign',
            id,
            title,
            'Pending'
        );

        res.send('Campaign Submitted');

    } catch (error) {
        res.status(500).send(error.message);
    }
});


/* Approve Campaign (Validator Org) */
app.post('/approve', async (req, res) => {

    const { id } = req.body;

    try {
        const contract = await getContract(
            'gov-validation-channel',
            'governancecc',
            'ValidatorOrg',
            'validatororgadmin'
        );

        await contract.submitTransaction(
            'ApproveCampaign',
            id,
            'Approved'
        );

        res.send('Campaign Approved');

    } catch (error) {
        res.status(500).send(error.message);
    }
});


/* ---------------- Investment APIs ---------------- */

/* Invest Funds (Investor Org) */
app.post('/invest', async (req, res) => {

    const { investID, campaignID, investorID, amount } = req.body;

    try {
        const contract = await getContract(
            'investment-execution-channel',
            'investmentcc',
            'InvestorOrg',
            'investororgadmin'
        );

        await contract.submitTransaction(
            'InvestFunds',
            investID,
            campaignID,
            investorID,
            amount
        );

        res.send('Investment Successful');

    } catch (error) {
        res.status(500).send(error.message);
    }
});


/* Query Campaign */
app.get('/campaign/:id', async (req, res) => {

    const id = req.params.id;

    try {
        const contract = await getContract(
            'gov-validation-channel',
            'governancecc',
            'StartupOrg',
            'startuporgadmin'
        );

        const result = await contract.evaluateTransaction(
            'GetCampaign',
            id
        );

        res.json(JSON.parse(result.toString()));

    } catch (error) {
        res.status(500).send(error.message);
    }
});



app.listen(3000, () =>
    console.log('Backend API running on port 3000')
);
