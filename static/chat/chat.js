// App state
let currentUser = 'You';
let activeChat = null;
let contacts = {};
let searchTerm = '';
let editingName = false;

// DOM elements
const sidebar = document.getElementById('sidebar');
const contactsList = document.getElementById('contactsList');
const searchInput = document.getElementById('searchInput');
const welcomeScreen = document.getElementById('welcomeScreen');
const chatContainer = document.getElementById('chatContainer');
const chatHeader = document.getElementById('chatHeader');
const chatMessages = document.getElementById('chatMessages');
const chatInput = document.getElementById('chatInput');
const sendBtn = document.getElementById('sendBtn');
const mobileHeader = document.getElementById('mobileHeader');
const mobileContactName = document.getElementById('mobileContactName');

// Initialize demo contacts
// function initializeContacts() {
    // const demoContacts = [
    //     { 
    //         id: 'alice',
    //         name: 'Alice Johnson', 
    //         status: 'online',
    //         lastMessage: 'Hey! How are you doing?',
    //         lastMessageTime: new Date(Date.now() - 300000), // 5 min ago
    //         unreadCount: 2
    //     },
    //     { 
    //         id: 'bob',
    //         name: 'Bob Smith', 
    //         status: 'online',
    //         lastMessage: 'Thanks for your help earlier!',
    //         lastMessageTime: new Date(Date.now() - 3600000), // 1 hour ago
    //         unreadCount: 0
    //     },
    //     { 
    //         id: 'charlie',
    //         name: 'Charlie Brown', 
    //         status: 'offline',
    //         lastMessage: 'See you tomorrow!',
    //         lastMessageTime: new Date(Date.now() - 86400000), // 1 day ago
    //         unreadCount: 1
    //     },
    //     { 
    //         id: 'diana',
    //         name: 'Diana Prince', 
    //         status: 'online',
    //         lastMessage: 'That sounds great!',
    //         lastMessageTime: new Date(Date.now() - 7200000), // 2 hours ago
    //         unreadCount: 0
    //     },
    //     { 
    //         id: 'eve',
    //         name: 'Eve Wilson', 
    //         status: 'offline',
    //         lastMessage: 'Let me know when you\'re free',
    //         lastMessageTime: new Date(Date.now() - 172800000), // 2 days ago
    //         unreadCount: 3
    //     }
    // ];

    // demoContacts.forEach(contact => {
    //     contacts[contact.id] = {
    //         ...contact,
    //         messages: generateDemoMessages(contact.id, contact.name)
    //     };
    // });

    // renderContacts();
// }

// Generate demo messages for each contact
// function generateDemoMessages(contactId, contactName) {
//     const messageSets = {
//         alice: [
//             { sender: 'alice', text: 'Hi there! How was your weekend?', timestamp: new Date(Date.now() - 3600000) },
//             { sender: 'you', text: 'It was great! Went hiking with friends', timestamp: new Date(Date.now() - 3500000) },
//             { sender: 'alice', text: 'That sounds amazing! I love hiking too 🥾', timestamp: new Date(Date.now() - 3400000) },
//             { sender: 'alice', text: 'Hey! How are you doing?', timestamp: new Date(Date.now() - 300000) }
//         ],
//         bob: [
//             { sender: 'you', text: 'Did you finish the project?', timestamp: new Date(Date.now() - 7200000) },
//             { sender: 'bob', text: 'Yes! Just submitted it. Thanks for your help earlier!', timestamp: new Date(Date.now() - 3600000) }
//         ],
//         charlie: [
//             { sender: 'charlie', text: 'Want to grab lunch tomorrow?', timestamp: new Date(Date.now() - 86500000) },
//             { sender: 'you', text: 'Sure! What time works for you?', timestamp: new Date(Date.now() - 86450000) },
//             { sender: 'charlie', text: 'See you tomorrow!', timestamp: new Date(Date.now() - 86400000) }
//         ],
//         diana: [
//             { sender: 'you', text: 'How about we meet at the coffee shop?', timestamp: new Date(Date.now() - 7300000) },
//             { sender: 'diana', text: 'That sounds great!', timestamp: new Date(Date.now() - 7200000) }
//         ],
//         eve: [
//             { sender: 'eve', text: 'Are you free this week?', timestamp: new Date(Date.now() - 173000000) },
//             { sender: 'eve', text: 'Let me know when you\'re free', timestamp: new Date(Date.now() - 172800000) }
//         ]
//     };

//     return messageSets[contactId] || [];
// }

// Generate user color

