const connectBtn = document.getElementById('connectBtn');
const status = document.getElementById('status');
const walletInfo = document.getElementById('walletInfo');

// Check if MetaMask is installed
function isMetaMaskInstalled() {
    return typeof window.ethereum !== 'undefined' && window.ethereum.isMetaMask;
}

// Show status messagels
function showStatus(message, type) {
    status.textContent = message;
    status.className = `status ${type}`;
    status.style.display = 'block';
}

// Hide status message
function hideStatus() {
    status.style.display = 'none';
}

// Show wallet information
function showWalletInfo(account, chainId) {
    const chainNames = {
        '0x1': 'Ethereum Mainnet',
        '0x3': 'Ropsten Testnet',
        '0x4': 'Rinkeby Testnet',
        '0x5': 'Goerli Testnet',
        '0x89': 'Polygon Mainnet',
        '0x13881': 'Polygon Mumbai'
    };

    walletInfo.innerHTML = `
        <div><strong>Account:</strong> ${account}</div>
        <div><strong>Network:</strong> ${chainNames[chainId] || `Chain ID: ${chainId}`}</div>
    `;
    walletInfo.style.display = 'block';
}

async function login(account) {
    const message = `Goran. - ${account}`;
    const signature = await window.ethereum.request({
        method: 'personal_sign',
        params: [message, account]
    });
    const body = JSON.stringify({
        wallet_address: account,
        signature: signature
    });

    fetch('/login', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: body
    })
    .then(response => {
        if (!response.ok) {
            throw new Error('Network response was not ok');
        }
        return response.text();
    })
    .then(data => {
        console.log("Login successful:", data);
        window.location.href = '/chat.html';
    })
    .catch(error => {
        console.error("Login failed:", error);
    });
}

// Connect to MetaMask
async function connectMetaMask() {
    if (!isMetaMaskInstalled()) {
        showStatus('MetaMask is not installed. Please install MetaMask extension.', 'error');
        return;
    }

    try {
        connectBtn.disabled = true;
        connectBtn.textContent = 'Connecting...';
        hideStatus();

        // Request account access
        const accounts = await window.ethereum.request({
            method: 'eth_requestAccounts'
        });

        // Get current chain ID
        const chainId = await window.ethereum.request({
            method: 'eth_chainId'
        });

        if (accounts.length > 0) {
            showStatus('Successfully connected to MetaMask!', 'success');
            showWalletInfo(accounts[0], chainId);
            connectBtn.textContent = 'Connected ✓';
            login(accounts[0]);
        } else {
            showStatus('No accounts found. Please unlock MetaMask.', 'error');
            connectBtn.disabled = false;
            connectBtn.textContent = 'Connect MetaMask Wallet';
        }

    } catch (error) {
        console.error('Connection error:', error);
        
        if (error.code === 4001) {
            showStatus('Connection rejected by user.', 'info');
        } else {
            showStatus(`Connection failed: ${error.message}`, 'error');
        }
        
        connectBtn.disabled = false;
        connectBtn.textContent = 'Connect MetaMask Wallet';
    }
}

// Handle account changes
if (isMetaMaskInstalled()) {
    window.ethereum.on('accountsChanged', (accounts) => {
        if (accounts.length === 0) {
            showStatus('MetaMask disconnected', 'info');
            walletInfo.style.display = 'none';
            connectBtn.disabled = false;
            connectBtn.textContent = 'Connect MetaMask Wallet';
        } else {
            window.ethereum.request({ method: 'eth_chainId' })
                .then(chainId => showWalletInfo(accounts[0], chainId));
        }
    });

    // Handle chain changes
    window.ethereum.on('chainChanged', (chainId) => {
        window.location.reload();
    });
}

// Add click event listener
connectBtn.addEventListener('click', connectMetaMask);

// Check if already connected on page load
if (isMetaMaskInstalled()) {
    window.ethereum.request({ method: 'eth_accounts' })
        .then(accounts => {
            if (accounts.length > 0) {
                window.ethereum.request({ method: 'eth_chainId' })
                    .then(chainId => {
                        showWalletInfo(accounts[0], chainId);
                        connectBtn.textContent = 'Connected ✓';
                        showStatus('Already connected to MetaMask', 'success');
                        connectBtn.disabled = false;
                        connectBtn.innerText = "Confirm Login"
                    });
                login(accounts[0]);
            }
        })
        .catch(console.error);
}