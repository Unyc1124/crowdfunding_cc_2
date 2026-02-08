const { Gateway, Wallets } = require('fabric-network');
const fs = require('fs');
const path = require('path');

async function getContract(channelName, chaincodeName, orgName, identityName) {

    /* Wallet Path */
    const walletPath = path.join(
        __dirname,
        '../_wallets',
        orgName
    );

    const wallet = await Wallets.newFileSystemWallet(walletPath);

    /* Gateway Profile Path */
    const ccpPath = path.join(
        __dirname,
        '../_gateways',
        `${orgName.toLowerCase()}gateway.json`
    );

    const ccp = JSON.parse(fs.readFileSync(ccpPath, 'utf8'));

    const gateway = new Gateway();

    await gateway.connect(ccp, {
        wallet,
        identity: identityName,
        discovery: { enabled: true, asLocalhost: true }
    });

    const network = await gateway.getNetwork(channelName);
    const contract = network.getContract(chaincodeName);

    return contract;
}

module.exports = { getContract };