function generateUserColor(name) {
    const colors = [
        '#FF6B6B', '#4ECDC4', '#45B7D1', '#96CEB4', '#FFEAA7',
        '#DDA0DD', '#98D8C8', '#F7DC6F', '#BB8FCE', '#85C1E9'
    ];
    let hash = 0;
    for (let i = 0; i < name.length; i++) {
        hash = name.charCodeAt(i) + ((hash << 5) - hash);
    }
    return colors[Math.abs(hash) % colors.length];
}

// Format time
function formatTime(date) {
    const now = new Date();
    const diff = now - date;
    const minutes = Math.floor(diff / 60000);
    const hours = Math.floor(diff / 3600000);
    const days = Math.floor(diff / 86400000);

    if (minutes < 1) return 'now';
    if (minutes < 60) return `${minutes}m`;
    if (hours < 24) return `${hours}h`;
    if (days < 7) return `${days}d`;
    return date.toLocaleDateString();
}

function formatMessageTime(date) {
    return date.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
}

// Render contacts list
function renderContacts() {
    const filteredContacts = Object.values(contacts).filter(contact =>
        contact.name.toLowerCase().includes(searchTerm.toLowerCase())
    );

    contactsList.innerHTML = filteredContacts.map(contact => `
        <div class="contact-item ${activeChat === contact.id ? 'active' : ''}" onclick="selectContact('${contact.id}')">
            <div class="contact-avatar" style="background: ${generateUserColor(contact.name)}">
                ${contact.name.charAt(0)}
                ${contact.status === 'online' ? '<div class="online-indicator"></div>' : ''}
            </div>
            <div class="contact-info">
                <div class="contact-name">${contact.name}</div>
                <div class="contact-last-message">${contact.lastMessage}</div>
            </div>
            <div class="contact-meta">
                <div class="contact-time">${formatTime(contact.lastMessageTime)}</div>
                ${contact.unreadCount > 0 ? `<div class="unread-badge">${contact.unreadCount}</div>` : ''}
            </div>
        </div>
    `).join('');
}

// Select contact
function selectContact(contactId) {
    activeChat = contactId;
    const contact = contacts[contactId];

    // Mark as read
    contact.unreadCount = 0;

    // Hide welcome screen, show chat
    welcomeScreen.classList.add('hidden');
    chatContainer.classList.remove('hidden');

    // Hide sidebar on mobile
    if (window.innerWidth <= 768) {
        sidebar.classList.remove('mobile-open');
        mobileContactName.textContent = contact.name;
    }

    // Update chat header
    updateChatHeader();

    // Render messages
    renderMessages();
    renderContacts();
    chatInput.focus();
}

// Update chat header
function updateChatHeader() {
    if (!activeChat) return;
    
    const contact = contacts[activeChat];
    chatHeader.innerHTML = `
        <div class="chat-avatar" style="background: ${generateUserColor(contact.name)}">
            ${contact.name.charAt(0)}
        </div>
        <div class="chat-user-info">
            <h3 onclick="editContactName()" title="Click to edit name">${contact.name}</h3>
            <div class="chat-user-status">${contact.status === 'online' ? 'Online' : 'Last seen recently'}</div>
        </div>
    `;
    
    // Update mobile header as well
    if (mobileContactName) {
        mobileContactName.textContent = contact.name;
    }
}

// Edit contact name
function editContactName() {
    if (editingName || !activeChat) return;
    
    editingName = true;
    const contact = contacts[activeChat];
    const h3Element = chatHeader.querySelector('h3');
    const currentName = contact.name;
    
    // Create input element
    const input = document.createElement('input');
    input.type = 'text';
    input.value = currentName;
    input.className = 'editable-name';
    input.maxLength = 30;
    
    // Replace h3 with input
    h3Element.parentNode.replaceChild(input, h3Element);
    input.focus();
    input.select();
    
    // Handle save
    function saveName() {
        const newName = input.value.trim();
        if (newName && newName !== currentName) {
            contact.name = newName;
            renderContacts();
            renderMessages(); // Re-render to update avatars
        }
        editingName = false;
        updateChatHeader();
    }
    
    // Handle cancel
    function cancelEdit() {
        editingName = false;
        updateChatHeader();
    }
    
    // Event listeners
    input.addEventListener('blur', saveName);
    input.addEventListener('keypress', (e) => {
        if (e.key === 'Enter') {
            e.preventDefault();
            saveName();
        }
        if (e.key === 'Escape') {
            e.preventDefault();
            cancelEdit();
        }
    });
}

// Render messages
function renderMessages() {
    if (!activeChat) return;

    const contact = contacts[activeChat];
    chatMessages.innerHTML = contact.messages.map(message => `
        <div class="message ${message.sender === 'you' ? 'own' : ''}">
            <div class="message-avatar" style="background: ${generateUserColor(message.sender === 'you' ? 'You' : contact.name)}">
                ${message.sender === 'you' ? 'Y' : contact.name.charAt(0)}
            </div>
            <div class="message-content">
                <div class="message-bubble">${message.text}</div>
                <div class="message-time">${formatMessageTime(message.timestamp)}</div>
            </div>
        </div>
    `).join('');

    scrollToBottom();
}


// Scroll to bottom
function scrollToBottom() {
    if (chatMessages) {
        chatMessages.scrollTop = chatMessages.scrollHeight;
    }
}

// Mobile functions
function toggleSidebar() {
    sidebar.classList.toggle('mobile-open');
}

function goBackToContacts() {
    if (window.innerWidth <= 768) {
        // Show welcome screen, hide chat
        chatContainer.classList.add('hidden');
        welcomeScreen.classList.remove('hidden');
        activeChat = null;
    }
}

// Adjust textarea height
function adjustTextareaHeight() {
    chatInput.style.height = 'auto';
    chatInput.style.height = Math.min(chatInput.scrollHeight, 100) + 'px';
}

// Event listeners
sendBtn.addEventListener('click', sendMessage);

chatInput.addEventListener('keypress', (e) => {
    if (e.key === 'Enter' && !e.shiftKey) {
        e.preventDefault();
        sendMessage();
    }
});

chatInput.addEventListener('input', adjustTextareaHeight);

searchInput.addEventListener('input', (e) => {
    searchTerm = e.target.value;
    renderContacts();
});

// Close sidebar when clicking outside on mobile
document.addEventListener('click', (e) => {
    if (window.innerWidth <= 768 && 
        sidebar.classList.contains('mobile-open') && 
        !sidebar.contains(e.target) && 
        !e.target.classList.contains('contacts-toggle')) {
        sidebar.classList.remove('mobile-open');
    }
});

// Handle window resize
window.addEventListener('resize', () => {
    if (window.innerWidth > 768) {
        sidebar.classList.remove('mobile-open');
    }
});


// WebSocket connection
const socket = new WebSocket('ws://localhost:8080/ws');

// Handle WebSocket events
socket.addEventListener('open', () => {
    console.log('Connected to WebSocket server');
});

socket.addEventListener('message', (event) => {
    const data = JSON.parse(event.data);
    console.log(data);
    if (data.type === 'message' && data.contactId ) {
        console.log(`Message from ${data.contactId}: ${data.text}`);
        if (!contacts[data.contactId]) {
            contacts[data.contactId] = {
                id: data.contactId,
                name: data.contactId,
                messages: [],
                lastMessage: '',
                lastMessageTime: null,
                unreadCount: 0,
                status: "online"
            };
        }
        const contact = contacts[data.contactId];

        contact.messages.push({
            sender: contact.name,
            text: data.text,
            timestamp: new Date(data.timestamp)
        });
        contact.lastMessage = data.text;
        contact.lastMessageTime = new Date(data.timestamp);
        contact.unreadCount += activeChat === data.contactId ? 0 : 1;
        contact.status = "online";

        renderMessages();
        renderContacts();
    }
    if (data.type === "disconnect" && data.contactId) {
        const contact = contacts[data.contactId];
        if (contact) {
            contact.status = "offline";
            renderContacts();
            if (data.contactId === activeChat) {
                renderMessages();
                updateChatHeader();
            }
        }
    }
});

socket.addEventListener('close', () => {
    console.log('WebSocket connection closed');
});

socket.addEventListener('error', (error) => {
    console.error('WebSocket error:', error);
});

// Send message through WebSocket
function sendMessage() {
    if (!activeChat) return;

    const text = chatInput.value.trim();
    if (!text) return;

    const message = {
        type: 'message',
        contactId: activeChat,
        text: text,
        timestamp: new Date().toISOString()
    };

    // Send message to server
    socket.send(JSON.stringify(message));

    // Update local state
    const contact = contacts[activeChat];
    contact.messages.push({
        sender: 'you',
        text: text,
        timestamp: new Date()
    });
    contact.lastMessage = text;
    contact.lastMessageTime = new Date();

    // Update UI
    renderMessages();
    renderContacts();

    // Clear input
    chatInput.value = '';
    adjustTextareaHeight();
}